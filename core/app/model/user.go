package model

import "time"

type User struct {
	BaseModel
	Username       string     `gorm:"uniqueIndex;not null" json:"username"`
	DisplayName    string     `json:"displayName"`
	Email          string     `json:"email"`
	PasswordHash   string     `gorm:"not null" json:"-"`
	Role           string     `gorm:"index;not null;default:'auditor'" json:"role"` // super_admin | ops_admin | developer | auditor
	Status         string     `gorm:"index;not null;default:'enabled'" json:"status"` // enabled | disabled
	AllowAllNodes  bool       `gorm:"not null;default:false" json:"allowAllNodes"`
	AllowLocalNode bool       `gorm:"not null;default:true" json:"allowLocalNode"`
	NodeGroupIDs   string     `gorm:"type:text;default:'[]'" json:"nodeGroupIDs"` // JSON []uint
	ExtraModules   string     `gorm:"type:text;default:'[]'" json:"extraModules"` // JSON []string
	AuthSource     string     `gorm:"not null;default:'local'" json:"authSource"` // local | oidc | ldap | wecom | feishu
	ExternalSub    string     `gorm:"index" json:"externalSub"`
	LastLoginAt    *time.Time `json:"lastLoginAt"`
	Description    string     `json:"description"`
}

func (User) TableName() string {
	return "users"
}

type SSOProvider struct {
	BaseModel
	Provider     string `gorm:"uniqueIndex;not null" json:"provider"` // oidc | ldap | wecom | feishu
	DisplayName  string `json:"displayName"`
	Enabled      bool   `gorm:"not null;default:false" json:"enabled"`
	IssuerURL    string `json:"issuerUrl"`
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"-"` // encrypted
	RedirectURI  string `json:"redirectUri"`
	Scopes       string `json:"scopes"`
	DefaultRole  string `gorm:"not null;default:'developer'" json:"defaultRole"`
	ExtraJSON    string `gorm:"type:text" json:"extraJson"`
}

func (SSOProvider) TableName() string {
	return "sso_providers"
}
