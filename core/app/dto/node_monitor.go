package dto

type NodeMonitorConfig struct {
	Enabled          bool    `json:"enabled"`
	IntervalSec      int     `json:"intervalSec"`
	RetentionDays    int     `json:"retentionDays"`
	OfflineFailCount int     `json:"offlineFailCount"`
	CPUThreshold     float64 `json:"cpuThreshold"`
	MemoryThreshold  float64 `json:"memoryThreshold"`
	DiskThreshold    float64 `json:"diskThreshold"`
	CooldownMinutes  int     `json:"cooldownMinutes"`
}

type NodeRealtimeSnapshot struct {
	NodeID            uint    `json:"nodeID"`
	NodeName          string  `json:"nodeName"`
	GroupBelong       string  `json:"groupBelong"`
	Addr              string  `json:"addr"`
	Port              uint    `json:"port"`
	IsLocal           bool    `json:"isLocal"`
	Status            string  `json:"status"`
	Message           string  `json:"message"`
	Version           string  `json:"version"`
	Hostname          string  `json:"hostname"`
	OS                string  `json:"os"`
	Arch              string  `json:"arch"`
	LatencyMs         int64   `json:"latencyMs"`
	CPUTotal          int     `json:"cpuTotal"`
	CPUUsedPercent    float64 `json:"cpuUsedPercent"`
	MemoryTotal       uint64  `json:"memoryTotal"`
	MemoryUsed        uint64  `json:"memoryUsed"`
	MemoryUsedPercent float64 `json:"memoryUsedPercent"`
	DiskTotal         uint64  `json:"diskTotal"`
	DiskUsed          uint64  `json:"diskUsed"`
	DiskUsedPercent   float64 `json:"diskUsedPercent"`
	Load1             float64 `json:"load1"`
	Load5             float64 `json:"load5"`
	Load15            float64 `json:"load15"`
	NetBytesSent      uint64  `json:"netBytesSent"`
	NetBytesRecv      uint64  `json:"netBytesRecv"`
	SampledAt         string  `json:"sampledAt"`
}

type ClusterOverviewRes struct {
	TotalNodes        int                    `json:"totalNodes"`
	HealthyNodes      int                    `json:"healthyNodes"`
	UnhealthyNodes    int                    `json:"unhealthyNodes"`
	ActiveAlerts      int64                  `json:"activeAlerts"`
	TotalCPUCores     int                    `json:"totalCPUCores"`
	AvgCPUPercent     float64                `json:"avgCPUPercent"`
	TotalMemoryBytes  uint64                 `json:"totalMemoryBytes"`
	UsedMemoryBytes   uint64                 `json:"usedMemoryBytes"`
	MemoryUsedPercent float64                `json:"memoryUsedPercent"`
	TotalDiskBytes    uint64                 `json:"totalDiskBytes"`
	UsedDiskBytes     uint64                 `json:"usedDiskBytes"`
	DiskUsedPercent   float64                `json:"diskUsedPercent"`
	VersionConsistent bool                   `json:"versionConsistent"`
	MasterVersion     string                 `json:"masterVersion"`
	LastSampledAt     string                 `json:"lastSampledAt"`
	Nodes             []NodeRealtimeSnapshot `json:"nodes"`
}

type NodeMetricHistoryReq struct {
	NodeName string `json:"nodeName"` // "" or "__cluster__" for cluster average
	Hours    int    `json:"hours"`    // 1 | 6 | 24 | 168
}

type NodeMetricPoint struct {
	SampledAt         string  `json:"sampledAt"`
	CPUUsedPercent    float64 `json:"cpuUsedPercent"`
	MemoryUsedPercent float64 `json:"memoryUsedPercent"`
	DiskUsedPercent   float64 `json:"diskUsedPercent"`
	Load1             float64 `json:"load1"`
	LatencyMs         int64   `json:"latencyMs"`
}

type NodeMetricHistoryRes struct {
	NodeName string            `json:"nodeName"`
	Hours    int               `json:"hours"`
	Points   []NodeMetricPoint `json:"points"`
}

type NodeAlertChannelInfo struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Enabled     bool   `json:"enabled"`
	Endpoint    string `json:"endpoint"`
	HasSecret   bool   `json:"hasSecret"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}

type NodeAlertChannelCreate struct {
	Name        string `json:"name" validate:"required,max=64"`
	Type        string `json:"type" validate:"required,oneof=feishu wecom dingtalk webhook"`
	Enabled     bool   `json:"enabled"`
	Endpoint    string `json:"endpoint" validate:"required,max=1024"`
	Secret      string `json:"secret"`
	Description string `json:"description"`
}

type NodeAlertChannelUpdate struct {
	ID          uint   `json:"id" validate:"required"`
	Name        string `json:"name" validate:"required,max=64"`
	Type        string `json:"type" validate:"required,oneof=feishu wecom dingtalk webhook"`
	Enabled     bool   `json:"enabled"`
	Endpoint    string `json:"endpoint" validate:"required,max=1024"`
	Secret      string `json:"secret"`
	ClearSecret bool   `json:"clearSecret"`
	Description string `json:"description"`
}

type NodeAlertChannelTestReq struct {
	ID       uint   `json:"id"`
	Type     string `json:"type"`
	Endpoint string `json:"endpoint"`
	Secret   string `json:"secret"`
}

type NodeAlertEventSearch struct {
	PageInfo
	NodeName  string `json:"nodeName"`
	Status    string `json:"status"`
	EventType string `json:"eventType"`
}

type NodeAlertEventInfo struct {
	ID           uint   `json:"id"`
	NodeID       uint   `json:"nodeID"`
	NodeName     string `json:"nodeName"`
	EventType    string `json:"eventType"`
	Severity     string `json:"severity"`
	Title        string `json:"title"`
	Message      string `json:"message"`
	Status       string `json:"status"`
	Notified     bool   `json:"notified"`
	NotifyError  string `json:"notifyError"`
	Acknowledged bool   `json:"acknowledged"`
	FiredAt      string `json:"firedAt"`
	ResolvedAt   string `json:"resolvedAt"`
}
