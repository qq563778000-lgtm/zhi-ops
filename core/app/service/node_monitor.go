package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/core/buserr"
	"github.com/qq563778000-lgtm/zhi-ops/core/global"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/encrypt"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/nodealert"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/nodetls"
	"github.com/qq563778000-lgtm/zhi-ops/core/utils/req_helper/proxy_local"
	"gorm.io/gorm"
)

const nodeMonitorConfigSettingKey = "NodeMonitorConfig"

type NodeMonitorService struct{}

type INodeMonitorService interface {
	GetOverview() (*dto.ClusterOverviewRes, error)
	GetMetricHistory(req dto.NodeMetricHistoryReq) (*dto.NodeMetricHistoryRes, error)
	TriggerCollectNow() (*dto.ClusterOverviewRes, error)
	GetMonitorConfig() dto.NodeMonitorConfig
	UpdateMonitorConfig(cfg dto.NodeMonitorConfig) error

	ListAlertChannels() ([]dto.NodeAlertChannelInfo, error)
	CreateAlertChannel(req dto.NodeAlertChannelCreate) (*dto.NodeAlertChannelInfo, error)
	UpdateAlertChannel(req dto.NodeAlertChannelUpdate) error
	DeleteAlertChannels(ids []uint) error
	TestAlertChannel(req dto.NodeAlertChannelTestReq) error

	SearchAlertEvents(req dto.NodeAlertEventSearch) (int64, []dto.NodeAlertEventInfo, error)
	AckAlertEvents(ids []uint) error
	CleanAlertEvents() error
}

func NewINodeMonitorService() INodeMonitorService {
	return &NodeMonitorService{}
}

var (
	nodeMonitorRepo = repo.NewINodeMonitorRepo()

	monitorStartOnce sync.Once
	monitorRunning   atomic.Bool
	monitorWakeCh    = make(chan struct{}, 1)

	snapshotMu    sync.RWMutex
	snapshotCache = make(map[string]dto.NodeRealtimeSnapshot)
	lastSampledAt time.Time

	alertStateMu   sync.Mutex
	failStreakMap  = make(map[string]int)
	lastAlertAtMap = make(map[string]time.Time)
	lastPruneAt    time.Time
)

func DefaultNodeMonitorConfig() dto.NodeMonitorConfig {
	return dto.NodeMonitorConfig{
		Enabled:          true,
		IntervalSec:      30,
		RetentionDays:    7,
		OfflineFailCount: 2,
		CPUThreshold:     90,
		MemoryThreshold:  90,
		DiskThreshold:    90,
		CooldownMinutes:  15,
	}
}

func sanitizeMonitorConfig(cfg dto.NodeMonitorConfig) dto.NodeMonitorConfig {
	def := DefaultNodeMonitorConfig()
	if cfg.IntervalSec < 15 {
		cfg.IntervalSec = def.IntervalSec
	} else if cfg.IntervalSec > 300 {
		cfg.IntervalSec = 300
	}
	if cfg.RetentionDays < 1 {
		cfg.RetentionDays = def.RetentionDays
	} else if cfg.RetentionDays > 90 {
		cfg.RetentionDays = 90
	}
	if cfg.OfflineFailCount < 1 {
		cfg.OfflineFailCount = 1
	} else if cfg.OfflineFailCount > 10 {
		cfg.OfflineFailCount = 10
	}
	if cfg.CPUThreshold < 0 || cfg.CPUThreshold > 100 {
		cfg.CPUThreshold = def.CPUThreshold
	}
	if cfg.MemoryThreshold < 0 || cfg.MemoryThreshold > 100 {
		cfg.MemoryThreshold = def.MemoryThreshold
	}
	if cfg.DiskThreshold < 0 || cfg.DiskThreshold > 100 {
		cfg.DiskThreshold = def.DiskThreshold
	}
	if cfg.CooldownMinutes < 1 {
		cfg.CooldownMinutes = def.CooldownMinutes
	} else if cfg.CooldownMinutes > 1440 {
		cfg.CooldownMinutes = 1440
	}
	return cfg
}

func StartNodeMonitor() {
	monitorStartOnce.Do(func() {
		go runNodeMonitorLoop()
	})
}

func runNodeMonitorLoop() {
	// 启动后稍等本地 agent 就绪再执行首次巡检
	time.Sleep(3 * time.Second)
	svc := &NodeMonitorService{}
	for {
		cfg := svc.GetMonitorConfig()
		if cfg.Enabled {
			svc.collectOnce(cfg)
		}
		wait := time.Duration(cfg.IntervalSec) * time.Second
		if wait < 15*time.Second {
			wait = 30 * time.Second
		}
		timer := time.NewTimer(wait)
		select {
		case <-timer.C:
		case <-monitorWakeCh:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
		}
	}
}

func GetCachedNodeSnapshot(nodeName string) (dto.NodeRealtimeSnapshot, bool) {
	snapshotMu.RLock()
	defer snapshotMu.RUnlock()
	snap, ok := snapshotCache[nodeName]
	return snap, ok
}

func (s *NodeMonitorService) GetMonitorConfig() dto.NodeMonitorConfig {
	def := DefaultNodeMonitorConfig()
	if global.DB == nil {
		return def
	}
	raw, err := settingRepo.GetValueByKey(nodeMonitorConfigSettingKey)
	if err != nil || strings.TrimSpace(raw) == "" {
		return def
	}
	var cfg dto.NodeMonitorConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return def
	}
	return sanitizeMonitorConfig(cfg)
}

func (s *NodeMonitorService) UpdateMonitorConfig(cfg dto.NodeMonitorConfig) error {
	normalized := sanitizeMonitorConfig(cfg)
	raw, err := json.Marshal(normalized)
	if err != nil {
		return err
	}
	if err := settingRepo.UpdateOrCreate(nodeMonitorConfigSettingKey, string(raw)); err != nil {
		return err
	}
	select {
	case monitorWakeCh <- struct{}{}:
	default:
	}
	return nil
}

func (s *NodeMonitorService) TriggerCollectNow() (*dto.ClusterOverviewRes, error) {
	cfg := s.GetMonitorConfig()
	s.collectOnce(cfg)
	return s.GetOverview()
}

type agentDashboardSnapshot struct {
	CPUTotal          int     `json:"cpuTotal"`
	CPUUsedPercent    float64 `json:"cpuUsedPercent"`
	MemoryTotal       uint64  `json:"memoryTotal"`
	MemoryUsed        uint64  `json:"memoryUsed"`
	MemoryUsedPercent float64 `json:"memoryUsedPercent"`
	Load1             float64 `json:"load1"`
	Load5             float64 `json:"load5"`
	Load15            float64 `json:"load15"`
	NetBytesSent      uint64  `json:"netBytesSent"`
	NetBytesRecv      uint64  `json:"netBytesRecv"`
	DiskData          []struct {
		Path        string  `json:"path"`
		Device      string  `json:"device"`
		Total       uint64  `json:"total"`
		Used        uint64  `json:"used"`
		UsedPercent float64 `json:"usedPercent"`
	} `json:"diskData"`
}

func summarizeDiskUsage(snap *agentDashboardSnapshot) (total uint64, used uint64, pct float64) {
	if snap == nil || len(snap.DiskData) == 0 {
		return 0, 0, 0
	}
	seenDev := make(map[string]struct{}, len(snap.DiskData))
	for _, d := range snap.DiskData {
		if d.Total == 0 {
			continue
		}
		key := strings.TrimSpace(d.Device)
		if key == "" {
			key = d.Path
		}
		if _, dup := seenDev[key]; dup {
			continue
		}
		seenDev[key] = struct{}{}
		total += d.Total
		used += d.Used
	}
	if total > 0 {
		pct = round2(float64(used) * 100 / float64(total))
	}
	return total, used, pct
}

func round2(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*100) / 100
}

func (s *NodeMonitorService) collectOnce(cfg dto.NodeMonitorConfig) {
	if global.DB == nil {
		return
	}
	if !monitorRunning.CompareAndSwap(false, true) {
		return
	}
	defer monitorRunning.Store(false)

	now := time.Now()
	nodes, err := nodeRepo.GetList(repo.WithNodeFavoriteDesc())
	if err != nil {
		if global.LOG != nil {
			global.LOG.Warnf("[node-monitor] list nodes failed: %v", err)
		}
		return
	}
	groupMap := (&NodeService{}).loadGroupMap()
	masterVersion, _ := settingRepo.GetValueByKey("SystemVersion")
	masterVersion = strings.TrimSpace(masterVersion)

	type targetJob struct {
		isLocal bool
		node    model.Node
	}
	jobs := make([]targetJob, 0, len(nodes)+1)
	jobs = append(jobs, targetJob{isLocal: true})
	for _, n := range nodes {
		jobs = append(jobs, targetJob{node: n})
	}

	results := make([]dto.NodeRealtimeSnapshot, len(jobs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)

	for idx, job := range jobs {
		wg.Add(1)
		go func(i int, j targetJob) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if j.isLocal {
				results[i] = s.collectLocalNode(masterVersion, now)
				return
			}
			results[i] = s.collectRemoteNode(j.node, groupMap, now)
		}(idx, job)
	}
	wg.Wait()

	// 更新内存快照 & 清理已删除节点缓存
	activeNames := make(map[string]struct{}, len(results))
	metricRows := make([]model.NodeMetric, 0, len(results))
	for _, snap := range results {
		activeNames[snap.NodeName] = struct{}{}
		metricRows = append(metricRows, model.NodeMetric{
			NodeID:            snap.NodeID,
			NodeName:          snap.NodeName,
			Status:            snap.Status,
			LatencyMs:         snap.LatencyMs,
			CPUTotal:          snap.CPUTotal,
			CPUUsedPercent:    snap.CPUUsedPercent,
			MemoryTotal:       snap.MemoryTotal,
			MemoryUsed:        snap.MemoryUsed,
			MemoryUsedPercent: snap.MemoryUsedPercent,
			DiskTotal:         snap.DiskTotal,
			DiskUsed:          snap.DiskUsed,
			DiskUsedPercent:   snap.DiskUsedPercent,
			Load1:             snap.Load1,
			Load5:             snap.Load5,
			Load15:            snap.Load15,
			NetBytesSent:      snap.NetBytesSent,
			NetBytesRecv:      snap.NetBytesRecv,
			SampledAt:         now,
		})
	}

	snapshotMu.Lock()
	for name := range snapshotCache {
		if _, ok := activeNames[name]; !ok {
			delete(snapshotCache, name)
		}
	}
	for _, snap := range results {
		snapshotCache[snap.NodeName] = snap
	}
	lastSampledAt = now
	snapshotMu.Unlock()

	if err := nodeMonitorRepo.CreateMetrics(metricRows); err != nil && global.LOG != nil {
		global.LOG.Warnf("[node-monitor] persist metrics failed: %v", err)
	}

	for _, snap := range results {
		s.evaluateAlerts(cfg, snap, now)
	}

	s.pruneIfDue(cfg, now)
}

func (s *NodeMonitorService) collectLocalNode(masterVersion string, now time.Time) dto.NodeRealtimeSnapshot {
	snap := dto.NodeRealtimeSnapshot{
		NodeID:      0,
		NodeName:    "local",
		GroupBelong: "Default",
		Addr:        "127.0.0.1",
		Port:        0,
		IsLocal:     true,
		Status:      "Unhealthy",
		Version:     masterVersion,
		SampledAt:   now.Format("2006-01-02 15:04:05"),
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	healthData, err := proxy_local.NewLocalClientWithContext(ctx, "/api/v2/health/check", http.MethodGet, nil, nil, 6*time.Second)
	snap.LatencyMs = time.Since(start).Milliseconds()
	if err != nil {
		snap.Message = err.Error()
		return snap
	}
	if raw, mErr := json.Marshal(healthData); mErr == nil {
		var h struct {
			Version  string `json:"version"`
			Hostname string `json:"hostname"`
			OS       string `json:"os"`
			Arch     string `json:"arch"`
		}
		if json.Unmarshal(raw, &h) == nil {
			if h.Version != "" {
				snap.Version = h.Version
			}
			snap.Hostname = h.Hostname
			snap.OS = h.OS
			snap.Arch = h.Arch
		}
	}
	snap.Status = "Healthy"

	dashCtx, dashCancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer dashCancel()
	dashData, err := proxy_local.NewLocalClientWithContext(dashCtx, "/api/v2/dashboard/current/all/all", http.MethodGet, nil, nil, 6*time.Second)
	if err != nil {
		dashData, err = proxy_local.NewLocalClientWithContext(dashCtx, "/api/v2/dashboard/current/node", http.MethodGet, nil, nil, 6*time.Second)
	}
	if err == nil && dashData != nil {
		if raw, mErr := json.Marshal(dashData); mErr == nil {
			var parsed agentDashboardSnapshot
			if json.Unmarshal(raw, &parsed) == nil {
				applyDashboardSnapshot(&snap, &parsed)
			}
		}
	}
	return snap
}

func (s *NodeMonitorService) collectRemoteNode(node model.Node, groupMap map[uint]string, now time.Time) dto.NodeRealtimeSnapshot {
	groupName := groupMap[node.GroupID]
	if groupName == "" {
		groupName = "Default"
	}
	snap := dto.NodeRealtimeSnapshot{
		NodeID:      node.ID,
		NodeName:    node.Name,
		GroupBelong: groupName,
		Addr:        node.Addr,
		Port:        node.Port,
		IsLocal:     false,
		Status:      "Unhealthy",
		Version:     node.Version,
		Hostname:    node.Hostname,
		OS:          node.OS,
		Arch:        node.Arch,
		SampledAt:   now.Format("2006-01-02 15:04:05"),
	}

	token, _ := encrypt.StringDecrypt(node.Token)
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
	}, 8*time.Second)
	if err != nil {
		snap.Message = err.Error()
		_ = nodeRepo.Update(node.ID, map[string]interface{}{"status": snap.Status, "message": snap.Message})
		return snap
	}
	defer tr.CloseIdleConnections()

	client := &http.Client{Transport: tr, Timeout: 8 * time.Second}
	hostPort := net.JoinHostPort(node.Addr, strconv.Itoa(int(node.Port)))

	start := time.Now()
	healthBody, err := doNodeAgentGET(client, fmt.Sprintf("https://%s/api/v2/health/check", hostPort), token)
	snap.LatencyMs = time.Since(start).Milliseconds()
	if err != nil {
		snap.Message = err.Error()
		_ = nodeRepo.Update(node.ID, map[string]interface{}{"status": snap.Status, "message": snap.Message})
		return snap
	}

	var healthResp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Version  string `json:"version"`
			Hostname string `json:"hostname"`
			OS       string `json:"os"`
			Arch     string `json:"arch"`
		} `json:"data"`
	}
	if err := json.Unmarshal(healthBody, &healthResp); err != nil || healthResp.Code != http.StatusOK {
		if healthResp.Message != "" {
			snap.Message = healthResp.Message
		} else if err != nil {
			snap.Message = err.Error()
		} else {
			snap.Message = fmt.Sprintf("health check failed with code %d", healthResp.Code)
		}
		_ = nodeRepo.Update(node.ID, map[string]interface{}{"status": snap.Status, "message": snap.Message})
		return snap
	}

	snap.Status = "Healthy"
	snap.Message = ""
	if healthResp.Data.Version != "" {
		snap.Version = healthResp.Data.Version
	}
	if healthResp.Data.Hostname != "" {
		snap.Hostname = healthResp.Data.Hostname
	}
	if healthResp.Data.OS != "" {
		snap.OS = healthResp.Data.OS
	}
	if healthResp.Data.Arch != "" {
		snap.Arch = healthResp.Data.Arch
	}

	updates := map[string]interface{}{
		"status":  snap.Status,
		"message": "",
	}
	if snap.Version != "" {
		updates["version"] = snap.Version
	}
	if snap.Hostname != "" {
		updates["hostname"] = snap.Hostname
	}
	if snap.OS != "" {
		updates["os"] = snap.OS
	}
	if snap.Arch != "" {
		updates["arch"] = snap.Arch
	}
	_ = nodeRepo.Update(node.ID, updates)

	dashBody, err := doNodeAgentGET(client, fmt.Sprintf("https://%s/api/v2/dashboard/current/all/all", hostPort), token)
	if err != nil {
		dashBody, err = doNodeAgentGET(client, fmt.Sprintf("https://%s/api/v2/dashboard/current/node", hostPort), token)
	}
	if err == nil {
		var dashResp struct {
			Code int                    `json:"code"`
			Data agentDashboardSnapshot `json:"data"`
		}
		if json.Unmarshal(dashBody, &dashResp) == nil && dashResp.Code == http.StatusOK {
			applyDashboardSnapshot(&snap, &dashResp.Data)
		}
	}
	return snap
}

func doNodeAgentGET(client *http.Client, targetURL, token string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("ZhiOps-Node-Token", token)
	req.Header.Set("Proxy-Id", token)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return body, nil
}

func applyDashboardSnapshot(snap *dto.NodeRealtimeSnapshot, dash *agentDashboardSnapshot) {
	if snap == nil || dash == nil {
		return
	}
	snap.CPUTotal = dash.CPUTotal
	snap.CPUUsedPercent = round2(dash.CPUUsedPercent)
	snap.MemoryTotal = dash.MemoryTotal
	snap.MemoryUsed = dash.MemoryUsed
	snap.MemoryUsedPercent = round2(dash.MemoryUsedPercent)
	snap.Load1 = round2(dash.Load1)
	snap.Load5 = round2(dash.Load5)
	snap.Load15 = round2(dash.Load15)
	snap.NetBytesSent = dash.NetBytesSent
	snap.NetBytesRecv = dash.NetBytesRecv
	snap.DiskTotal, snap.DiskUsed, snap.DiskUsedPercent = summarizeDiskUsage(dash)
}

func (s *NodeMonitorService) evaluateAlerts(cfg dto.NodeMonitorConfig, snap dto.NodeRealtimeSnapshot, now time.Time) {
	alertStateMu.Lock()
	if snap.Status != "Healthy" {
		failStreakMap[snap.NodeName]++
		streak := failStreakMap[snap.NodeName]
		alertStateMu.Unlock()

		if streak >= cfg.OfflineFailCount {
			if _, err := nodeMonitorRepo.FindOpenEvent(snap.NodeName, "offline"); errors.Is(err, gorm.ErrRecordNotFound) {
				title := fmt.Sprintf("[节点离线] %s 连续 %d 次巡检不可达", snap.NodeName, streak)
				msg := snap.Message
				if msg == "" {
					msg = "节点健康检查失败"
				}
				s.fireAlertEvent(snap, "offline", "critical", title, msg, now)
			}
		}
		return
	}

	failStreakMap[snap.NodeName] = 0
	alertStateMu.Unlock()

	// 若此前存在离线未恢复事件，则自动恢复并推送恢复通知
	if openOffline, err := nodeMonitorRepo.FindOpenEvent(snap.NodeName, "offline"); err == nil && openOffline.ID != 0 {
		resolvedAt := now
		_ = nodeMonitorRepo.UpdateEvent(openOffline.ID, map[string]interface{}{
			"status":      "resolved",
			"resolved_at": &resolvedAt,
		})
		title := fmt.Sprintf("[节点恢复] %s 已恢复在线", snap.NodeName)
		detail := fmt.Sprintf("延迟 %dms，版本 %s", snap.LatencyMs, snap.Version)
		s.notifyChannels(nodealert.Message{
			Title:     title,
			Content:   detail,
			Severity:  "info",
			EventType: "recovered",
			NodeName:  snap.NodeName,
			NodeAddr:  formatNodeAddr(snap),
			Status:    "resolved",
			FiredAt:   now.Format("2006-01-02 15:04:05"),
		})
		ev := &model.NodeAlertEvent{
			NodeID:       snap.NodeID,
			NodeName:     snap.NodeName,
			EventType:    "recovered",
			Severity:     "info",
			Title:        title,
			Message:      detail,
			Status:       "resolved",
			Notified:     true,
			Acknowledged: true,
			FiredAt:      now,
			ResolvedAt:   &resolvedAt,
		}
		_ = nodeMonitorRepo.CreateEvent(ev)
	}

	s.evaluateThresholdAlert(cfg, snap, "cpu_high", "CPU 使用率过高", snap.CPUUsedPercent, cfg.CPUThreshold, now)
	s.evaluateThresholdAlert(cfg, snap, "memory_high", "内存使用率过高", snap.MemoryUsedPercent, cfg.MemoryThreshold, now)
	s.evaluateThresholdAlert(cfg, snap, "disk_high", "磁盘使用率过高", snap.DiskUsedPercent, cfg.DiskThreshold, now)
}

func (s *NodeMonitorService) evaluateThresholdAlert(
	cfg dto.NodeMonitorConfig,
	snap dto.NodeRealtimeSnapshot,
	eventType, label string,
	value, threshold float64,
	now time.Time,
) {
	if threshold <= 0 {
		return
	}
	if value >= threshold {
		key := snap.NodeName + ":" + eventType
		alertStateMu.Lock()
		lastAt := lastAlertAtMap[key]
		inCooldown := !lastAt.IsZero() && now.Sub(lastAt) < time.Duration(cfg.CooldownMinutes)*time.Minute
		if !inCooldown {
			lastAlertAtMap[key] = now
		}
		alertStateMu.Unlock()

		if inCooldown {
			return
		}
		if _, err := nodeMonitorRepo.FindOpenEvent(snap.NodeName, eventType); err == nil {
			return
		}
		title := fmt.Sprintf("[资源告警] %s %s (%.1f%%)", snap.NodeName, label, value)
		msg := fmt.Sprintf("当前值 %.2f%%，超过告警阈值 %.1f%%", value, threshold)
		s.fireAlertEvent(snap, eventType, "warning", title, msg, now)
		return
	}

	// 回落超过 5% 滞回区间时自动关闭未解决事件
	if value <= math.Max(0, threshold-5) {
		if openEv, err := nodeMonitorRepo.FindOpenEvent(snap.NodeName, eventType); err == nil && openEv.ID != 0 {
			resolvedAt := now
			_ = nodeMonitorRepo.UpdateEvent(openEv.ID, map[string]interface{}{
				"status":      "resolved",
				"resolved_at": &resolvedAt,
			})
		}
	}
}

func (s *NodeMonitorService) fireAlertEvent(snap dto.NodeRealtimeSnapshot, eventType, severity, title, message string, now time.Time) {
	notified, notifyErr := s.notifyChannels(nodealert.Message{
		Title:     title,
		Content:   message,
		Severity:  severity,
		EventType: eventType,
		NodeName:  snap.NodeName,
		NodeAddr:  formatNodeAddr(snap),
		Status:    "firing",
		FiredAt:   now.Format("2006-01-02 15:04:05"),
	})
	ev := &model.NodeAlertEvent{
		NodeID:      snap.NodeID,
		NodeName:    snap.NodeName,
		EventType:   eventType,
		Severity:    severity,
		Title:       title,
		Message:     message,
		Status:      "firing",
		Notified:    notified,
		NotifyError: notifyErr,
		FiredAt:     now,
	}
	_ = nodeMonitorRepo.CreateEvent(ev)
}

func (s *NodeMonitorService) notifyChannels(msg nodealert.Message) (bool, string) {
	channels, err := nodeMonitorRepo.ListEnabledChannels()
	if err != nil || len(channels) == 0 {
		return false, ""
	}
	client := nodealert.NewDefaultHTTPClient(10 * time.Second)
	var errs []string
	sent := 0
	for _, ch := range channels {
		secret, _ := encrypt.StringDecrypt(ch.Secret)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		sendErr := nodealert.Send(ctx, client, nodealert.ChannelConfig{
			Type:     ch.Type,
			Name:     ch.Name,
			Endpoint: ch.Endpoint,
			Secret:   secret,
		}, msg)
		cancel()
		if sendErr != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", ch.Name, sendErr))
		} else {
			sent++
		}
	}
	return sent > 0, strings.Join(errs, "; ")
}

func formatNodeAddr(snap dto.NodeRealtimeSnapshot) string {
	if snap.IsLocal || snap.Port == 0 {
		return "local"
	}
	return fmt.Sprintf("%s:%d", snap.Addr, snap.Port)
}

func (s *NodeMonitorService) pruneIfDue(cfg dto.NodeMonitorConfig, now time.Time) {
	alertStateMu.Lock()
	if !lastPruneAt.IsZero() && now.Sub(lastPruneAt) < time.Hour {
		alertStateMu.Unlock()
		return
	}
	lastPruneAt = now
	alertStateMu.Unlock()

	metricCutoff := now.AddDate(0, 0, -cfg.RetentionDays)
	if _, err := nodeMonitorRepo.PruneMetricsBefore(metricCutoff); err != nil && global.LOG != nil {
		global.LOG.Warnf("[node-monitor] prune metrics failed: %v", err)
	}
	eventCutoff := now.AddDate(0, 0, -30)
	if _, err := nodeMonitorRepo.CleanResolvedEventsBefore(eventCutoff); err != nil && global.LOG != nil {
		global.LOG.Warnf("[node-monitor] prune alert events failed: %v", err)
	}
}

func (s *NodeMonitorService) GetOverview() (*dto.ClusterOverviewRes, error) {
	nodes, err := nodeRepo.GetList(repo.WithNodeFavoriteDesc())
	if err != nil {
		return nil, err
	}
	groupMap := (&NodeService{}).loadGroupMap()
	masterVersion, _ := settingRepo.GetValueByKey("SystemVersion")
	masterVersion = strings.TrimSpace(masterVersion)

	snapshotMu.RLock()
	cachedCopy := make(map[string]dto.NodeRealtimeSnapshot, len(snapshotCache))
	for k, v := range snapshotCache {
		cachedCopy[k] = v
	}
	sampled := lastSampledAt
	snapshotMu.RUnlock()

	// 若尚未有任何采集样本，先同步采集一次避免首次打开大盘全 0
	if len(cachedCopy) == 0 {
		s.collectOnce(s.GetMonitorConfig())
		snapshotMu.RLock()
		for k, v := range snapshotCache {
			cachedCopy[k] = v
		}
		sampled = lastSampledAt
		snapshotMu.RUnlock()
	}

	items := make([]dto.NodeRealtimeSnapshot, 0, len(nodes)+1)
	if localSnap, ok := cachedCopy["local"]; ok {
		items = append(items, localSnap)
	} else {
		items = append(items, dto.NodeRealtimeSnapshot{
			NodeID:      0,
			NodeName:    "local",
			GroupBelong: "Default",
			Addr:        "127.0.0.1",
			IsLocal:     true,
			Status:      "Healthy",
			Version:     masterVersion,
		})
	}
	for _, n := range nodes {
		if snap, ok := cachedCopy[n.Name]; ok {
			items = append(items, snap)
			continue
		}
		groupName := groupMap[n.GroupID]
		if groupName == "" {
			groupName = "Default"
		}
		items = append(items, dto.NodeRealtimeSnapshot{
			NodeID:      n.ID,
			NodeName:    n.Name,
			GroupBelong: groupName,
			Addr:        n.Addr,
			Port:        n.Port,
			Status:      n.Status,
			Message:     n.Message,
			Version:     n.Version,
			Hostname:    n.Hostname,
			OS:          n.OS,
			Arch:        n.Arch,
		})
	}

	res := &dto.ClusterOverviewRes{
		TotalNodes:        len(items),
		VersionConsistent: true,
		MasterVersion:     masterVersion,
		Nodes:             items,
	}
	if !sampled.IsZero() {
		res.LastSampledAt = sampled.Format("2006-01-02 15:04:05")
	}

	var cpuSum float64
	var cpuCount int
	for _, item := range items {
		if item.Status == "Healthy" {
			res.HealthyNodes++
			res.TotalCPUCores += item.CPUTotal
			cpuSum += item.CPUUsedPercent
			cpuCount++
			res.TotalMemoryBytes += item.MemoryTotal
			res.UsedMemoryBytes += item.MemoryUsed
			res.TotalDiskBytes += item.DiskTotal
			res.UsedDiskBytes += item.DiskUsed
		} else {
			res.UnhealthyNodes++
		}
		if masterVersion != "" && item.Version != "" && item.Version != masterVersion {
			res.VersionConsistent = false
		}
	}
	if cpuCount > 0 {
		res.AvgCPUPercent = round2(cpuSum / float64(cpuCount))
	}
	if res.TotalMemoryBytes > 0 {
		res.MemoryUsedPercent = round2(float64(res.UsedMemoryBytes) * 100 / float64(res.TotalMemoryBytes))
	}
	if res.TotalDiskBytes > 0 {
		res.DiskUsedPercent = round2(float64(res.UsedDiskBytes) * 100 / float64(res.TotalDiskBytes))
	}
	res.ActiveAlerts, _ = nodeMonitorRepo.CountActiveEvents()
	return res, nil
}

func (s *NodeMonitorService) GetMetricHistory(req dto.NodeMetricHistoryReq) (*dto.NodeMetricHistoryRes, error) {
	hours := req.Hours
	if hours <= 0 {
		hours = 6
	} else if hours > 168 {
		hours = 168
	}
	nodeName := strings.TrimSpace(req.NodeName)
	if nodeName == "" {
		nodeName = "__cluster__"
	}

	since := time.Now().Add(-time.Duration(hours) * time.Hour)
	rows, err := nodeMonitorRepo.ListMetrics(nodeName, since, 20000)
	if err != nil {
		return nil, err
	}
	points := aggregateMetricHistory(rows, hours)
	return &dto.NodeMetricHistoryRes{
		NodeName: nodeName,
		Hours:    hours,
		Points:   points,
	}, nil
}

func aggregateMetricHistory(rows []model.NodeMetric, hours int) []dto.NodeMetricPoint {
	if len(rows) == 0 {
		return []dto.NodeMetricPoint{}
	}
	bucketSec := int64(60)
	switch {
	case hours <= 1:
		bucketSec = 30
	case hours <= 6:
		bucketSec = 120
	case hours <= 24:
		bucketSec = 600
	default:
		bucketSec = 3600
	}

	type acc struct {
		ts        int64
		count     int
		cpu       float64
		mem       float64
		disk      float64
		load1     float64
		latencyMs int64
	}
	buckets := make(map[int64]*acc)
	for _, r := range rows {
		if r.Status != "Healthy" {
			continue
		}
		bKey := (r.SampledAt.Unix() / bucketSec) * bucketSec
		b, ok := buckets[bKey]
		if !ok {
			b = &acc{ts: bKey}
			buckets[bKey] = b
		}
		b.count++
		b.cpu += r.CPUUsedPercent
		b.mem += r.MemoryUsedPercent
		b.disk += r.DiskUsedPercent
		b.load1 += r.Load1
		b.latencyMs += r.LatencyMs
	}

	keys := make([]int64, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	timeLayout := "15:04"
	if hours > 24 {
		timeLayout = "01-02 15:04"
	}
	points := make([]dto.NodeMetricPoint, 0, len(keys))
	for _, k := range keys {
		b := buckets[k]
		if b.count == 0 {
			continue
		}
		points = append(points, dto.NodeMetricPoint{
			SampledAt:         time.Unix(b.ts, 0).Format(timeLayout),
			CPUUsedPercent:    round2(b.cpu / float64(b.count)),
			MemoryUsedPercent: round2(b.mem / float64(b.count)),
			DiskUsedPercent:   round2(b.disk / float64(b.count)),
			Load1:             round2(b.load1 / float64(b.count)),
			LatencyMs:         b.latencyMs / int64(b.count),
		})
	}
	return points
}

func toAlertChannelInfo(ch model.NodeAlertChannel) dto.NodeAlertChannelInfo {
	return dto.NodeAlertChannelInfo{
		ID:          ch.ID,
		Name:        ch.Name,
		Type:        ch.Type,
		Enabled:     ch.Enabled,
		Endpoint:    ch.Endpoint,
		HasSecret:   strings.TrimSpace(ch.Secret) != "",
		Description: ch.Description,
		CreatedAt:   ch.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *NodeMonitorService) ListAlertChannels() ([]dto.NodeAlertChannelInfo, error) {
	list, err := nodeMonitorRepo.ListChannels()
	if err != nil {
		return nil, err
	}
	res := make([]dto.NodeAlertChannelInfo, 0, len(list))
	for _, ch := range list {
		res = append(res, toAlertChannelInfo(ch))
	}
	return res, nil
}

func (s *NodeMonitorService) CreateAlertChannel(req dto.NodeAlertChannelCreate) (*dto.NodeAlertChannelInfo, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || !nodealert.IsSupportedChannelType(req.Type) {
		return nil, buserr.New("ErrInvalidParams")
	}
	if err := nodealert.ValidateEndpoint(req.Endpoint); err != nil {
		return nil, err
	}
	if existing, _ := nodeMonitorRepo.GetChannelByName(name); existing.ID != 0 {
		return nil, buserr.New("ErrRecordExist")
	}
	encSecret, err := encrypt.StringEncrypt(strings.TrimSpace(req.Secret))
	if err != nil {
		return nil, err
	}
	ch := &model.NodeAlertChannel{
		Name:        name,
		Type:        strings.ToLower(strings.TrimSpace(req.Type)),
		Enabled:     req.Enabled,
		Endpoint:    strings.TrimSpace(req.Endpoint),
		Secret:      encSecret,
		Description: strings.TrimSpace(req.Description),
	}
	if err := nodeMonitorRepo.CreateChannel(ch); err != nil {
		return nil, err
	}
	info := toAlertChannelInfo(*ch)
	return &info, nil
}

func (s *NodeMonitorService) UpdateAlertChannel(req dto.NodeAlertChannelUpdate) error {
	existing, err := nodeMonitorRepo.GetChannelByID(req.ID)
	if err != nil || existing.ID == 0 {
		return buserr.New("ErrRecordNotFound")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || !nodealert.IsSupportedChannelType(req.Type) {
		return buserr.New("ErrInvalidParams")
	}
	if err := nodealert.ValidateEndpoint(req.Endpoint); err != nil {
		return err
	}
	if name != existing.Name {
		if conflict, _ := nodeMonitorRepo.GetChannelByName(name); conflict.ID != 0 && conflict.ID != existing.ID {
			return buserr.New("ErrRecordExist")
		}
	}

	encSecret := existing.Secret
	if req.ClearSecret {
		encSecret = ""
	} else if strings.TrimSpace(req.Secret) != "" {
		encSecret, err = encrypt.StringEncrypt(strings.TrimSpace(req.Secret))
		if err != nil {
			return err
		}
	}

	return nodeMonitorRepo.UpdateChannel(existing.ID, map[string]interface{}{
		"name":        name,
		"type":        strings.ToLower(strings.TrimSpace(req.Type)),
		"enabled":     req.Enabled,
		"endpoint":    strings.TrimSpace(req.Endpoint),
		"secret":      encSecret,
		"description": strings.TrimSpace(req.Description),
	})
}

func (s *NodeMonitorService) DeleteAlertChannels(ids []uint) error {
	return nodeMonitorRepo.DeleteChannels(ids)
}

func (s *NodeMonitorService) TestAlertChannel(req dto.NodeAlertChannelTestReq) error {
	chType := strings.ToLower(strings.TrimSpace(req.Type))
	endpoint := strings.TrimSpace(req.Endpoint)
	secret := strings.TrimSpace(req.Secret)
	name := "test"

	if req.ID > 0 {
		stored, err := nodeMonitorRepo.GetChannelByID(req.ID)
		if err != nil || stored.ID == 0 {
			return buserr.New("ErrRecordNotFound")
		}
		name = stored.Name
		if chType == "" {
			chType = stored.Type
		}
		if endpoint == "" {
			endpoint = stored.Endpoint
		}
		if secret == "" && stored.Secret != "" {
			secret, _ = encrypt.StringDecrypt(stored.Secret)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return nodealert.Send(ctx, nodealert.NewDefaultHTTPClient(10*time.Second), nodealert.ChannelConfig{
		Type:     chType,
		Name:     name,
		Endpoint: endpoint,
		Secret:   secret,
	}, nodealert.Message{
		Title:     "[ZhiOps 告警测试] 集群通知渠道连通性测试",
		Content:   "这是一条来自 ZhiOps 多节点集群告警中心的测试消息，渠道配置正常。",
		Severity:  "info",
		EventType: "test",
		NodeName:  "master",
		Status:    "test",
		FiredAt:   time.Now().Format("2006-01-02 15:04:05"),
	})
}

func (s *NodeMonitorService) SearchAlertEvents(req dto.NodeAlertEventSearch) (int64, []dto.NodeAlertEventInfo, error) {
	total, rows, err := nodeMonitorRepo.PageEvents(req.Page, req.PageSize, strings.TrimSpace(req.NodeName), strings.TrimSpace(req.Status), strings.TrimSpace(req.EventType))
	if err != nil {
		return 0, nil, err
	}
	items := make([]dto.NodeAlertEventInfo, 0, len(rows))
	for _, r := range rows {
		resolvedStr := ""
		if r.ResolvedAt != nil && !r.ResolvedAt.IsZero() {
			resolvedStr = r.ResolvedAt.Format("2006-01-02 15:04:05")
		}
		items = append(items, dto.NodeAlertEventInfo{
			ID:           r.ID,
			NodeID:       r.NodeID,
			NodeName:     r.NodeName,
			EventType:    r.EventType,
			Severity:     r.Severity,
			Title:        r.Title,
			Message:      r.Message,
			Status:       r.Status,
			Notified:     r.Notified,
			NotifyError:  r.NotifyError,
			Acknowledged: r.Acknowledged,
			FiredAt:      r.FiredAt.Format("2006-01-02 15:04:05"),
			ResolvedAt:   resolvedStr,
		})
	}
	return total, items, nil
}

func (s *NodeMonitorService) AckAlertEvents(ids []uint) error {
	return nodeMonitorRepo.AckEvents(ids)
}

func (s *NodeMonitorService) CleanAlertEvents() error {
	return nodeMonitorRepo.CleanAllEvents()
}
