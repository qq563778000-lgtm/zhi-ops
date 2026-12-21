package service

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
)

const (
	settingKeyEcosystemSuites  = "EcosystemCustomSuites"
	settingKeyEcosystemSources = "EcosystemRemoteSources"
)

var ecoKeyRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,62}$`)

type EcosystemService struct{}

type IEcosystemService interface {
	GetCatalog(forceSync bool) (*dto.EcosystemCatalogRes, error)
	SaveCustomSuite(req dto.EcosystemSuiteDTO) error
	DeleteCustomSuite(key string) error
	SaveRemoteSource(req dto.EcosystemSourceDTO) error
	DeleteRemoteSource(id string) error
}

func NewIEcosystemService() IEcosystemService {
	return &EcosystemService{}
}

var (
	ecoMu          sync.RWMutex
	ecoRemoteCache []dto.EcosystemSuiteDTO
	ecoLastFetchAt time.Time
)

func loadCustomSuites() []dto.EcosystemSuiteDTO {
	raw, err := settingRepo.GetValueByKey(settingKeyEcosystemSuites)
	if err != nil || strings.TrimSpace(raw) == "" {
		return []dto.EcosystemSuiteDTO{}
	}
	var list []dto.EcosystemSuiteDTO
	if err := json.Unmarshal([]byte(raw), &list); err != nil || list == nil {
		return []dto.EcosystemSuiteDTO{}
	}
	for i := range list {
		list[i].Origin = "custom"
	}
	return list
}

func saveCustomSuites(list []dto.EcosystemSuiteDTO) error {
	raw, err := json.Marshal(list)
	if err != nil {
		return err
	}
	return settingRepo.UpdateOrCreate(settingKeyEcosystemSuites, string(raw))
}

func loadRemoteSources() []dto.EcosystemSourceDTO {
	raw, err := settingRepo.GetValueByKey(settingKeyEcosystemSources)
	if err != nil || strings.TrimSpace(raw) == "" {
		return []dto.EcosystemSourceDTO{}
	}
	var list []dto.EcosystemSourceDTO
	if err := json.Unmarshal([]byte(raw), &list); err != nil || list == nil {
		return []dto.EcosystemSourceDTO{}
	}
	return list
}

func saveRemoteSources(list []dto.EcosystemSourceDTO) error {
	raw, err := json.Marshal(list)
	if err != nil {
		return err
	}
	return settingRepo.UpdateOrCreate(settingKeyEcosystemSources, string(raw))
}

func validateEcosystemURL(rawURL string) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || strings.TrimSpace(u.Host) == "" {
		return fmt.Errorf("invalid ecosystem source URL: %q", rawURL)
	}
	return nil
}

func (s *EcosystemService) GetCatalog(forceSync bool) (*dto.EcosystemCatalogRes, error) {
	customSuites := loadCustomSuites()
	sources := loadRemoteSources()

	ecoMu.RLock()
	cached := append([]dto.EcosystemSuiteDTO(nil), ecoRemoteCache...)
	stale := ecoLastFetchAt.IsZero() || time.Since(ecoLastFetchAt) > 5*time.Minute
	ecoMu.RUnlock()

	if (forceSync || stale) && len(sources) > 0 {
		fetched, updatedSources := fetchAllRemoteSources(sources)
		sources = updatedSources
		_ = saveRemoteSources(sources)
		ecoMu.Lock()
		ecoRemoteCache = fetched
		ecoLastFetchAt = time.Now()
		ecoMu.Unlock()
		cached = fetched
	} else if len(sources) == 0 {
		cached = []dto.EcosystemSuiteDTO{}
	}

	return &dto.EcosystemCatalogRes{
		CustomSuites: customSuites,
		RemoteSuites: cached,
		Sources:      sources,
	}, nil
}

func fetchAllRemoteSources(sources []dto.EcosystemSourceDTO) ([]dto.EcosystemSuiteDTO, []dto.EcosystemSourceDTO) {
	client := &http.Client{
		Timeout: 12 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
			DialContext: (&net.Dialer{
				Timeout: 5 * time.Second,
			}).DialContext,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("stopped after 5 redirects")
			}
			if len(via) > 0 && via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
				return errors.New("refusing HTTPS redirect to insecure HTTP")
			}
			return nil
		},
	}

	allSuites := make([]dto.EcosystemSuiteDTO, 0)
	seenKeys := make(map[string]struct{})
	updated := make([]dto.EcosystemSourceDTO, len(sources))
	copy(updated, sources)

	for i := range updated {
		src := &updated[i]
		if !src.Enabled {
			src.SuiteCount = 0
			src.LastError = ""
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		suites, err := fetchSingleRemoteSource(ctx, client, src.URL)
		cancel()
		src.LastSyncAt = time.Now().Format("2006-01-02 15:04:05")
		if err != nil {
			src.LastError = err.Error()
			src.SuiteCount = 0
			continue
		}
		src.LastError = ""
		count := 0
		for _, item := range suites {
			key := strings.ToLower(strings.TrimSpace(item.Key))
			if !ecoKeyRe.MatchString(key) || strings.TrimSpace(item.Name) == "" || strings.TrimSpace(item.ComposeYAML) == "" {
				continue
			}
			if _, dup := seenKeys[key]; dup {
				continue
			}
			seenKeys[key] = struct{}{}
			item.Key = key
			item.Origin = "remote"
			item.SourceName = src.Name
			if item.IconKey == "" {
				item.IconKey = "containers"
			}
			if item.DefaultPort <= 0 || item.DefaultPort > 65535 {
				item.DefaultPort = 8080
			}
			allSuites = append(allSuites, item)
			count++
		}
		src.SuiteCount = count
	}
	return allSuites, updated
}

func fetchSingleRemoteSource(ctx context.Context, client *http.Client, targetURL string) ([]dto.EcosystemSuiteDTO, error) {
	if err := validateEcosystemURL(targetURL); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "zhi-ops-ecosystem/2.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	// 兼容直接返回数组 `[...]` 或包装对象 `{"suites": [...]}`
	var direct []dto.EcosystemSuiteDTO
	if err := json.Unmarshal(body, &direct); err == nil {
		return direct, nil
	}
	var wrapped struct {
		Suites []dto.EcosystemSuiteDTO `json:"suites"`
	}
	if err := json.Unmarshal(body, &wrapped); err != nil {
		return nil, fmt.Errorf("invalid catalog JSON: %w", err)
	}
	return wrapped.Suites, nil
}

func (s *EcosystemService) SaveCustomSuite(req dto.EcosystemSuiteDTO) error {
	key := strings.ToLower(strings.TrimSpace(req.Key))
	if !ecoKeyRe.MatchString(key) {
		return errors.New("suite key must match ^[a-z0-9][a-z0-9_-]{1,62}$")
	}
	req.Key = key
	req.Name = strings.TrimSpace(req.Name)
	req.Summary = strings.TrimSpace(req.Summary)
	req.RepoURL = strings.TrimSpace(req.RepoURL)
	if req.IconKey == "" {
		req.IconKey = "containers"
	}
	req.Origin = "custom"
	if req.Tags == nil {
		req.Tags = []string{}
	}

	list := loadCustomSuites()
	replaced := false
	for i := range list {
		if list[i].Key == key {
			list[i] = req
			replaced = true
			break
		}
	}
	if !replaced {
		list = append(list, req)
	}
	return saveCustomSuites(list)
}

func (s *EcosystemService) DeleteCustomSuite(key string) error {
	target := strings.ToLower(strings.TrimSpace(key))
	list := loadCustomSuites()
	kept := make([]dto.EcosystemSuiteDTO, 0, len(list))
	for _, item := range list {
		if item.Key != target {
			kept = append(kept, item)
		}
	}
	return saveCustomSuites(kept)
}

func (s *EcosystemService) SaveRemoteSource(req dto.EcosystemSourceDTO) error {
	if err := validateEcosystemURL(req.URL); err != nil {
		return err
	}
	req.Name = strings.TrimSpace(req.Name)
	req.URL = strings.TrimSpace(req.URL)
	if req.ID == "" {
		req.ID = uuid.NewString()
	}

	sources := loadRemoteSources()
	replaced := false
	for i := range sources {
		if sources[i].ID == req.ID {
			req.LastSyncAt = sources[i].LastSyncAt
			req.LastError = sources[i].LastError
			req.SuiteCount = sources[i].SuiteCount
			sources[i] = req
			replaced = true
			break
		}
	}
	if !replaced {
		sources = append(sources, req)
	}
	if err := saveRemoteSources(sources); err != nil {
		return err
	}
	ecoMu.Lock()
	ecoLastFetchAt = time.Time{}
	ecoMu.Unlock()
	return nil
}

func (s *EcosystemService) DeleteRemoteSource(id string) error {
	target := strings.TrimSpace(id)
	sources := loadRemoteSources()
	kept := make([]dto.EcosystemSourceDTO, 0, len(sources))
	for _, sItem := range sources {
		if sItem.ID != target {
			kept = append(kept, sItem)
		}
	}
	if err := saveRemoteSources(kept); err != nil {
		return err
	}
	ecoMu.Lock()
	ecoLastFetchAt = time.Time{}
	ecoMu.Unlock()
	return nil
}
