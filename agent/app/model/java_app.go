package model

type JavaApp struct {
	BaseModel
	Name           string `gorm:"not null;uniqueIndex" json:"name"`
	DisplayName    string `json:"displayName"`
	DeployMode     string `gorm:"not null;default:'service'" json:"deployMode"`
	AppType        string `gorm:"not null;default:'jar'" json:"appType"`
	JdkID          uint   `json:"jdkID"`
	CustomJavaHome string `json:"customJavaHome"`
	WorkDir        string `gorm:"not null" json:"workDir"`
	PackagePath    string `json:"packagePath"`
	CurrentRelease string `json:"currentRelease"`
	Version        string `json:"version"`
	CustomCmd      string `gorm:"type:text" json:"customCmd"`
	Port           int    `json:"port"`
	JvmOpts        string `gorm:"type:text" json:"jvmOpts"`
	ProgramArgs    string `gorm:"type:text" json:"programArgs"`
	EnvVars        string `gorm:"type:text" json:"envVars"`
	RunUser        string `gorm:"default:'root'" json:"runUser"`
	AutoStart      bool   `gorm:"default:true" json:"autoStart"`
	HealthCheckURL string `json:"healthCheckURL"`
	LogPath        string `json:"logPath"`
	ServiceName    string `json:"serviceName"`
	MaxBackups      int    `gorm:"default:5" json:"maxBackups"`
	Adopted         bool   `gorm:"default:false" json:"adopted"`
	PreserveScripts bool   `gorm:"default:false" json:"preserveScripts"`
	PidFile         string `json:"pidFile"`
	UnitPath        string `json:"unitPath"`
	Status          string `gorm:"not null;default:'Stopped'" json:"status"`
	Message         string `gorm:"type:text" json:"message"`
	Remark          string `json:"remark"`
}

func (JavaApp) TableName() string {
	return "java_apps"
}
