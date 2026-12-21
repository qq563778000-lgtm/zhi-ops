package dto

type RemoteBackupItem struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	CreatedAt string `json:"createdAt"`
}

type RemoteNodeUpgradeStatus struct {
	NodeID        uint               `json:"nodeID"`
	NodeName      string             `json:"nodeName"`
	Addr          string             `json:"addr"`
	Port          uint               `json:"port"`
	Arch          string             `json:"arch"`
	DeployMode    string             `json:"deployMode"`
	Version       string             `json:"version"`
	Sha256        string             `json:"sha256"`
	State         string             `json:"state"`
	Step          string             `json:"step"`
	Message       string             `json:"message"`
	Error         string             `json:"error,omitempty"`
	TargetVersion string             `json:"targetVersion,omitempty"`
	TargetSha256  string             `json:"targetSha256,omitempty"`
	UpdatedAt     string             `json:"updatedAt,omitempty"`
	Reachable     bool               `json:"reachable"`
	Backups       []RemoteBackupItem `json:"backups"`
}

type BatchUpgradeNodesReq struct {
	IDs         []uint `json:"ids" validate:"required,min=1"`
	Mode        string `json:"mode" validate:"omitempty,oneof=relay direct"`
	Channel     string `json:"channel" validate:"omitempty,oneof=stable edge"`
	Version     string `json:"version"`
	Concurrency int    `json:"concurrency"`
}

type BatchUpgradeNodesRes struct {
	Mode          string                    `json:"mode"`
	Channel       string                    `json:"channel"`
	TargetVersion string                    `json:"targetVersion"`
	Nodes         []RemoteNodeUpgradeStatus `json:"nodes"`
}

type RemoteRollbackNodeReq struct {
	NodeID    uint   `json:"nodeID" validate:"required"`
	BackupDir string `json:"backupDir"`
}

type BatchExecNodesReq struct {
	NodeNames   []string `json:"nodeNames" validate:"required,min=1"`
	Command     string   `json:"command" validate:"required"`
	TimeoutSec  int      `json:"timeoutSec"`
	WorkDir     string   `json:"workDir"`
	Concurrency int      `json:"concurrency"`
}

type BatchExecNodeResult struct {
	NodeName   string `json:"nodeName"`
	Success    bool   `json:"success"`
	ExitCode   int    `json:"exitCode"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	DurationMs int64  `json:"durationMs"`
	TimedOut   bool   `json:"timedOut"`
	Truncated  bool   `json:"truncated"`
	Error      string `json:"error,omitempty"`
}

type BatchExecNodesRes struct {
	Total     int                   `json:"total"`
	Succeeded int                   `json:"succeeded"`
	Failed    int                   `json:"failed"`
	Results   []BatchExecNodeResult `json:"results"`
}
