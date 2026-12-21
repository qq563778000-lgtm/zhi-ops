package dto

type NodeSearch struct {
	PageInfo
	Info    string `json:"info"`
	GroupID uint   `json:"groupID"`
	Status  string `json:"status"`
}

type NodeCreate struct {
	Name            string `json:"name" validate:"required,max=64"`
	GroupID         uint   `json:"groupID"`
	Addr            string `json:"addr" validate:"required,max=255"`
	Port            uint   `json:"port" validate:"required,min=1,max=65535"`
	Token           string `json:"token" validate:"required"`
	TLSVerifyMode   string `json:"tlsVerifyMode" validate:"omitempty,oneof=fingerprint ca skip"`
	CertFingerprint string `json:"certFingerprint"`
	CACert          string `json:"caCert"`
	ClientCert      string `json:"clientCert"`
	ClientKey       string `json:"clientKey"`
	Description     string `json:"description"`
	SkipCheck       bool   `json:"skipCheck"`
}

type NodeUpdate struct {
	ID              uint   `json:"id" validate:"required"`
	Name            string `json:"name" validate:"required,max=64"`
	GroupID         uint   `json:"groupID"`
	Addr            string `json:"addr" validate:"required,max=255"`
	Port            uint   `json:"port" validate:"required,min=1,max=65535"`
	Token           string `json:"token"`
	TLSVerifyMode   string `json:"tlsVerifyMode" validate:"omitempty,oneof=fingerprint ca skip"`
	CertFingerprint string `json:"certFingerprint"`
	CACert          string `json:"caCert"`
	ClientCert      string `json:"clientCert"`
	ClientKey       string `json:"clientKey"`
	ClearMTLS       bool   `json:"clearMTLS"`
	Description     string `json:"description"`
	SkipCheck       bool   `json:"skipCheck"`
}

type NodeTestReq struct {
	ID              uint   `json:"id"`
	Addr            string `json:"addr"`
	Port            uint   `json:"port"`
	Token           string `json:"token"`
	TLSVerifyMode   string `json:"tlsVerifyMode"`
	CertFingerprint string `json:"certFingerprint"`
	CACert          string `json:"caCert"`
	ClientCert      string `json:"clientCert"`
	ClientKey       string `json:"clientKey"`
}

type NodeTestRes struct {
	Reachable       bool   `json:"reachable"`
	Status          string `json:"status"`
	Version         string `json:"version"`
	Hostname        string `json:"hostname"`
	OS              string `json:"os"`
	Arch            string `json:"arch"`
	CertFingerprint string `json:"certFingerprint"`
	LatencyMs       int64  `json:"latencyMs"`
	Message         string `json:"message"`
}

type NodeInfo struct {
	ID              uint   `json:"id"`
	Name            string `json:"name"`
	GroupID         uint   `json:"groupID"`
	GroupBelong     string `json:"groupBelong"`
	Addr            string `json:"addr"`
	Port            uint   `json:"port"`
	Protocol        string `json:"protocol"`
	TLSVerifyMode   string `json:"tlsVerifyMode"`
	CertFingerprint string `json:"certFingerprint"`
	HasCACert       bool   `json:"hasCACert"`
	HasClientCert   bool   `json:"hasClientCert"`
	HasToken        bool   `json:"hasToken"`
	Status          string `json:"status"`
	Message         string `json:"message"`
	Version         string `json:"version"`
	Hostname        string `json:"hostname"`
	OS              string `json:"os"`
	Arch            string `json:"arch"`
	IsFavorite        bool    `json:"isFavorite"`
	IsLocal           bool    `json:"isLocal"`
	Description       string  `json:"description"`
	CreatedAt         string  `json:"createdAt"`
	LatencyMs         int64   `json:"latencyMs"`
	CPUTotal          int     `json:"cpuTotal"`
	CPUUsedPercent    float64 `json:"cpuUsedPercent"`
	MemoryTotal       uint64  `json:"memoryTotal"`
	MemoryUsedPercent float64 `json:"memoryUsedPercent"`
	DiskUsedPercent   float64 `json:"diskUsedPercent"`
}

type NodeOptionItem struct {
	ID          uint   `json:"id"`
	GroupID     uint   `json:"groupID"`
	GroupBelong string `json:"groupBelong"`
	Addr        string `json:"addr"`
	Port        uint   `json:"port"`
	Status      string `json:"status"`
	Version     string `json:"version"`
	IsXpack     bool   `json:"isXpack"`
	IsBound     bool   `json:"isBound"`
	IsFavorite  bool   `json:"isFavorite"`
	Name        string `json:"name"`
}

type SimpleNodeItem struct {
	ID            uint    `json:"id"`
	Name          string  `json:"name"`
	Addr          string  `json:"addr"`
	Description   string  `json:"description"`
	SystemVersion string  `json:"systemVersion"`
	CpuUsedPercent float64 `json:"cpuUsedPercent"`
	CpuTotal      int     `json:"cpuTotal"`
	MemoryTotal   uint64  `json:"memoryTotal"`
	MemoryUsedPercent float64 `json:"memoryUsedPercent"`
}

type NodeListReq struct {
	Type string `json:"type"`
}

type NodeFavoriteReq struct {
	ID         uint `json:"id" validate:"required"`
	IsFavorite bool `json:"isFavorite"`
}

type NodeIDsReq struct {
	IDs []uint `json:"ids" validate:"required"`
}

type NodeInstallScriptReq struct {
	Port  uint   `json:"port"`
	Token string `json:"token"`
}

type NodeInstallScriptRes struct {
	Port          uint   `json:"port"`
	Token         string `json:"token"`
	InstallCmd    string `json:"installCmd"`
	EnableCmd     string `json:"enableCmd"`
	FirewallCmd   string `json:"firewallCmd"`
	CheckStatusCmd string `json:"checkStatusCmd"`
}
