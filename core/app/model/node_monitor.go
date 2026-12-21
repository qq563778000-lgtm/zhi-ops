package model

import "time"

type NodeMetric struct {
	ID                uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	NodeID            uint      `gorm:"index;not null;default:0" json:"nodeID"`
	NodeName          string    `gorm:"index:idx_node_metric_name_time,priority:1;not null" json:"nodeName"`
	Status            string    `gorm:"not null;default:'Unknown'" json:"status"`
	LatencyMs         int64     `gorm:"not null;default:0" json:"latencyMs"`
	CPUTotal          int       `gorm:"not null;default:0" json:"cpuTotal"`
	CPUUsedPercent    float64   `gorm:"not null;default:0" json:"cpuUsedPercent"`
	MemoryTotal       uint64    `gorm:"not null;default:0" json:"memoryTotal"`
	MemoryUsed        uint64    `gorm:"not null;default:0" json:"memoryUsed"`
	MemoryUsedPercent float64   `gorm:"not null;default:0" json:"memoryUsedPercent"`
	DiskTotal         uint64    `gorm:"not null;default:0" json:"diskTotal"`
	DiskUsed          uint64    `gorm:"not null;default:0" json:"diskUsed"`
	DiskUsedPercent   float64   `gorm:"not null;default:0" json:"diskUsedPercent"`
	Load1             float64   `gorm:"not null;default:0" json:"load1"`
	Load5             float64   `gorm:"not null;default:0" json:"load5"`
	Load15            float64   `gorm:"not null;default:0" json:"load15"`
	NetBytesSent      uint64    `gorm:"not null;default:0" json:"netBytesSent"`
	NetBytesRecv      uint64    `gorm:"not null;default:0" json:"netBytesRecv"`
	SampledAt         time.Time `gorm:"index:idx_node_metric_name_time,priority:2;index:idx_node_metric_sampled_at;not null" json:"sampledAt"`
}

func (NodeMetric) TableName() string {
	return "node_metrics"
}

type NodeAlertChannel struct {
	BaseModel
	Name        string `gorm:"uniqueIndex;not null" json:"name"`
	Type        string `gorm:"not null" json:"type"` // feishu | wecom | dingtalk | webhook
	Enabled     bool   `gorm:"not null;default:true" json:"enabled"`
	Endpoint    string `gorm:"not null" json:"endpoint"`
	Secret      string `json:"-"` // encrypted
	Description string `json:"description"`
}

func (NodeAlertChannel) TableName() string {
	return "node_alert_channels"
}

type NodeAlertEvent struct {
	BaseModel
	NodeID       uint       `gorm:"index;not null;default:0" json:"nodeID"`
	NodeName     string     `gorm:"index;not null" json:"nodeName"`
	EventType    string     `gorm:"index;not null" json:"eventType"` // offline | recovered | cpu_high | memory_high | disk_high
	Severity     string     `gorm:"not null;default:'warning'" json:"severity"`
	Title        string     `gorm:"not null" json:"title"`
	Message      string     `json:"message"`
	Status       string     `gorm:"index;not null;default:'firing'" json:"status"` // firing | resolved
	Notified     bool       `gorm:"not null;default:false" json:"notified"`
	NotifyError  string     `json:"notifyError"`
	Acknowledged bool       `gorm:"not null;default:false" json:"acknowledged"`
	FiredAt      time.Time  `gorm:"index;not null" json:"firedAt"`
	ResolvedAt   *time.Time `json:"resolvedAt"`
}

func (NodeAlertEvent) TableName() string {
	return "node_alert_events"
}
