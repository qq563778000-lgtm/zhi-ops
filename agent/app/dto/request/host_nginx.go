package request

type HostNginxProfileReq struct {
	BinaryPath  string `json:"binaryPath"`
	ConfPath    string `json:"confPath"`
	ConfDDir    string `json:"confDDir"`
	LogDir      string `json:"logDir"`
	ServiceName string `json:"serviceName"`
	PidPath     string `json:"pidPath"`
	StatusURL   string `json:"statusURL"`
}

type HostNginxInstallReq struct {
	Method      string `json:"method" validate:"required,oneof=pkg adopt"`
	BinaryPath  string `json:"binaryPath"`
	ConfPath    string `json:"confPath"`
	ConfDDir    string `json:"confDDir"`
	LogDir      string `json:"logDir"`
	ServiceName string `json:"serviceName"`
	CreateUnit  bool   `json:"createUnit"`
	AutoStart   bool   `json:"autoStart"`
	TaskID      string `json:"taskID"`
}

type HostNginxOperateReq struct {
	Operate string `json:"operate" validate:"required,oneof=start stop restart reload test enable disable"`
}

type HostNginxConfUpdateReq struct {
	Content string `json:"content" validate:"required"`
	Backup  bool   `json:"backup"`
	Reload  bool   `json:"reload"`
}

type HostNginxPerfUpdateReq struct {
	WorkerProcesses     string `json:"workerProcesses"`
	WorkerConnections   int    `json:"workerConnections"`
	KeepaliveTimeout    string `json:"keepaliveTimeout"`
	ClientMaxBodySize   string `json:"clientMaxBodySize"`
	ServerTokens        string `json:"serverTokens"`
	Gzip                string `json:"gzip"`
	GzipCompLevel       int    `json:"gzipCompLevel"`
	GzipMinLength       string `json:"gzipMinLength"`
	ProxyConnectTimeout string `json:"proxyConnectTimeout"`
	ProxySendTimeout    string `json:"proxySendTimeout"`
	ProxyReadTimeout    string `json:"proxyReadTimeout"`
}

type HostNginxUpstreamServer struct {
	Address string `json:"address" validate:"required"`
	Weight  int    `json:"weight"`
	Backup  bool   `json:"backup"`
}

type HostNginxSiteSaveReq struct {
	FileName          string                    `json:"fileName"`
	FilePath          string                    `json:"filePath"`
	Mode              string                    `json:"mode"` // "proxy" | "static" | "raw"
	ServerName        string                    `json:"serverName"`
	ListenPort        int                       `json:"listenPort"`
	EnableSSL         bool                      `json:"enableSSL"`
	SSLPort           int                       `json:"sslPort"`
	SSLCertPath       string                    `json:"sslCertPath"`
	SSLKeyPath        string                    `json:"sslKeyPath"`
	WebsiteSSLID      uint                      `json:"websiteSSLID"`
	ForceHTTPS        bool                      `json:"forceHTTPS"`
	ProxyTarget       string                    `json:"proxyTarget"`
	JavaAppID         uint                      `json:"javaAppID"`
	UpstreamName      string                    `json:"upstreamName"`
	LoadBalance       string                    `json:"loadBalance"` // "" | "least_conn" | "ip_hash"
	UpstreamServers   []HostNginxUpstreamServer `json:"upstreamServers"`
	RootDir           string                    `json:"rootDir"`
	IndexFiles        string                    `json:"indexFiles"`
	TryFilesSPA       bool                      `json:"tryFilesSPA"`
	EnableWebSocket   bool                      `json:"enableWebSocket"`
	ClientMaxBodySize string                    `json:"clientMaxBodySize"`
	Gzip              bool                      `json:"gzip"`
	AccessLog         string                    `json:"accessLog"`
	ErrorLog          string                    `json:"errorLog"`
	CustomDirectives  string                    `json:"customDirectives"`
	RawContent        string                    `json:"rawContent"`
	Enable            bool                      `json:"enable"`
	Reload            bool                      `json:"reload"`
}

type HostNginxSiteToggleReq struct {
	FileName string `json:"fileName" validate:"required"`
	FilePath string `json:"filePath"`
	Enable   bool   `json:"enable"`
}

type HostNginxSiteDeleteReq struct {
	FileName string `json:"fileName" validate:"required"`
	FilePath string `json:"filePath"`
}

type HostNginxSnapshotCreateReq struct {
	Note string `json:"note"`
}

type HostNginxSnapshotReq struct {
	SnapshotID string `json:"snapshotID" validate:"required"`
}

type HostNginxLogReq struct {
	Type   string `json:"type"` // "access" | "error" | "custom"
	Path   string `json:"path"`
	Lines  int    `json:"lines"`
	Filter string `json:"filter"`
}
