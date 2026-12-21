package sso

import (
	"context"
	"errors"
	"strings"
)

const (
	ProviderOIDC   = "oidc"
	ProviderLDAP   = "ldap"
	ProviderWeCom  = "wecom"
	ProviderFeiShu = "feishu"
)

// Identity represents a normalized external user returned by an SSO provider.
type Identity struct {
	Provider    string
	Subject     string
	Username    string
	DisplayName string
	Email       string
}

// ProviderConfig holds persisted SSO integration metadata for future OIDC/LDAP/WeCom/FeiShu login flows.
type ProviderConfig struct {
	Provider    string
	DisplayName string
	Enabled     bool
	IssuerURL   string
	ClientID    string
	ClientSecret string
	RedirectURI string
	Scopes      string
	DefaultRole string
	ExtraJSON   string
}

// Authenticator defines the pluggable contract for enterprise SSO providers.
type Authenticator interface {
	Type() string
	ValidateConfig(cfg ProviderConfig) error
	BuildAuthorizeURL(ctx context.Context, cfg ProviderConfig, state string) (string, error)
	ExchangeCode(ctx context.Context, cfg ProviderConfig, code string) (*Identity, error)
}

func IsSupportedProvider(provider string) bool {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case ProviderOIDC, ProviderLDAP, ProviderWeCom, ProviderFeiShu:
		return true
	default:
		return false
	}
}

func ValidateProviderConfig(cfg ProviderConfig) error {
	p := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if !IsSupportedProvider(p) {
		return errors.New("unsupported SSO provider type")
	}
	if !cfg.Enabled {
		return nil
	}
	switch p {
	case ProviderOIDC:
		if strings.TrimSpace(cfg.IssuerURL) == "" || strings.TrimSpace(cfg.ClientID) == "" {
			return errors.New("OIDC requires issuerURL and clientID when enabled")
		}
	case ProviderLDAP:
		if strings.TrimSpace(cfg.IssuerURL) == "" {
			return errors.New("LDAP requires server endpoint (issuerURL) when enabled")
		}
	case ProviderWeCom, ProviderFeiShu:
		if strings.TrimSpace(cfg.ClientID) == "" {
			return errors.New("WeCom/FeiShu requires appID/corpID (clientID) when enabled")
		}
	}
	return nil
}
