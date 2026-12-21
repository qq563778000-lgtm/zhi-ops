package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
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
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/req_helper/proxy_local"
	upgradeUtil "github.com/qq563778000-lgtm/zhi-ops/core/utils/upgrade"
)

type NodeOpsService struct{}

type INodeOpsService interface {
	GetNodesUpgradeStatus(ids []uint) ([]dto.RemoteNodeUpgradeStatus, error)
	BatchUpgradeNodes(req dto.BatchUpgradeNodesReq) (*dto.BatchUpgradeNodesRes, error)
	RollbackRemoteNode(req dto.RemoteRollbackNodeReq) error
	BatchExecNodes(req dto.BatchExecNodesReq) (*dto.BatchExecNodesRes, error)
}

func NewINodeOpsService() INodeOpsService {
	return &NodeOpsService{}
}

type remoteUpgradeTrack struct {
	State         string
	Step          string
	Message       string
	Error         string
	TargetVersion string
	TargetSha256  string
	UpdatedAt     time.Time
}

var (
	remoteTrackMu sync.RWMutex
	remoteTracks  = make(map[uint]remoteUpgradeTrack)
)

func setRemoteTrack(nodeID uint, tr remoteUpgradeTrack) {
	tr.UpdatedAt = time.Now()
	remoteTrackMu.Lock()
	remoteTracks[nodeID] = tr
	remoteTrackMu.Unlock()
}

func getRemoteTrack(nodeID uint) (remoteUpgradeTrack, bool) {
	remoteTrackMu.RLock()
	tr, ok := remoteTracks[nodeID]
	remoteTrackMu.RUnlock()
	return tr, ok
}

func normalizeNodeArch(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "amd64", "x86_64":
		return "amd64"
	case "arm64", "aarch64":
		return "arm64"
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

func buildRemoteNodeClient(node model.Node, timeout time.Duration) (*http.Client, *http.Transport, string, string, error) {
	token, err := encrypt.StringDecrypt(node.Token)
	if err != nil {
		return nil, nil, "", "", err
	}
	caCert, _ := encrypt.StringDecrypt(node.CACert)
	clientCert, _ := encrypt.StringDecrypt(node.ClientCert)
	clientKey, _ := encrypt.StringDecrypt(node.ClientKey)

	mode := nodetls.VerifyMode(node.TLSVerifyMode)
	if mode == "" {
		mode = nodetls.ModeFingerprint
	}
	tr, err := nodetls.BuildHTTPTransport(nodetls.Config{
		Mode:        mode,
		Fingerprint: node.CertFingerprint,
		CACertPEM:   caCert,
		ClientCert:  clientCert,
		ClientKey:   clientKey,
	}, timeout)
	if err != nil {
		return nil, nil, "", "", err
	}
	client := &http.Client{Transport: tr, Timeout: timeout}
	baseURL := fmt.Sprintf("https://%s", net.JoinHostPort(node.Addr, strconv.Itoa(int(node.Port))))
	return client, tr, baseURL, token, nil
}

func (s *NodeOpsService) querySingleNodeUpgradeStatus(node model.Node) dto.RemoteNodeUpgradeStatus {
	res := dto.RemoteNodeUpgradeStatus{
		NodeID:   node.ID,
		NodeName: node.Name,
		Addr:     node.Addr,
		Port:     node.Port,
		Arch:     normalizeNodeArch(node.Arch),
		Version:  node.Version,
		State:    "idle",
		Backups:  []dto.RemoteBackupItem{},
	}

	track, hasTrack := getRemoteTrack(node.ID)
	recentTrack := hasTrack && time.Since(track.UpdatedAt) < 5*time.Minute

	// 若主控端仍在下载/推送包阶段，优先展示主控编排阶段
	if recentTrack && (track.State == "downloading_master" || track.State == "uploading") {
		res.State = track.State
		res.Step = track.Step
		res.Message = track.Message
		res.TargetVersion = track.TargetVersion
		res.TargetSha256 = track.TargetSha256
		res.UpdatedAt = track.UpdatedAt.Format("2006-01-02 15:04:05")
		res.Reachable = true
		return res
	}

	client, tr, baseURL, token, err := buildRemoteNodeClient(node, 8*time.Second)
	if err != nil {
		res.State = "failed"
		res.Error = err.Error()
		res.Message = "TLS 客户端初始化失败"
		return res
	}
	defer tr.CloseIdleConnections()

	body, err := doNodeAgentGET(client, baseURL+"/api/v2/settings/upgrade/status", token)
	if err != nil {
		if recentTrack && (track.State == "dispatched" || track.State == "restarting" || track.State == "rollback") {
			res.State = "restarting"
			res.Step = "restarting"
			res.Message = "受控机正在切换二进制并重启 zhiops-agent，请稍候..."
			res.TargetVersion = track.TargetVersion
			res.TargetSha256 = track.TargetSha256
			res.UpdatedAt = track.UpdatedAt.Format("2006-01-02 15:04:05")
			return res
		}
		if recentTrack && track.State == "failed" {
			res.State = "failed"
			res.Step = track.Step
			res.Message = track.Message
			res.Error = track.Error
			res.TargetVersion = track.TargetVersion
			return res
		}
		res.State = "unreachable"
		res.Error = err.Error()
		res.Message = "无法连接受控节点或受控端版本暂不支持远程升级接口"
		return res
	}

	var parsed struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			DeployMode    string                 `json:"deployMode"`
			Arch          string                 `json:"arch"`
			Version       string                 `json:"version"`
			Sha256        string                 `json:"sha256"`
			State         string                 `json:"state"`
			Step          string                 `json:"step"`
			Message       string                 `json:"message"`
			Error         string                 `json:"error"`
			TargetVersion string                 `json:"targetVersion"`
			TargetSha256  string                 `json:"targetSha256"`
			UpdatedAt     string                 `json:"updatedAt"`
			Backups       []dto.RemoteBackupItem `json:"backups"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || parsed.Code != http.StatusOK {
		res.State = "unreachable"
		if parsed.Message != "" {
			res.Error = parsed.Message
		} else if err != nil {
			res.Error = err.Error()
		}
		return res
	}

	res.Reachable = true
	res.DeployMode = parsed.Data.DeployMode
	if parsed.Data.Arch != "" {
		res.Arch = normalizeNodeArch(parsed.Data.Arch)
	}
	if parsed.Data.Version != "" {
		res.Version = parsed.Data.Version
		if parsed.Data.Version != node.Version {
			_ = nodeRepo.Update(node.ID, map[string]interface{}{"version": parsed.Data.Version, "status": "Healthy", "message": ""})
		}
	}
	res.Sha256 = parsed.Data.Sha256
	res.State = parsed.Data.State
	if res.State == "" {
		res.State = "idle"
	}
	res.Step = parsed.Data.Step
	res.Message = parsed.Data.Message
	res.Error = parsed.Data.Error
	res.TargetVersion = parsed.Data.TargetVersion
	res.TargetSha256 = parsed.Data.TargetSha256
	res.UpdatedAt = parsed.Data.UpdatedAt
	if parsed.Data.Backups != nil {
		res.Backups = parsed.Data.Backups
	}

	// 若主控刚推包失败，而受控机仍处于 idle，保留失败提示便于管理员排查
	if recentTrack && track.State == "failed" && res.State == "idle" {
		res.State = "failed"
		res.Step = track.Step
		res.Message = track.Message
		res.Error = track.Error
		res.TargetVersion = track.TargetVersion
	}
	return res
}

func (s *NodeOpsService) GetNodesUpgradeStatus(ids []uint) ([]dto.RemoteNodeUpgradeStatus, error) {
	var opts []global.DBOption
	if len(ids) > 0 {
		opts = append(opts, repo.WithByIDs(ids))
	}
	opts = append(opts, repo.WithNodeFavoriteDesc())
	nodes, err := nodeRepo.GetList(opts...)
	if err != nil {
		return nil, err
	}

	results := make([]dto.RemoteNodeUpgradeStatus, len(nodes))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for i, n := range nodes {
		wg.Add(1)
		go func(idx int, node model.Node) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[idx] = s.querySingleNodeUpgradeStatus(node)
		}(i, n)
	}
	wg.Wait()
	return results, nil
}

func (s *NodeOpsService) BatchUpgradeNodes(req dto.BatchUpgradeNodesReq) (*dto.BatchUpgradeNodesRes, error) {
	nodes, err := nodeRepo.GetList(repo.WithByIDs(req.IDs))
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return nil, buserr.New("ErrRecordNotFound")
	}

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "relay"
	}
	channel := strings.ToLower(strings.TrimSpace(req.Channel))
	if channel == "" {
		savedChannel, _ := settingRepo.GetValueByKey("UpgradeChannel")
		channel = upgradeUtil.NormalizeChannel(savedChannel)
	} else {
		channel = upgradeUtil.NormalizeChannel(channel)
	}
	concurrency := req.Concurrency
	if concurrency <= 0 {
		concurrency = 2
	} else if concurrency > 6 {
		concurrency = 6
	}

	upgradeSvc := &UpgradeService{}
	httpClient, err := upgradeSvc.loadHTTPClient(30 * time.Second)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var release upgradeUtil.GitHubRelease
	targetTag := strings.TrimSpace(req.Version)
	if targetTag != "" {
		cleanTag, tagErr := upgradeUtil.SanitizeTag(targetTag)
		if tagErr != nil {
			return nil, tagErr
		}
		targetTag = cleanTag
		_ = upgradeSvc.fetchJSON(ctx, httpClient, fmt.Sprintf("%s/releases/tags/%s", upgradeUtil.GitHubAPIBaseURL(), targetTag), &release)
	} else {
		apiURL := upgradeUtil.GitHubAPIBaseURL() + "/releases/latest"
		if channel == upgradeUtil.ChannelEdge {
			apiURL = upgradeUtil.GitHubAPIBaseURL() + "/releases/tags/" + upgradeUtil.EdgeTag
		}
		if err := upgradeSvc.fetchJSON(ctx, httpClient, apiURL, &release); err != nil {
			return nil, fmt.Errorf("fetch %s release metadata failed: %w", channel, err)
		}
		cleanTag, tagErr := upgradeUtil.SanitizeTag(release.TagName)
		if tagErr != nil {
			return nil, tagErr
		}
		targetTag = cleanTag
	}

	initialStatuses := make([]dto.RemoteNodeUpgradeStatus, 0, len(nodes))
	for _, n := range nodes {
		initState := "downloading_master"
		initMsg := fmt.Sprintf("主控端正在准备 %s 安装包...", targetTag)
		if mode == "direct" {
			initState = "dispatched"
			initMsg = fmt.Sprintf("正在下发直连升级指令 (%s)...", targetTag)
		}
		setRemoteTrack(n.ID, remoteUpgradeTrack{
			State:         initState,
			Step:          initState,
			Message:       initMsg,
			TargetVersion: targetTag,
		})
		initialStatuses = append(initialStatuses, dto.RemoteNodeUpgradeStatus{
			NodeID:        n.ID,
			NodeName:      n.Name,
			Addr:          n.Addr,
			Port:          n.Port,
			Arch:          normalizeNodeArch(n.Arch),
			Version:       n.Version,
			State:         initState,
			Step:          initState,
			Message:       initMsg,
			TargetVersion: targetTag,
			Reachable:     true,
			Backups:       []dto.RemoteBackupItem{},
		})
	}

	go s.runBatchUpgradeBackground(nodes, mode, channel, targetTag, release, concurrency)

	return &dto.BatchUpgradeNodesRes{
		Mode:          mode,
		Channel:       channel,
		TargetVersion: targetTag,
		Nodes:         initialStatuses,
	}, nil
}

type stagedRelayPackage struct {
	Path      string
	Filename  string
	Sha256    string
	Err       error
}

func (s *NodeOpsService) runBatchUpgradeBackground(
	nodes []model.Node,
	mode, channel, targetTag string,
	release upgradeUtil.GitHubRelease,
	concurrency int,
) {
	upgradeSvc := &UpgradeService{}

	// 确定各受控节点的准确架构
	nodeArchMap := make(map[uint]string, len(nodes))
	archSet := make(map[string]struct{})
	for _, n := range nodes {
		arch := normalizeNodeArch(n.Arch)
		if arch == "" {
			st := s.querySingleNodeUpgradeStatus(n)
			arch = normalizeNodeArch(st.Arch)
			if arch != "" {
				_ = nodeRepo.Update(n.ID, map[string]interface{}{"arch": arch})
			}
		}
		if arch == "" {
			arch = "amd64"
		}
		nodeArchMap[n.ID] = arch
		archSet[arch] = struct{}{}
	}

	// 中转模式：按架构由主控端统一下载并校验安装包，避免多台内网机重复拉取或无法出网
	relayPkgs := make(map[string]stagedRelayPackage)
	if mode == "relay" {
		dlClient, err := upgradeSvc.loadHTTPClient(5 * time.Minute)
		if err != nil {
			for _, n := range nodes {
				setRemoteTrack(n.ID, remoteUpgradeTrack{
					State: "failed", Step: "downloading_master",
					Message: "初始化下载客户端失败", Error: err.Error(), TargetVersion: targetTag,
				})
			}
			return
		}
		relayDir := filepath.Join(upgradeUtil.UpgradeTmpDir(global.CONF.Base.InstallDir), "relay", targetTag)
		_ = os.MkdirAll(relayDir, 0755)

		for arch := range archSet {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			assetName, expectedSha, downloadURL, _ := upgradeSvc.resolveTargetSha256(ctx, dlClient, &release, targetTag, arch)
			if expectedSha == "" {
				cancel()
				relayPkgs[arch] = stagedRelayPackage{Err: fmt.Errorf("missing sha256 checksum for %s/%s", targetTag, arch)}
				continue
			}
			pkgPath := filepath.Join(relayDir, assetName)
			needDownload := true
			if _, statErr := os.Stat(pkgPath); statErr == nil {
				if _, verifyErr := upgradeUtil.VerifyFileSHA256(pkgPath, expectedSha); verifyErr == nil {
					needDownload = false
				}
			}
			if needDownload {
				if dlErr := upgradeSvc.downloadToFile(ctx, dlClient, downloadURL, pkgPath); dlErr != nil {
					cancel()
					relayPkgs[arch] = stagedRelayPackage{Err: fmt.Errorf("download %s failed: %w", assetName, dlErr)}
					continue
				}
				if _, verifyErr := upgradeUtil.VerifyFileSHA256(pkgPath, expectedSha); verifyErr != nil {
					_ = os.Remove(pkgPath)
					cancel()
					relayPkgs[arch] = stagedRelayPackage{Err: fmt.Errorf("verify sha256 failed: %w", verifyErr)}
					continue
				}
			}
			if valErr := upgradeUtil.ValidateArchive(pkgPath, arch, false); valErr != nil {
				_ = os.Remove(pkgPath)
				cancel()
				relayPkgs[arch] = stagedRelayPackage{Err: fmt.Errorf("validate archive failed: %w", valErr)}
				continue
			}
			cancel()
			relayPkgs[arch] = stagedRelayPackage{
				Path:     pkgPath,
				Filename: assetName,
				Sha256:   expectedSha,
			}
		}
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, concurrency)
	for _, n := range nodes {
		wg.Add(1)
		go func(node model.Node) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			arch := nodeArchMap[node.ID]
			if mode == "relay" {
				pkg := relayPkgs[arch]
				if pkg.Err != nil {
					setRemoteTrack(node.ID, remoteUpgradeTrack{
						State: "failed", Step: "downloading_master",
						Message: "主控准备安装包失败", Error: pkg.Err.Error(), TargetVersion: targetTag,
					})
					return
				}
				s.pushRelayPackageToNode(node, targetTag, pkg)
				return
			}
			s.triggerDirectUpgradeOnNode(node, channel, targetTag)
		}(n)
	}
	wg.Wait()
}

func (s *NodeOpsService) pushRelayPackageToNode(node model.Node, targetTag string, pkg stagedRelayPackage) {
	setRemoteTrack(node.ID, remoteUpgradeTrack{
		State: "uploading", Step: "uploading",
		Message:       fmt.Sprintf("正在流式推送 %s 至受控机...", pkg.Filename),
		TargetVersion: targetTag, TargetSha256: pkg.Sha256,
	})

	f, err := os.Open(pkg.Path)
	if err != nil {
		setRemoteTrack(node.ID, remoteUpgradeTrack{
			State: "failed", Step: "uploading",
			Message: "读取暂存安装包失败", Error: err.Error(), TargetVersion: targetTag,
		})
		return
	}
	defer f.Close()
	stat, _ := f.Stat()

	client, tr, baseURL, token, err := buildRemoteNodeClient(node, 5*time.Minute)
	if err != nil {
		setRemoteTrack(node.ID, remoteUpgradeTrack{
			State: "failed", Step: "uploading",
			Message: "创建受控机 TLS 连接失败", Error: err.Error(), TargetVersion: targetTag,
		})
		return
	}
	defer tr.CloseIdleConnections()

	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/v2/settings/upgrade/upload", f)
	if err != nil {
		setRemoteTrack(node.ID, remoteUpgradeTrack{
			State: "failed", Step: "uploading",
			Message: "构造推送请求失败", Error: err.Error(), TargetVersion: targetTag,
		})
		return
	}
	if stat != nil {
		req.ContentLength = stat.Size()
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("ZhiOps-Node-Token", token)
	req.Header.Set("Proxy-Id", token)
	req.Header.Set("X-ZhiOps-Version", targetTag)
	req.Header.Set("X-ZhiOps-Sha256", pkg.Sha256)
	req.Header.Set("X-ZhiOps-Filename", pkg.Filename)

	resp, err := client.Do(req)
	if err != nil {
		setRemoteTrack(node.ID, remoteUpgradeTrack{
			State: "failed", Step: "uploading",
			Message: "推送安装包到受控机失败", Error: err.Error(), TargetVersion: targetTag,
		})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err := checkAgentJSONResponse(resp.StatusCode, body); err != nil {
		setRemoteTrack(node.ID, remoteUpgradeTrack{
			State: "failed", Step: "uploading",
			Message: "受控机拒绝或校验失败", Error: err.Error(), TargetVersion: targetTag,
		})
		return
	}

	setRemoteTrack(node.ID, remoteUpgradeTrack{
		State: "dispatched", Step: "replacing",
		Message:       "安装包已送达并通过校验，受控机正在执行原地升级...",
		TargetVersion: targetTag, TargetSha256: pkg.Sha256,
	})
}

func (s *NodeOpsService) triggerDirectUpgradeOnNode(node model.Node, channel, targetTag string) {
	client, tr, baseURL, token, err := buildRemoteNodeClient(node, 30*time.Second)
	if err != nil {
		setRemoteTrack(node.ID, remoteUpgradeTrack{
			State: "failed", Step: "dispatch",
			Message: "创建受控机 TLS 连接失败", Error: err.Error(), TargetVersion: targetTag,
		})
		return
	}
	defer tr.CloseIdleConnections()

	payload := map[string]string{
		"channel": channel,
		"version": targetTag,
		"repoUrl": global.RepoURL(),
		"apiUrl":  upgradeUtil.GitHubAPIBaseURL(),
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/v2/settings/upgrade/direct", bytes.NewReader(raw))
	if err != nil {
		setRemoteTrack(node.ID, remoteUpgradeTrack{
			State: "failed", Step: "dispatch",
			Message: "构造直连升级请求失败", Error: err.Error(), TargetVersion: targetTag,
		})
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("ZhiOps-Node-Token", token)
	req.Header.Set("Proxy-Id", token)

	resp, err := client.Do(req)
	if err != nil {
		setRemoteTrack(node.ID, remoteUpgradeTrack{
			State: "failed", Step: "dispatch",
			Message: "下发直连升级指令失败", Error: err.Error(), TargetVersion: targetTag,
		})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err := checkAgentJSONResponse(resp.StatusCode, body); err != nil {
		setRemoteTrack(node.ID, remoteUpgradeTrack{
			State: "failed", Step: "dispatch",
			Message: "受控机执行直连升级失败", Error: err.Error(), TargetVersion: targetTag,
		})
		return
	}

	setRemoteTrack(node.ID, remoteUpgradeTrack{
		State: "dispatched", Step: "downloading",
		Message:       "受控机已启动直连下载与原地升级...",
		TargetVersion: targetTag,
	})
}

func (s *NodeOpsService) RollbackRemoteNode(req dto.RemoteRollbackNodeReq) error {
	node, err := nodeRepo.Get(repo.WithByID(req.NodeID))
	if err != nil || node.ID == 0 {
		return buserr.New("ErrRecordNotFound")
	}
	client, tr, baseURL, token, err := buildRemoteNodeClient(node, 20*time.Second)
	if err != nil {
		return err
	}
	defer tr.CloseIdleConnections()

	raw, _ := json.Marshal(map[string]string{"backupDir": strings.TrimSpace(req.BackupDir)})
	httpReq, err := http.NewRequest(http.MethodPost, baseURL+"/api/v2/settings/upgrade/rollback", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("ZhiOps-Node-Token", token)
	httpReq.Header.Set("Proxy-Id", token)

	resp, err := client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err := checkAgentJSONResponse(resp.StatusCode, body); err != nil {
		return err
	}

	setRemoteTrack(node.ID, remoteUpgradeTrack{
		State:   "rollback",
		Step:    "rollback",
		Message: "受控机已启动回滚任务并重启服务...",
	})
	return nil
}

func checkAgentJSONResponse(statusCode int, body []byte) error {
	var parsed struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &parsed); err == nil {
		if statusCode == http.StatusOK && parsed.Code == http.StatusOK {
			return nil
		}
		if parsed.Message != "" {
			return errors.New(parsed.Message)
		}
	}
	if statusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %s", statusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

func (s *NodeOpsService) BatchExecNodes(req dto.BatchExecNodesReq) (*dto.BatchExecNodesRes, error) {
	command := strings.TrimSpace(req.Command)
	if command == "" {
		return nil, errors.New("command is required")
	}
	timeoutSec := req.TimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = 60
	} else if timeoutSec > 300 {
		timeoutSec = 300
	}
	concurrency := req.Concurrency
	if concurrency <= 0 {
		concurrency = 5
	} else if concurrency > 10 {
		concurrency = 10
	}

	// 去重节点名并保持请求顺序
	seen := make(map[string]struct{}, len(req.NodeNames))
	targets := make([]string, 0, len(req.NodeNames))
	for _, rawName := range req.NodeNames {
		name := strings.TrimSpace(rawName)
		if name == "" {
			continue
		}
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		targets = append(targets, name)
	}
	if len(targets) == 0 {
		return nil, errors.New("at least one target node is required")
	}

	nodes, _ := nodeRepo.GetList()
	nodeMap := make(map[string]model.Node, len(nodes))
	for _, n := range nodes {
		nodeMap[n.Name] = n
	}

	results := make([]dto.BatchExecNodeResult, len(targets))
	var wg sync.WaitGroup
	sem := make(chan struct{}, concurrency)

	for i, name := range targets {
		wg.Add(1)
		go func(idx int, nodeName string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if nodeName == "local" {
				results[idx] = execCommandOnLocal(command, req.WorkDir, timeoutSec)
				return
			}
			node, ok := nodeMap[nodeName]
			if !ok {
				results[idx] = dto.BatchExecNodeResult{
					NodeName: nodeName,
					Success:  false,
					ExitCode: -1,
					Error:    fmt.Sprintf("node %s not found", nodeName),
				}
				return
			}
			results[idx] = execCommandOnRemote(node, command, req.WorkDir, timeoutSec)
		}(i, name)
	}
	wg.Wait()

	res := &dto.BatchExecNodesRes{
		Total:   len(results),
		Results: results,
	}
	for _, item := range results {
		if item.Success {
			res.Succeeded++
		} else {
			res.Failed++
		}
	}
	return res, nil
}

func execCommandOnLocal(command, workDir string, timeoutSec int) dto.BatchExecNodeResult {
	res := dto.BatchExecNodeResult{NodeName: "local", ExitCode: -1}
	payload, _ := json.Marshal(map[string]interface{}{
		"command":    command,
		"timeoutSec": timeoutSec,
		"workDir":    workDir,
	})
	httpTimeout := time.Duration(timeoutSec+10) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), httpTimeout)
	defer cancel()

	data, err := proxy_local.NewLocalClientWithContext(ctx, "/api/v2/settings/node/exec", http.MethodPost, bytes.NewReader(payload), nil, httpTimeout)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	raw, _ := json.Marshal(data)
	var parsed struct {
		ExitCode   int    `json:"exitCode"`
		Stdout     string `json:"stdout"`
		Stderr     string `json:"stderr"`
		DurationMs int64  `json:"durationMs"`
		TimedOut   bool   `json:"timedOut"`
		Truncated  bool   `json:"truncated"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		res.Error = err.Error()
		return res
	}
	res.ExitCode = parsed.ExitCode
	res.Stdout = parsed.Stdout
	res.Stderr = parsed.Stderr
	res.DurationMs = parsed.DurationMs
	res.TimedOut = parsed.TimedOut
	res.Truncated = parsed.Truncated
	res.Success = !parsed.TimedOut && parsed.ExitCode == 0
	return res
}

func execCommandOnRemote(node model.Node, command, workDir string, timeoutSec int) dto.BatchExecNodeResult {
	res := dto.BatchExecNodeResult{NodeName: node.Name, ExitCode: -1}
	httpTimeout := time.Duration(timeoutSec+10) * time.Second
	client, tr, baseURL, token, err := buildRemoteNodeClient(node, httpTimeout)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer tr.CloseIdleConnections()

	payload, _ := json.Marshal(map[string]interface{}{
		"command":    command,
		"timeoutSec": timeoutSec,
		"workDir":    workDir,
	})
	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/v2/settings/node/exec", bytes.NewReader(payload))
	if err != nil {
		res.Error = err.Error()
		return res
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("ZhiOps-Node-Token", token)
	req.Header.Set("Proxy-Id", token)

	resp, err := client.Do(req)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		res.Error = err.Error()
		return res
	}

	var parsed struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			ExitCode   int    `json:"exitCode"`
			Stdout     string `json:"stdout"`
			Stderr     string `json:"stderr"`
			DurationMs int64  `json:"durationMs"`
			TimedOut   bool   `json:"timedOut"`
			Truncated  bool   `json:"truncated"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		res.Error = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		return res
	}
	if resp.StatusCode != http.StatusOK || parsed.Code != http.StatusOK {
		if parsed.Message != "" {
			res.Error = parsed.Message
		} else {
			res.Error = fmt.Sprintf("HTTP %d (code=%d)", resp.StatusCode, parsed.Code)
		}
		return res
	}
	res.ExitCode = parsed.Data.ExitCode
	res.Stdout = parsed.Data.Stdout
	res.Stderr = parsed.Data.Stderr
	res.DurationMs = parsed.Data.DurationMs
	res.TimedOut = parsed.Data.TimedOut
	res.Truncated = parsed.Data.Truncated
	res.Success = !parsed.Data.TimedOut && parsed.Data.ExitCode == 0
	return res
}
