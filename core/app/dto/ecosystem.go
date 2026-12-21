package dto

type EcosystemSuiteDTO struct {
	Key          string   `json:"key" validate:"required,max=64"`
	Name         string   `json:"name" validate:"required,max=64"`
	Category     string   `json:"category" validate:"required,oneof=media storage dev ops home ai security"`
	IconKey      string   `json:"iconKey"`
	DefaultPort  int      `json:"defaultPort" validate:"required,min=1,max=65535"`
	OpenInNewTab bool     `json:"openInNewTab"`
	Tags         []string `json:"tags"`
	Summary      string   `json:"summary"`
	RepoURL      string   `json:"repoUrl"`
	ComposeYAML  string   `json:"composeYaml" validate:"required"`
	EnvTemplate  string   `json:"envTemplate"`
	Origin       string   `json:"origin,omitempty"` // custom | remote
	SourceName   string   `json:"sourceName,omitempty"`
}

type EcosystemSourceDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name" validate:"required,max=64"`
	URL         string `json:"url" validate:"required,max=1024"`
	Enabled     bool   `json:"enabled"`
	LastSyncAt  string `json:"lastSyncAt,omitempty"`
	LastError   string `json:"lastError,omitempty"`
	SuiteCount  int    `json:"suiteCount"`
}

type EcosystemCatalogRes struct {
	CustomSuites []EcosystemSuiteDTO  `json:"customSuites"`
	RemoteSuites []EcosystemSuiteDTO  `json:"remoteSuites"`
	Sources      []EcosystemSourceDTO `json:"sources"`
}

type EcosystemDeleteKeyReq struct {
	Key string `json:"key" validate:"required"`
}
