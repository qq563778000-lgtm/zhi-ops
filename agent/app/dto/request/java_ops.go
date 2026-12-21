package request

import "github.com/qq563778000-lgtm/zhi-ops/agent/app/dto"

type JavaEnvValidateReq struct {
	JdkPath string `json:"jdkPath" validate:"required"`
}

type JavaEnvCreate struct {
	Name        string        `json:"name" validate:"required"`
	JdkPath     string        `json:"jdkPath"`
	ArchivePath string        `json:"archivePath"`
	InstallDir  string        `json:"installDir"`
	Source      string        `json:"source"`
	IsDefault   bool          `json:"isDefault"`
	EnvVars     []Environment `json:"envVars"`
	Remark      string        `json:"remark"`
}

type JavaEnvUpdate struct {
	ID        uint          `json:"id" validate:"required"`
	Name      string        `json:"name" validate:"required"`
	JdkPath   string        `json:"jdkPath" validate:"required"`
	IsDefault bool          `json:"isDefault"`
	EnvVars   []Environment `json:"envVars"`
	Remark    string        `json:"remark"`
}

type JavaEnvInstallReq struct {
	Name         string `json:"name" validate:"required"`
	MajorVersion int    `json:"majorVersion" validate:"required"`
	Vendor       string `json:"vendor"`
	DownloadURL  string `json:"downloadURL"`
	InstallDir   string `json:"installDir"`
	SetDefault   bool   `json:"setDefault"`
	Remark       string `json:"remark"`
	TaskID       string `json:"taskID"`
}

type JavaEnvOperateReq struct {
	ID uint `json:"id" validate:"required"`
}

type JavaEnvScanImportReq struct {
	Items []JavaEnvScanImportItem `json:"items" validate:"required"`
}

type JavaEnvScanImportItem struct {
	Name      string `json:"name" validate:"required"`
	JdkPath   string `json:"jdkPath" validate:"required"`
	IsDefault bool   `json:"isDefault"`
	Remark    string `json:"remark"`
}

type JavaGlobalEnvUpdateReq struct {
	DefaultJdkID uint          `json:"defaultJdkID"`
	JavaHome     string        `json:"javaHome"`
	EnvVars      []Environment `json:"envVars"`
	ApplyProfile bool          `json:"applyProfile"`
}

type JavaAppSearch struct {
	dto.PageInfo
	Name       string `json:"name"`
	DeployMode string `json:"deployMode"`
	Status     string `json:"status"`
}

type JavaAppCreate struct {
	Name           string        `json:"name" validate:"required"`
	DisplayName    string        `json:"displayName"`
	DeployMode     string        `json:"deployMode" validate:"required,oneof=service traditional"`
	AppType        string        `json:"appType" validate:"required,oneof=jar war custom"`
	JdkID          uint          `json:"jdkID"`
	CustomJavaHome string        `json:"customJavaHome"`
	WorkDir        string        `json:"workDir"`
	PackagePath    string        `json:"packagePath"`
	Version        string        `json:"version"`
	CustomCmd      string        `json:"customCmd"`
	Port           int           `json:"port"`
	JvmOpts        string        `json:"jvmOpts"`
	ProgramArgs    string        `json:"programArgs"`
	EnvVars        []Environment `json:"envVars"`
	RunUser        string        `json:"runUser"`
	AutoStart      bool          `json:"autoStart"`
	HealthCheckURL string        `json:"healthCheckURL"`
	LogPath        string        `json:"logPath"`
	ServiceName    string        `json:"serviceName"`
	MaxBackups     int           `json:"maxBackups"`
	StartNow       bool          `json:"startNow"`
	Remark         string        `json:"remark"`
}

type JavaAppUpdate struct {
	ID             uint          `json:"id" validate:"required"`
	DisplayName    string        `json:"displayName"`
	DeployMode     string        `json:"deployMode" validate:"required,oneof=service traditional"`
	AppType        string        `json:"appType" validate:"required,oneof=jar war custom"`
	JdkID          uint          `json:"jdkID"`
	CustomJavaHome string        `json:"customJavaHome"`
	WorkDir        string        `json:"workDir" validate:"required"`
	PackagePath    string        `json:"packagePath"`
	Version        string        `json:"version"`
	CustomCmd      string        `json:"customCmd"`
	Port           int           `json:"port"`
	JvmOpts        string        `json:"jvmOpts"`
	ProgramArgs    string        `json:"programArgs"`
	EnvVars        []Environment `json:"envVars"`
	RunUser        string        `json:"runUser"`
	AutoStart      bool          `json:"autoStart"`
	HealthCheckURL string        `json:"healthCheckURL"`
	LogPath        string        `json:"logPath"`
	ServiceName    string        `json:"serviceName"`
	MaxBackups      int           `json:"maxBackups"`
	PreserveScripts *bool         `json:"preserveScripts"`
	PidFile         string        `json:"pidFile"`
	RestartAfter    bool          `json:"restartAfter"`
	Remark          string        `json:"remark"`
}

type JavaAppAdoptReq struct {
	Name            string        `json:"name" validate:"required"`
	DisplayName     string        `json:"displayName"`
	DeployMode      string        `json:"deployMode" validate:"required,oneof=service traditional"`
	AppType         string        `json:"appType" validate:"required,oneof=jar war custom"`
	JdkID           uint          `json:"jdkID"`
	CustomJavaHome  string        `json:"customJavaHome"`
	WorkDir         string        `json:"workDir" validate:"required"`
	PackagePath     string        `json:"packagePath"`
	Version         string        `json:"version"`
	CustomCmd       string        `json:"customCmd"`
	Port            int           `json:"port"`
	JvmOpts         string        `json:"jvmOpts"`
	ProgramArgs     string        `json:"programArgs"`
	EnvVars         []Environment `json:"envVars"`
	RunUser         string        `json:"runUser"`
	AutoStart       bool          `json:"autoStart"`
	HealthCheckURL  string        `json:"healthCheckURL"`
	LogPath         string        `json:"logPath"`
	ServiceName     string        `json:"serviceName"`
	UnitPath        string        `json:"unitPath"`
	PidFile         string        `json:"pidFile"`
	MaxBackups      int           `json:"maxBackups"`
	PreserveScripts bool          `json:"preserveScripts"`
	Remark          string        `json:"remark"`
}

type JavaAppOperateReq struct {
	ID      uint   `json:"id" validate:"required"`
	Operate string `json:"operate" validate:"required,oneof=start stop restart enable disable"`
}

type JavaAppDeleteReq struct {
	ID         uint `json:"id" validate:"required"`
	RemoveWork bool `json:"removeWork"`
	RemoveUnit bool `json:"removeUnit"`
}

type JavaAppSwitchModeReq struct {
	ID           uint   `json:"id" validate:"required"`
	DeployMode   string `json:"deployMode" validate:"required,oneof=service traditional"`
	RestartAfter bool   `json:"restartAfter"`
}

type JavaAppUpgradeReq struct {
	ID             uint          `json:"id" validate:"required"`
	PackagePath    string        `json:"packagePath"`
	ArtifactURL    string        `json:"artifactURL"`
	AuthHeader     string        `json:"authHeader"`
	ExpectedSHA256 string        `json:"expectedSha256"`
	Version        string        `json:"version"`
	Note           string        `json:"note"`
	JdkID          *uint         `json:"jdkID"`
	CustomJava     *string       `json:"customJavaHome"`
	JvmOpts        *string       `json:"jvmOpts"`
	ProgramArgs    *string       `json:"programArgs"`
	EnvVars        []Environment `json:"envVars"`
	UpdateEnv      bool          `json:"updateEnv"`
	HealthCheck    bool          `json:"healthCheck"`
	WaitSeconds    int           `json:"waitSeconds"`
	AutoRollback   bool          `json:"autoRollback"`
	NginxSitePath  string        `json:"nginxSitePath"`
	NginxBackend   string        `json:"nginxBackend"`
	DrainSeconds   int           `json:"drainSeconds"`
}

type JavaAppPipelineSaveReq struct {
	AppID              uint   `json:"appID" validate:"required"`
	Enabled            bool   `json:"enabled"`
	DefaultArtifactURL string `json:"defaultArtifactURL"`
	AuthHeader         string `json:"authHeader"`
	ClearAuthHeader    bool   `json:"clearAuthHeader"`
	NginxSitePath      string `json:"nginxSitePath"`
	NginxBackend       string `json:"nginxBackend"`
	DrainSeconds       int    `json:"drainSeconds"`
	HealthCheck        bool   `json:"healthCheck"`
	WaitSeconds        int    `json:"waitSeconds"`
	AutoRollback       bool   `json:"autoRollback"`
}

type JavaAppPipelineTriggerReq struct {
	AppID          uint   `json:"appID" validate:"required"`
	ArtifactURL    string `json:"artifactURL"`
	ExpectedSHA256 string `json:"expectedSha256"`
	Version        string `json:"version"`
	Note           string `json:"note"`
}

type JavaAppRollbackReq struct {
	ID            uint   `json:"id" validate:"required"`
	BackupID      string `json:"backupID" validate:"required"`
	RestoreConfig bool   `json:"restoreConfig"`
	RestartAfter  bool   `json:"restartAfter"`
}

type JavaAppDeleteBackupReq struct {
	ID       uint   `json:"id" validate:"required"`
	BackupID string `json:"backupID" validate:"required"`
}

type JavaAppBatchOperateReq struct {
	IDs     []uint `json:"ids" validate:"required,min=1"`
	Operate string `json:"operate" validate:"required,oneof=start stop restart enable disable"`
}

type JavaAppLogReq struct {
	ID     uint   `json:"id" validate:"required"`
	Source string `json:"source"`
	Lines  int    `json:"lines"`
	Filter string `json:"filter"`
}
