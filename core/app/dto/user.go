package dto

import "github.com/qq563778000-lgtm/zhi-ops/core/utils/rbac"

type UserSearchReq struct {
	PageInfo
	Info   string `json:"info"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

type UserInfo struct {
	ID             uint     `json:"id"`
	Username       string   `json:"username"`
	DisplayName    string   `json:"displayName"`
	Email          string   `json:"email"`
	Role           string   `json:"role"`
	Status         string   `json:"status"`
	AllowAllNodes  bool     `json:"allowAllNodes"`
	AllowLocalNode bool     `json:"allowLocalNode"`
	NodeGroupIDs   []uint   `json:"nodeGroupIDs"`
	NodeGroupNames []string `json:"nodeGroupNames"`
	ExtraModules   []string `json:"extraModules"`
	AuthSource     string   `json:"authSource"`
	LastLoginAt    string   `json:"lastLoginAt"`
	Description    string   `json:"description"`
	CreatedAt      string   `json:"createdAt"`
}

type UserCreateReq struct {
	Username       string   `json:"username" validate:"required,min=2,max=64"`
	DisplayName    string   `json:"displayName" validate:"max=64"`
	Email          string   `json:"email" validate:"max=128"`
	Password       string   `json:"password" validate:"required,min=6,max=64"`
	Role           string   `json:"role" validate:"required,oneof=super_admin ops_admin developer auditor"`
	Status         string   `json:"status" validate:"omitempty,oneof=enabled disabled"`
	AllowAllNodes  bool     `json:"allowAllNodes"`
	AllowLocalNode bool     `json:"allowLocalNode"`
	NodeGroupIDs   []uint   `json:"nodeGroupIDs"`
	ExtraModules   []string `json:"extraModules"`
	Description    string   `json:"description"`
}

type UserUpdateReq struct {
	ID             uint     `json:"id" validate:"required"`
	DisplayName    string   `json:"displayName" validate:"max=64"`
	Email          string   `json:"email" validate:"max=128"`
	Role           string   `json:"role" validate:"required,oneof=super_admin ops_admin developer auditor"`
	Status         string   `json:"status" validate:"required,oneof=enabled disabled"`
	AllowAllNodes  bool     `json:"allowAllNodes"`
	AllowLocalNode bool     `json:"allowLocalNode"`
	NodeGroupIDs   []uint   `json:"nodeGroupIDs"`
	ExtraModules   []string `json:"extraModules"`
	Description    string   `json:"description"`
}

type UserResetPasswordReq struct {
	ID       uint   `json:"id" validate:"required"`
	Password string `json:"password" validate:"required,min=6,max=64"`
}

type UserStatusReq struct {
	ID     uint   `json:"id" validate:"required"`
	Status string `json:"status" validate:"required,oneof=enabled disabled"`
}

type UserRolesMetaRes struct {
	Roles   []rbac.RoleMeta     `json:"roles"`
	Modules []rbac.ModuleOption `json:"modules"`
}

type SSOProviderInfo struct {
	Provider        string `json:"provider"`
	DisplayName     string `json:"displayName"`
	Enabled         bool   `json:"enabled"`
	IssuerURL       string `json:"issuerUrl"`
	ClientID        string `json:"clientId"`
	HasClientSecret bool   `json:"hasClientSecret"`
	RedirectURI     string `json:"redirectUri"`
	Scopes          string `json:"scopes"`
	DefaultRole     string `json:"defaultRole"`
	ExtraJSON       string `json:"extraJson"`
}

type SSOProviderSaveReq struct {
	Provider          string `json:"provider" validate:"required,oneof=oidc ldap wecom feishu"`
	DisplayName       string `json:"displayName"`
	Enabled           bool   `json:"enabled"`
	IssuerURL         string `json:"issuerUrl"`
	ClientID          string `json:"clientId"`
	ClientSecret      string `json:"clientSecret"`
	ClearClientSecret bool   `json:"clearClientSecret"`
	RedirectURI       string `json:"redirectUri"`
	Scopes            string `json:"scopes"`
	DefaultRole       string `json:"defaultRole" validate:"omitempty,oneof=super_admin ops_admin developer auditor"`
	ExtraJSON         string `json:"extraJson"`
}
