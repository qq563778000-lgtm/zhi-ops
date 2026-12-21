package response

import (
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/request"
)

type JavaEnvInfo struct {
	ID           uint                  `json:"id"`
	CreatedAt    time.Time             `json:"createdAt"`
	UpdatedAt    time.Time             `json:"updatedAt"`
	Name         string                `json:"name"`
	JdkPath      string                `json:"jdkPath"`
	JavaBin      string                `json:"javaBin"`
	Version      string                `json:"version"`
	MajorVersion int                   `json:"majorVersion"`
	Vendor       string                `json:"vendor"`
	Arch         string                `json:"arch"`
	Source       string                `json:"source"`
	IsDefault    bool                  `json:"isDefault"`
	EnvVars      []request.Environment `json:"envVars"`
	HasJar       bool                  `json:"hasJar"`
	HasJavac     bool                  `json:"hasJavac"`
	Status       string                `json:"status"`
	Remark       string                `json:"remark"`
}

type JavaEnvValidation struct {
	Valid        bool   `json:"valid"`
	JdkPath      string `json:"jdkPath"`
	JavaBin      string `json:"javaBin"`
	Version      string `json:"version"`
	MajorVersion int    `json:"majorVersion"`
	Vendor       string `json:"vendor"`
	Arch         string `json:"arch"`
	HasJar       bool   `json:"hasJar"`
	HasJavac     bool   `json:"hasJavac"`
	RawOutput    string `json:"rawOutput"`
	Error        string `json:"error,omitempty"`
}

type JavaEnvScanItem struct {
	Name         string `json:"name"`
	JdkPath      string `json:"jdkPath"`
	JavaBin      string `json:"javaBin"`
	Version      string `json:"version"`
	MajorVersion int    `json:"majorVersion"`
	Vendor       string `json:"vendor"`
	Arch         string `json:"arch"`
	Registered   bool   `json:"registered"`
}

type JavaGlobalEnvInfo struct {
	DefaultJdkID   uint                  `json:"defaultJdkID"`
	JavaHome       string                `json:"javaHome"`
	ActiveJavaBin  string                `json:"activeJavaBin"`
	ActiveVersion  string                `json:"activeVersion"`
	ProfilePath    string                `json:"profilePath"`
	ProfileContent string                `json:"profileContent"`
	EnvVars        []request.Environment `json:"envVars"`
	PathWarning    string                `json:"pathWarning"`
}

type JavaAppInfo struct {
	ID             uint                  `json:"id"`
	CreatedAt      time.Time             `json:"createdAt"`
	UpdatedAt      time.Time             `json:"updatedAt"`
	Name           string                `json:"name"`
	DisplayName    string                `json:"displayName"`
	DeployMode     string                `json:"deployMode"`
	AppType        string                `json:"appType"`
	JdkID          uint                  `json:"jdkID"`
	JdkName        string                `json:"jdkName"`
	JdkVersion     string                `json:"jdkVersion"`
	ResolvedJava   string                `json:"resolvedJava"`
	CustomJavaHome string                `json:"customJavaHome"`
	WorkDir        string                `json:"workDir"`
	PackagePath    string                `json:"packagePath"`
	CurrentRelease string                `json:"currentRelease"`
	Version        string                `json:"version"`
	CustomCmd      string                `json:"customCmd"`
	Port           int                   `json:"port"`
	PortListening  bool                  `json:"portListening"`
	HealthOK       *bool                 `json:"healthOK,omitempty"`
	JvmOpts        string                `json:"jvmOpts"`
	ProgramArgs    string                `json:"programArgs"`
	EnvVars        []request.Environment `json:"envVars"`
	RunUser        string                `json:"runUser"`
	AutoStart      bool                  `json:"autoStart"`
	HealthCheckURL string                `json:"healthCheckURL"`
	LogPath        string                `json:"logPath"`
	ServiceName    string                `json:"serviceName"`
	MaxBackups      int                   `json:"maxBackups"`
	Adopted         bool                  `json:"adopted"`
	PreserveScripts bool                  `json:"preserveScripts"`
	PidFile         string                `json:"pidFile"`
	UnitPath        string                `json:"unitPath"`
	Status          string                `json:"status"`
	PID             int                   `json:"pid"`
	MemoryMB        float64               `json:"memoryMB"`
	Message         string                `json:"message"`
	Remark          string                `json:"remark"`
}

type JavaAppScanItem struct {
	Key            string  `json:"key"`
	SourceType     string  `json:"sourceType"`
	Name           string  `json:"name"`
	DisplayName    string  `json:"displayName"`
	DeployMode     string  `json:"deployMode"`
	AppType        string  `json:"appType"`
	ServiceName    string  `json:"serviceName"`
	UnitPath       string  `json:"unitPath"`
	PID            int     `json:"pid"`
	Port           int     `json:"port"`
	Ports          []int   `json:"ports"`
	MemoryMB       float64 `json:"memoryMB"`
	WorkDir        string  `json:"workDir"`
	PackagePath    string  `json:"packagePath"`
	CustomJavaHome string  `json:"customJavaHome"`
	JavaBin        string  `json:"javaBin"`
	JvmOpts        string  `json:"jvmOpts"`
	ProgramArgs    string  `json:"programArgs"`
	CustomCmd      string  `json:"customCmd"`
	RunUser        string  `json:"runUser"`
	LogPath        string  `json:"logPath"`
	PidFile        string  `json:"pidFile"`
	CommandLine    string  `json:"commandLine"`
	Running        bool    `json:"running"`
	AutoStart      bool    `json:"autoStart"`
	AlreadyManaged bool    `json:"alreadyManaged"`
	ManagedAppID   uint    `json:"managedAppID,omitempty"`
	ManagedAppName string  `json:"managedAppName,omitempty"`
}

type JavaAppBackupInfo struct {
	BackupID       string                `json:"backupID"`
	Version        string                `json:"version"`
	PackageName    string                `json:"packageName"`
	Size           int64                 `json:"size"`
	SHA256         string                `json:"sha256"`
	Note           string                `json:"note"`
	CreatedAt      string                `json:"createdAt"`
	JdkID          uint                  `json:"jdkID"`
	CustomJavaHome string                `json:"customJavaHome"`
	JvmOpts        string                `json:"jvmOpts"`
	ProgramArgs    string                `json:"programArgs"`
	EnvVars        []request.Environment `json:"envVars"`
}

type JavaAppScriptPreview struct {
	DeployMode  string `json:"deployMode"`
	ServiceName string `json:"serviceName"`
	ServicePath string `json:"servicePath"`
	ServiceUnit string `json:"serviceUnit"`
	EnvScript   string `json:"envScript"`
	RunScript   string `json:"runScript"`
	StartScript string `json:"startScript"`
	StopScript  string `json:"stopScript"`
	StatusInfo  string `json:"statusInfo"`
}

type JavaAppHealthCheckRes struct {
	Healthy        bool   `json:"healthy"`
	ProcessRunning bool   `json:"processRunning"`
	PortListening  bool   `json:"portListening"`
	Target         string `json:"target"`
	StatusCode     int    `json:"statusCode"`
	LatencyMs      int64  `json:"latencyMs"`
	Message        string `json:"message"`
}

type JavaAppLogRes struct {
	Source  string `json:"source"`
	Path    string `json:"path"`
	Content string `json:"content"`
}

type JavaAppPipelineInfo struct {
	AppID              uint   `json:"appID"`
	AppName            string `json:"appName"`
	Enabled            bool   `json:"enabled"`
	WebhookToken       string `json:"webhookToken"`
	DefaultArtifactURL string `json:"defaultArtifactURL"`
	HasAuthHeader      bool   `json:"hasAuthHeader"`
	NginxSitePath      string `json:"nginxSitePath"`
	NginxBackend       string `json:"nginxBackend"`
	DrainSeconds       int    `json:"drainSeconds"`
	HealthCheck        bool   `json:"healthCheck"`
	WaitSeconds        int    `json:"waitSeconds"`
	AutoRollback       bool   `json:"autoRollback"`
	LastTriggeredAt    string `json:"lastTriggeredAt"`
	LastStatus         string `json:"lastStatus"`
	LastMessage        string `json:"lastMessage"`
}
