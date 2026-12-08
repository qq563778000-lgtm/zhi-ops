package model

type JavaEnv struct {
	BaseModel
	Name         string `gorm:"not null;uniqueIndex" json:"name"`
	JdkPath      string `gorm:"not null" json:"jdkPath"`
	JavaBin      string `gorm:"not null" json:"javaBin"`
	Version      string `json:"version"`
	MajorVersion int    `json:"majorVersion"`
	Vendor       string `json:"vendor"`
	Arch         string `json:"arch"`
	Source       string `gorm:"not null;default:'custom'" json:"source"`
	IsDefault    bool   `gorm:"default:false" json:"isDefault"`
	EnvVars      string `gorm:"type:text" json:"envVars"`
	Status       string `gorm:"not null;default:'Normal'" json:"status"`
	Remark       string `json:"remark"`
}

func (JavaEnv) TableName() string {
	return "java_envs"
}
