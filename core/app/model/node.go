package model

type Node struct {
	BaseModel
	Name            string `gorm:"uniqueIndex;not null" json:"name"`
	GroupID         uint   `gorm:"index;not null;default:0" json:"groupID"`
	Addr            string `gorm:"not null" json:"addr"`
	Port            uint   `gorm:"not null;default:9999" json:"port"`
	Protocol        string `gorm:"not null;default:'https'" json:"protocol"`
	Token           string `json:"-"`
	TLSVerifyMode   string `gorm:"not null;default:'fingerprint'" json:"tlsVerifyMode"`
	CACert          string `json:"-"`
	ClientCert      string `json:"-"`
	ClientKey       string `json:"-"`
	CertFingerprint string `json:"certFingerprint"`
	Status          string `gorm:"not null;default:'Unknown'" json:"status"`
	Message         string `json:"message"`
	Version         string `json:"version"`
	Hostname        string `json:"hostname"`
	OS              string `json:"os"`
	Arch            string `json:"arch"`
	IsFavorite      bool   `gorm:"not null;default:false" json:"isFavorite"`
	Description     string `json:"description"`
}

func (Node) TableName() string {
	return "nodes"
}
