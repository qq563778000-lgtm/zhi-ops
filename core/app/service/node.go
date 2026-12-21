package service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/core/buserr"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/encrypt"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/nodetls"
	xpackhelper "github.com/qq563778000-lgtm/zhi-ops/core/utils/xpack/helper"
	"gorm.io/gorm"
)

type NodeService struct{}

type INodeService interface {
	Search(req dto.NodeSearch) (int64, []dto.NodeInfo, error)
	ListOptions(req dto.NodeListReq) ([]dto.NodeOptionItem, error)
	ListSimpleAll() ([]dto.SimpleNodeItem, error)
	Create(req dto.NodeCreate) (*dto.NodeInfo, error)
	Update(req dto.NodeUpdate) error
	Delete(ids []uint) error
	ToggleFavorite(req dto.NodeFavoriteReq) error
	Test(req dto.NodeTestReq) (*dto.NodeTestRes, error)
	CheckHealth(ids []uint) ([]dto.NodeInfo, error)
	GenerateInstallScript(req dto.NodeInstallScriptReq) (*dto.NodeInstallScriptRes, error)
}

func NewINodeService() INodeService {
	return &NodeService{}
}

var nodeRepo = repo.NewINodeRepo()

func (s *NodeService) loadGroupMap() map[uint]string {
	groups, err := groupRepo.GetList(repo.WithByType("node"))
	result := make(map[uint]string, len(groups))
	if err != nil {
		return result
	}
	for _, g := range groups {
		result[g.ID] = g.Name
	}
	return result
}

func (s *NodeService) defaultNodeGroupID() uint {
	group, err := groupRepo.Get(repo.WithByType("node"), groupRepo.WithByDefault(true))
	if err == nil && group.ID != 0 {
		return group.ID
	}
	return 0
}

func (s *NodeService) toNodeInfo(n model.Node, groupMap map[uint]string) dto.NodeInfo {
	groupBelong := groupMap[n.GroupID]
	if groupBelong == "" {
		groupBelong = "Default"
	}
	info := dto.NodeInfo{
		ID:              n.ID,
		Name:            n.Name,
		GroupID:         n.GroupID,
		GroupBelong:     groupBelong,
		Addr:            n.Addr,
		Port:            n.Port,
		Protocol:        n.Protocol,
		TLSVerifyMode:   n.TLSVerifyMode,
		CertFingerprint: n.CertFingerprint,
		HasCACert:       strings.TrimSpace(n.CACert) != "",
		HasClientCert:   strings.TrimSpace(n.ClientCert) != "",
		HasToken:        strings.TrimSpace(n.Token) != "",
		Status:          n.Status,
		Message:         n.Message,
		Version:         n.Version,
		Hostname:        n.Hostname,
		OS:              n.OS,
		Arch:            n.Arch,
		IsFavorite:      n.IsFavorite,
		Description:     n.Description,
		CreatedAt:       n.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	if snap, ok := GetCachedNodeSnapshot(n.Name); ok {
		info.LatencyMs = snap.LatencyMs
		info.CPUTotal = snap.CPUTotal
		info.CPUUsedPercent = snap.CPUUsedPercent
		info.MemoryTotal = snap.MemoryTotal
		info.MemoryUsedPercent = snap.MemoryUsedPercent
		info.DiskUsedPercent = snap.DiskUsedPercent
	}
	return info
}

func (s *NodeService) Search(req dto.NodeSearch) (int64, []dto.NodeInfo, error) {
	opts := []global.DBOption{repo.WithNodeFavoriteDesc()}
	if keyword := strings.TrimSpace(req.Info); keyword != "" {
		like := "%" + keyword + "%"
		opts = append(opts, func(g *gorm.DB) *gorm.DB {
			return g.Where("name LIKE ? OR addr LIKE ? OR hostname LIKE ? OR description LIKE ?", like, like, like, like)
		})
	}
	if req.GroupID > 0 {
		opts = append(opts, repo.WithByGroupID(req.GroupID))
	}
	if strings.TrimSpace(req.Status) != "" {
		opts = append(opts, repo.WithByStatus(strings.TrimSpace(req.Status)))
	}

	total, nodes, err := nodeRepo.Page(req.Page, req.PageSize, opts...)
	if err != nil {
		return 0, nil, err
	}
	groupMap := s.loadGroupMap()
	items := make([]dto.NodeInfo, 0, len(nodes))
	for _, n := range nodes {
		items = append(items, s.toNodeInfo(n, groupMap))
	}
	return total, items, nil
}

func (s *NodeService) ListOptions(_ dto.NodeListReq) ([]dto.NodeOptionItem, error) {
	sysVersion, _ := settingRepo.GetValueByKey("SystemVersion")
	if strings.TrimSpace(sysVersion) == "" {
		sysVersion = "v2.1.0"
	}

	options := []dto.NodeOptionItem{
		{
			ID:          0,
			GroupID:     s.defaultNodeGroupID(),
			GroupBelong: "Default",
			Addr:        "127.0.0.1",
			Port:        0,
			Status:      "Healthy",
			Version:     sysVersion,
			IsXpack:     true,
			IsBound:     true,
			IsFavorite:  true,
			Name:        "local",
		},
	}

	nodes, err := nodeRepo.GetList(repo.WithNodeFavoriteDesc())
	if err != nil {
		return options, nil
	}
	groupMap := s.loadGroupMap()
	for _, n := range nodes {
		groupName := groupMap[n.GroupID]
		if groupName == "" {
			groupName = "Default"
		}
		ver := strings.TrimSpace(n.Version)
		if ver == "" {
			ver = sysVersion
		}
		status := n.Status
		if status == "" {
			status = "Unknown"
		}
		options = append(options, dto.NodeOptionItem{
			ID:          n.ID,
			GroupID:     n.GroupID,
			GroupBelong: groupName,
			Addr:        n.Addr,
			Port:        n.Port,
			Status:      status,
			Version:     ver,
			IsXpack:     true,
			IsBound:     true,
			IsFavorite:  n.IsFavorite,
			Name:        n.Name,
		})
	}
	return options, nil
}

func (s *NodeService) ListSimpleAll() ([]dto.SimpleNodeItem, error) {
	nodes, err := nodeRepo.GetList(repo.WithNodeFavoriteDesc())
	if err != nil {
		return nil, err
	}
	items := make([]dto.SimpleNodeItem, 0, len(nodes))
	for _, n := range nodes {
		item := dto.SimpleNodeItem{
			ID:            n.ID,
			Name:          n.Name,
			Addr:          fmt.Sprintf("%s:%d", n.Addr, n.Port),
			Description:   n.Description,
			SystemVersion: n.Version,
		}
		if snap, ok := GetCachedNodeSnapshot(n.Name); ok {
			item.CpuUsedPercent = snap.CPUUsedPercent
			item.CpuTotal = snap.CPUTotal
			item.MemoryTotal = snap.MemoryTotal
			item.MemoryUsedPercent = snap.MemoryUsedPercent
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *NodeService) Create(req dto.NodeCreate) (*dto.NodeInfo, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || strings.EqualFold(name, "local") {
		return nil, buserr.New("ErrInvalidParams")
	}
	existing, _ := nodeRepo.Get(repo.WithByName(name))
	if existing.ID != 0 {
		return nil, buserr.New("ErrRecordExist")
	}

	mode := strings.TrimSpace(req.TLSVerifyMode)
	if mode == "" {
		mode = string(nodetls.ModeFingerprint)
	}
	fingerprint := nodetls.NormalizeFingerprint(req.CertFingerprint)
	groupID := req.GroupID
	if groupID == 0 {
		groupID = s.defaultNodeGroupID()
	}

	status := "Unknown"
	msg := ""
	version := ""
	hostname := ""
	osName := ""
	arch := ""

	if !req.SkipCheck {
		probeRes := probeNodeConnection(nodeProbeParams{
			Addr:          strings.TrimSpace(req.Addr),
			Port:          req.Port,
			Token:         strings.TrimSpace(req.Token),
			TLSVerifyMode: mode,
			Fingerprint:   fingerprint,
			CACertPEM:     strings.TrimSpace(req.CACert),
			ClientCertPEM: strings.TrimSpace(req.ClientCert),
			ClientKeyPEM:  strings.TrimSpace(req.ClientKey),
		})
		if !probeRes.Reachable {
			return nil, fmt.Errorf("connect to node failed: %s", probeRes.Message)
		}
		status = probeRes.Status
		version = probeRes.Version
		hostname = probeRes.Hostname
		osName = probeRes.OS
		arch = probeRes.Arch
		if mode == string(nodetls.ModeFingerprint) && fingerprint == "" {
			fingerprint = probeRes.CertFingerprint
		}
	}

	encToken, err := encrypt.StringEncrypt(strings.TrimSpace(req.Token))
	if err != nil {
		return nil, err
	}
	encCA, err := encrypt.StringEncrypt(strings.TrimSpace(req.CACert))
	if err != nil {
		return nil, err
	}
	encClientCert, err := encrypt.StringEncrypt(strings.TrimSpace(req.ClientCert))
	if err != nil {
		return nil, err
	}
	encClientKey, err := encrypt.StringEncrypt(strings.TrimSpace(req.ClientKey))
	if err != nil {
		return nil, err
	}

	node := &model.Node{
		Name:            name,
		GroupID:         groupID,
		Addr:            strings.TrimSpace(req.Addr),
		Port:            req.Port,
		Protocol:        "https",
		Token:           encToken,
		TLSVerifyMode:   mode,
		CACert:          encCA,
		ClientCert:      encClientCert,
		ClientKey:       encClientKey,
		CertFingerprint: fingerprint,
		Status:          status,
		Message:         msg,
		Version:         version,
		Hostname:        hostname,
		OS:              osName,
		Arch:            arch,
		Description:     strings.TrimSpace(req.Description),
	}
	if err := nodeRepo.Create(node); err != nil {
		return nil, err
	}
	info := s.toNodeInfo(*node, s.loadGroupMap())
	return &info, nil
}

func (s *NodeService) Update(req dto.NodeUpdate) error {
	existing, err := nodeRepo.Get(repo.WithByID(req.ID))
	if err != nil || existing.ID == 0 {
		return buserr.New("ErrRecordNotFound")
	}

	name := strings.TrimSpace(req.Name)
	if name == "" || strings.EqualFold(name, "local") {
		return buserr.New("ErrInvalidParams")
	}
	if name != existing.Name {
		conflict, _ := nodeRepo.Get(repo.WithByName(name))
		if conflict.ID != 0 && conflict.ID != existing.ID {
			return buserr.New("ErrRecordExist")
		}
	}

	plainToken, _ := encrypt.StringDecrypt(existing.Token)
	if strings.TrimSpace(req.Token) != "" {
		plainToken = strings.TrimSpace(req.Token)
	}
	caCert, _ := encrypt.StringDecrypt(existing.CACert)
	if strings.TrimSpace(req.CACert) != "" {
		caCert = strings.TrimSpace(req.CACert)
	}
	clientCert, _ := encrypt.StringDecrypt(existing.ClientCert)
	clientKey, _ := encrypt.StringDecrypt(existing.ClientKey)
	if req.ClearMTLS {
		clientCert = ""
		clientKey = ""
	} else {
		if strings.TrimSpace(req.ClientCert) != "" {
			clientCert = strings.TrimSpace(req.ClientCert)
		}
		if strings.TrimSpace(req.ClientKey) != "" {
			clientKey = strings.TrimSpace(req.ClientKey)
		}
	}

	mode := strings.TrimSpace(req.TLSVerifyMode)
	if mode == "" {
		mode = existing.TLSVerifyMode
	}
	fingerprint := nodetls.NormalizeFingerprint(req.CertFingerprint)
	if fingerprint == "" && mode == string(nodetls.ModeFingerprint) && req.Addr == existing.Addr && req.Port == existing.Port {
		fingerprint = existing.CertFingerprint
	}

	groupID := req.GroupID
	if groupID == 0 {
		groupID = existing.GroupID
	}

	status := existing.Status
	msg := existing.Message
	version := existing.Version
	hostname := existing.Hostname
	osName := existing.OS
	arch := existing.Arch

	if !req.SkipCheck {
		probeRes := probeNodeConnection(nodeProbeParams{
			Addr:          strings.TrimSpace(req.Addr),
			Port:          req.Port,
			Token:         plainToken,
			TLSVerifyMode: mode,
			Fingerprint:   fingerprint,
			CACertPEM:     caCert,
			ClientCertPEM: clientCert,
			ClientKeyPEM:  clientKey,
		})
		if !probeRes.Reachable {
			return fmt.Errorf("connect to node failed: %s", probeRes.Message)
		}
		status = probeRes.Status
		msg = ""
		version = probeRes.Version
		hostname = probeRes.Hostname
		osName = probeRes.OS
		arch = probeRes.Arch
		if mode == string(nodetls.ModeFingerprint) && fingerprint == "" {
			fingerprint = probeRes.CertFingerprint
		}
	}

	encToken, err := encrypt.StringEncrypt(plainToken)
	if err != nil {
		return err
	}
	encCA, err := encrypt.StringEncrypt(caCert)
	if err != nil {
		return err
	}
	encClientCert, err := encrypt.StringEncrypt(clientCert)
	if err != nil {
		return err
	}
	encClientKey, err := encrypt.StringEncrypt(clientKey)
	if err != nil {
		return err
	}

	updates := map[string]interface{}{
		"name":             name,
		"group_id":         groupID,
		"addr":             strings.TrimSpace(req.Addr),
		"port":             req.Port,
		"token":            encToken,
		"tls_verify_mode":  mode,
		"ca_cert":          encCA,
		"client_cert":      encClientCert,
		"client_key":       encClientKey,
		"cert_fingerprint": fingerprint,
		"status":           status,
		"message":          msg,
		"version":          version,
		"hostname":         hostname,
		"os":               osName,
		"arch":             arch,
		"description":      strings.TrimSpace(req.Description),
	}
	if err := nodeRepo.Update(existing.ID, updates); err != nil {
		return err
	}
	xpackhelper.InvalidateNodeProxy(existing.Name)
	if name != existing.Name {
		xpackhelper.InvalidateNodeProxy(name)
	}
	return nil
}

func (s *NodeService) Delete(ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	nodes, err := nodeRepo.GetList(repo.WithByIDs(ids))
	if err != nil {
		return err
	}
	if err := nodeRepo.Delete(repo.WithByIDs(ids)); err != nil {
		return err
	}
	for _, n := range nodes {
		xpackhelper.InvalidateNodeProxy(n.Name)
	}
	return nil
}

func (s *NodeService) ToggleFavorite(req dto.NodeFavoriteReq) error {
	if req.ID == 0 {
		return nil
	}
	return nodeRepo.Update(req.ID, map[string]interface{}{
		"is_favorite": req.IsFavorite,
	})
}

func (s *NodeService) Test(req dto.NodeTestReq) (*dto.NodeTestRes, error) {
	params := nodeProbeParams{
		Addr:          strings.TrimSpace(req.Addr),
		Port:          req.Port,
		Token:         strings.TrimSpace(req.Token),
		TLSVerifyMode: strings.TrimSpace(req.TLSVerifyMode),
		Fingerprint:   nodetls.NormalizeFingerprint(req.CertFingerprint),
		CACertPEM:     strings.TrimSpace(req.CACert),
		ClientCertPEM: strings.TrimSpace(req.ClientCert),
		ClientKeyPEM:  strings.TrimSpace(req.ClientKey),
	}

	if req.ID > 0 {
		existing, err := nodeRepo.Get(repo.WithByID(req.ID))
		if err != nil || existing.ID == 0 {
			return nil, buserr.New("ErrRecordNotFound")
		}
		if params.Addr == "" {
			params.Addr = existing.Addr
		}
		if params.Port == 0 {
			params.Port = existing.Port
		}
		if params.Token == "" {
			params.Token, _ = encrypt.StringDecrypt(existing.Token)
		}
		if params.TLSVerifyMode == "" {
			params.TLSVerifyMode = existing.TLSVerifyMode
		}
		if params.Fingerprint == "" && params.TLSVerifyMode == string(nodetls.ModeFingerprint) {
			params.Fingerprint = existing.CertFingerprint
		}
		if params.CACertPEM == "" {
			params.CACertPEM, _ = encrypt.StringDecrypt(existing.CACert)
		}
		if params.ClientCertPEM == "" {
			params.ClientCertPEM, _ = encrypt.StringDecrypt(existing.ClientCert)
		}
		if params.ClientKeyPEM == "" {
			params.ClientKeyPEM, _ = encrypt.StringDecrypt(existing.ClientKey)
		}
	}

	if params.Addr == "" || params.Port == 0 || params.Token == "" {
		return nil, errors.New("address, port and token are required")
	}
	res := probeNodeConnection(params)
	return &res, nil
}

func (s *NodeService) CheckHealth(ids []uint) ([]dto.NodeInfo, error) {
	var opts []global.DBOption
	if len(ids) > 0 {
		opts = append(opts, repo.WithByIDs(ids))
	}
	nodes, err := nodeRepo.GetList(opts...)
	if err != nil {
		return nil, err
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for i := range nodes {
		wg.Add(1)
		go func(node model.Node) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			token, _ := encrypt.StringDecrypt(node.Token)
			caCert, _ := encrypt.StringDecrypt(node.CACert)
			clientCert, _ := encrypt.StringDecrypt(node.ClientCert)
			clientKey, _ := encrypt.StringDecrypt(node.ClientKey)

			probe := probeNodeConnection(nodeProbeParams{
				Addr:          node.Addr,
				Port:          node.Port,
				Token:         token,
				TLSVerifyMode: node.TLSVerifyMode,
				Fingerprint:   node.CertFingerprint,
				CACertPEM:     caCert,
				ClientCertPEM: clientCert,
				ClientKeyPEM:  clientKey,
			})
			updates := map[string]interface{}{
				"status":  probe.Status,
				"message": probe.Message,
			}
			if probe.Version != "" {
				updates["version"] = probe.Version
			}
			if probe.Hostname != "" {
				updates["hostname"] = probe.Hostname
			}
			if probe.OS != "" {
				updates["os"] = probe.OS
			}
			if probe.Arch != "" {
				updates["arch"] = probe.Arch
			}
			_ = nodeRepo.Update(node.ID, updates)
		}(nodes[i])
	}
	wg.Wait()

	updatedNodes, err := nodeRepo.GetList(opts...)
	if err != nil {
		return nil, err
	}
	groupMap := s.loadGroupMap()
	res := make([]dto.NodeInfo, 0, len(updatedNodes))
	for _, n := range updatedNodes {
		res = append(res, s.toNodeInfo(n, groupMap))
	}
	return res, nil
}

func (s *NodeService) GenerateInstallScript(req dto.NodeInstallScriptReq) (*dto.NodeInstallScriptRes, error) {
	port := req.Port
	if port == 0 {
		port = 9999
	}
	token := strings.TrimSpace(req.Token)
	if token == "" {
		buf := make([]byte, 24)
		if _, err := rand.Read(buf); err != nil {
			return nil, err
		}
		token = hex.EncodeToString(buf)
	}

	installCmd := fmt.Sprintf("bash install.sh --non-interactive --agent-only --agent-port %d --agent-token %s", port, token)
	enableCmd := fmt.Sprintf("zhiops-agent node enable --port %d --token %s && systemctl restart zhiops-agent", port, token)
	firewallCmd := fmt.Sprintf("ufw allow %d/tcp || firewall-cmd --permanent --add-port=%d/tcp && firewall-cmd --reload", port, port)
	checkStatusCmd := "zhiops-agent node status"

	return &dto.NodeInstallScriptRes{
		Port:           port,
		Token:          token,
		InstallCmd:     installCmd,
		EnableCmd:      enableCmd,
		FirewallCmd:    firewallCmd,
		CheckStatusCmd: checkStatusCmd,
	}, nil
}

type nodeProbeParams struct {
	Addr          string
	Port          uint
	Token         string
	TLSVerifyMode string
	Fingerprint   string
	CACertPEM     string
	ClientCertPEM string
	ClientKeyPEM  string
}

func probeNodeConnection(params nodeProbeParams) dto.NodeTestRes {
	start := time.Now()
	mode := nodetls.VerifyMode(params.TLSVerifyMode)
	if mode == "" {
		mode = nodetls.ModeFingerprint
	}
	tr, err := nodetls.BuildHTTPTransport(nodetls.Config{
		Mode:        mode,
		Fingerprint: params.Fingerprint,
		CACertPEM:   params.CACertPEM,
		ClientCert:  params.ClientCertPEM,
		ClientKey:   params.ClientKeyPEM,
	}, 8*time.Second)
	if err != nil {
		return dto.NodeTestRes{
			Reachable: false,
			Status:    "Unhealthy",
			Message:   err.Error(),
		}
	}
	defer tr.CloseIdleConnections()

	client := &http.Client{
		Transport: tr,
		Timeout:   10 * time.Second,
	}
	targetURL := fmt.Sprintf("https://%s/api/v2/health/check", net.JoinHostPort(params.Addr, strconv.Itoa(int(params.Port))))
	req, err := http.NewRequest(http.MethodGet, targetURL, nil)
	if err != nil {
		return dto.NodeTestRes{
			Reachable: false,
			Status:    "Unhealthy",
			Message:   err.Error(),
		}
	}
	req.Header.Set("ZhiOps-Node-Token", params.Token)
	req.Header.Set("Proxy-Id", params.Token)

	resp, err := client.Do(req)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return dto.NodeTestRes{
			Reachable: false,
			Status:    "Unhealthy",
			LatencyMs: latency,
			Message:   err.Error(),
		}
	}
	defer resp.Body.Close()

	fp := ""
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		fp = nodetls.FingerprintDER(resp.TLS.PeerCertificates[0].Raw)
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return dto.NodeTestRes{
			Reachable:       false,
			Status:          "Unhealthy",
			CertFingerprint: fp,
			LatencyMs:       latency,
			Message:         fmt.Sprintf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body))),
		}
	}

	var parsed struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Version  string `json:"version"`
			Hostname string `json:"hostname"`
			OS       string `json:"os"`
			Arch     string `json:"arch"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return dto.NodeTestRes{
			Reachable:       false,
			Status:          "Unhealthy",
			CertFingerprint: fp,
			LatencyMs:       latency,
			Message:         fmt.Sprintf("invalid health response: %v", err),
		}
	}
	if parsed.Code != http.StatusOK {
		return dto.NodeTestRes{
			Reachable:       false,
			Status:          "Unhealthy",
			CertFingerprint: fp,
			LatencyMs:       latency,
			Message:         parsed.Message,
		}
	}

	return dto.NodeTestRes{
		Reachable:       true,
		Status:          "Healthy",
		Version:         parsed.Data.Version,
		Hostname:        parsed.Data.Hostname,
		OS:              parsed.Data.OS,
		Arch:            parsed.Data.Arch,
		CertFingerprint: fp,
		LatencyMs:       latency,
		Message:         "",
	}
}
