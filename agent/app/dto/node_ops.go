package dto

import "github.com/qq563778000-lgtm/zhi-ops/agent/utils/agentupgrade"

type AgentUpgradeStatusResp struct {
	DeployMode    string                    `json:"deployMode"`
	Arch          string                    `json:"arch"`
	Version       string                    `json:"version"`
	Sha256        string                    `json:"sha256"`
	State         string                    `json:"state"`
	Step          string                    `json:"step"`
	Message       string                    `json:"message"`
	Error         string                    `json:"error,omitempty"`
	OldVersion    string                    `json:"oldVersion,omitempty"`
	TargetVersion string                    `json:"targetVersion,omitempty"`
	TargetSha256  string                    `json:"targetSha256,omitempty"`
	BackupDir     string                    `json:"backupDir,omitempty"`
	StartedAt     string                    `json:"startedAt,omitempty"`
	UpdatedAt     string                    `json:"updatedAt,omitempty"`
	FinishedAt    string                    `json:"finishedAt,omitempty"`
	Backups       []agentupgrade.BackupItem `json:"backups"`
}

type AgentDirectUpgradeReq struct {
	Channel string `json:"channel"`
	Version string `json:"version"`
	Sha256  string `json:"sha256"`
	RepoURL string `json:"repoUrl"`
	APIURL  string `json:"apiUrl"`
}

type AgentRollbackReq struct {
	BackupDir string `json:"backupDir"`
}

type AgentNodeExecReq struct {
	Command    string `json:"command" validate:"required"`
	TimeoutSec int    `json:"timeoutSec"`
	WorkDir    string `json:"workDir"`
}

type AgentNodeExecRes struct {
	ExitCode   int    `json:"exitCode"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	DurationMs int64  `json:"durationMs"`
	TimedOut   bool   `json:"timedOut"`
	Truncated  bool   `json:"truncated"`
}
