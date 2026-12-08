package response

type HostNginxOverview struct {
	Installed          bool     `json:"installed"`
	Running            bool     `json:"running"`
	AutoStart          bool     `json:"autoStart"`
	ServiceExist       bool     `json:"serviceExist"`
	ServiceName        string   `json:"serviceName"`
	Version            string   `json:"version"`
	BinaryPath         string   `json:"binaryPath"`
	ConfPath           string   `json:"confPath"`
	ConfDDir           string   `json:"confDDir"`
	LogDir             string   `json:"logDir"`
	PidPath            string   `json:"pidPath"`
	StatusURL          string   `json:"statusURL"`
	MasterPID          int      `json:"masterPID"`
	ListenPorts        []string `json:"listenPorts"`
	CompiledArgs       string   `json:"compiledArgs"`
	OpenRestyDetected  bool     `json:"openRestyDetected"`
	OpenRestyStatus    string   `json:"openRestyStatus"`
	ConfigTestOK       bool     `json:"configTestOK"`
	ConfigTestOutput   string   `json:"configTestOutput"`
	ActiveConnections  *int     `json:"activeConnections,omitempty"`
	RequestsTotal      *int     `json:"requestsTotal,omitempty"`
	StubStatusRaw      string   `json:"stubStatusRaw,omitempty"`
	DetectedCandidates []string `json:"detectedCandidates"`
	SiteDirs           []string `json:"siteDirs"`
	InlineServerCount  int      `json:"inlineServerCount"`
}

type HostNginxOperateRes struct {
	Success bool   `json:"success"`
	Output  string `json:"output"`
}

type HostNginxPerfConfig struct {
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

type HostNginxSiteItem struct {
	FileName    string   `json:"fileName"`
	FilePath    string   `json:"filePath"`
	SourceDir   string   `json:"sourceDir"`
	IsSymlink   bool     `json:"isSymlink"`
	LinkTarget  string   `json:"linkTarget,omitempty"`
	Enabled     bool     `json:"enabled"`
	ServerNames []string `json:"serverNames"`
	Listen      []string `json:"listen"`
	ProxyPass   []string `json:"proxyPass"`
	Root        string   `json:"root"`
	SSLEnabled  bool     `json:"sslEnabled"`
	Content     string   `json:"content"`
	UpdatedAt   string   `json:"updatedAt"`
}

type HostNginxSnapshotItem struct {
	SnapshotID string `json:"snapshotID"`
	CreatedAt  string `json:"createdAt"`
	Note       string `json:"note"`
	FileCount  int    `json:"fileCount"`
	Size       int64  `json:"size"`
}

type HostNginxLogRes struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}
