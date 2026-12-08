package constant

const (
	JavaDeployModeService     = "service"
	JavaDeployModeTraditional = "traditional"

	JavaAppTypeJar    = "jar"
	JavaAppTypeWar    = "war"
	JavaAppTypeCustom = "custom"

	JavaJdkSourceSystem     = "system"
	JavaJdkSourceCustom     = "custom"
	JavaJdkSourceDownloaded = "downloaded"

	JavaGlobalProfilePath = "/etc/profile.d/zhiops-java.sh"

	HostNginxBinaryPathKey  = "HostNginxBinaryPath"
	HostNginxConfPathKey    = "HostNginxConfPath"
	HostNginxConfDDirKey    = "HostNginxConfDDir"
	HostNginxLogDirKey      = "HostNginxLogDir"
	HostNginxServiceNameKey = "HostNginxServiceName"
	HostNginxPidPathKey     = "HostNginxPidPath"
	HostNginxStatusURLKey   = "HostNginxStatusURL"
)
