package rbac

import (
	"net/http"
	"strings"
)

const (
	RoleSuperAdmin = "super_admin"
	RoleOpsAdmin   = "ops_admin"
	RoleDeveloper  = "developer"
	RoleAuditor    = "auditor"
)

type RoleMeta struct {
	Code        string   `json:"code"`
	SessionRole string   `json:"sessionRole"`
	NameZH      string   `json:"nameZH"`
	NameEN      string   `json:"nameEN"`
	DescZH      string   `json:"descZH"`
	DescEN      string   `json:"descEN"`
	ReadOnly    bool     `json:"readOnly"`
	NodeAdmin   bool     `json:"nodeAdmin"`
	Permissions []string `json:"permissions"`
}

type ModuleOption struct {
	Code   string `json:"code"`
	NameZH string `json:"nameZH"`
	NameEN string `json:"nameEN"`
}

var allModulePermissions = []string{
	"host_monitor_view", "host_monitor_manage",
	"host_file_view", "host_file_manage",
	"host_firewall_view", "host_firewall_manage",
	"host_disk_view", "host_disk_manage",
	"host_network_view", "host_network_manage",
	"host_process_view", "host_process_manage",
	"host_ssh_view", "host_ssh_manage",
	"website_view", "website_manage",
	"website_cert_view", "website_cert_manage",
	"website_runtime_view", "website_runtime_manage",
	"container_view", "container_manage",
	"app_view", "app_manage",
	"database_view", "database_manage",
	"cronjob_view", "cronjob_manage",
	"toolbox_view", "toolbox_manage",
	"log_view",
	"alert_view", "alert_manage",
	"backup_view", "backup_manage",
	"xpack_vm_view", "xpack_vm_manage",
	"ai_gpu_view", "ai_gpu_manage",
	"ai_model_view", "ai_model_manage",
	"ai_agent_view", "ai_agent_manage",
	"ai_mcp_view", "ai_mcp_manage",
	"mcp_access_view",
}

var builtinRoles = map[string]RoleMeta{
	RoleSuperAdmin: {
		Code:        RoleSuperAdmin,
		SessionRole: "ADMIN",
		NameZH:      "超级管理员",
		NameEN:      "Super Admin",
		DescZH:      "拥有全部节点、系统设置、用户权限管理、系统升级与全模块读写权限",
		DescEN:      "Full access to all nodes, system settings, users/RBAC, upgrades, and all modules",
		ReadOnly:    false,
		NodeAdmin:   true,
		Permissions: append([]string(nil), allModulePermissions...),
	},
	RoleOpsAdmin: {
		Code:        RoleOpsAdmin,
		SessionRole: "OPS_ADMIN",
		NameZH:      "运维管理员",
		NameEN:      "Ops Admin",
		DescZH:      "在授权节点组内拥有全运维模块（容器/网站/Java/Nginx/数据库/防火墙/终端/备份）操作权限，不可修改面板安全设置与用户权限",
		DescEN:      "Full ops access within authorized node groups; cannot change system security, upgrades, or users",
		ReadOnly:    false,
		NodeAdmin:   true,
		Permissions: append([]string(nil), allModulePermissions...),
	},
	RoleDeveloper: {
		Code:        RoleDeveloper,
		SessionRole: "DEVELOPER",
		NameZH:      "研发人员",
		NameEN:      "Developer",
		DescZH:      "聚焦应用发布与排查：可操作授权节点的网站/Java/Nginx/容器/运行环境，查看监控/文件/日志/AI，无终端、防火墙、SSH 与系统设置权限",
		DescEN:      "App delivery and troubleshooting: manage websites/Java/Nginx/containers, view monitor/files/logs; no terminal/firewall/SSH",
		ReadOnly:    false,
		NodeAdmin:   false,
		Permissions: []string{
			"website_view", "website_manage",
			"website_runtime_view", "website_runtime_manage",
			"website_cert_view",
			"container_view", "container_manage",
			"app_view",
			"host_monitor_view",
			"host_file_view",
			"log_view",
			"ai_model_view",
			"ai_agent_view",
		},
	},
	RoleAuditor: {
		Code:        RoleAuditor,
		SessionRole: "AUDITOR",
		NameZH:      "只读审计员",
		NameEN:      "Read-Only Auditor",
		DescZH:      "仅可查看授权节点的监控、网站、容器、数据库、日志与告警状态，后端严格拦截一切写操作与终端访问",
		DescEN:      "Read-only visibility across authorized nodes; all write operations and terminal access are blocked",
		ReadOnly:    true,
		NodeAdmin:   false,
		Permissions: []string{
			"host_monitor_view",
			"host_disk_view",
			"host_network_view",
			"host_process_view",
			"website_view",
			"website_cert_view",
			"website_runtime_view",
			"container_view",
			"database_view",
			"cronjob_view",
			"app_view",
			"log_view",
			"alert_view",
			"backup_view",
		},
	},
}

var selectableModules = []ModuleOption{
	{Code: "website_manage", NameZH: "网站与宿主机 Nginx 管理", NameEN: "Website & Host Nginx Manage"},
	{Code: "website_runtime_manage", NameZH: "Java 与多语言运行环境管理", NameEN: "Java & Runtimes Manage"},
	{Code: "website_cert_manage", NameZH: "SSL 证书管理", NameEN: "SSL Certificates Manage"},
	{Code: "container_manage", NameZH: "容器与编排管理", NameEN: "Containers & Compose Manage"},
	{Code: "app_manage", NameZH: "应用商店管理", NameEN: "App Store Manage"},
	{Code: "database_manage", NameZH: "数据库管理", NameEN: "Database Manage"},
	{Code: "cronjob_manage", NameZH: "计划任务管理", NameEN: "Cronjob Manage"},
	{Code: "host_file_manage", NameZH: "主机文件读写管理", NameEN: "Host Files Write Manage"},
	{Code: "host_firewall_manage", NameZH: "防火墙规则管理", NameEN: "Firewall Manage"},
	{Code: "host_monitor_view", NameZH: "主机监控查看", NameEN: "Host Monitor View"},
	{Code: "log_view", NameZH: "日志查看", NameEN: "Logs View"},
	{Code: "alert_manage", NameZH: "告警配置管理", NameEN: "Alert Config Manage"},
	{Code: "backup_manage", NameZH: "备份账号管理", NameEN: "Backup Account Manage"},
	{Code: "ai_agent_manage", NameZH: "AI 智能体与模型管理", NameEN: "AI Agent & Models Manage"},
}

func IsValidRole(role string) bool {
	_, ok := builtinRoles[strings.ToLower(strings.TrimSpace(role))]
	return ok
}

func GetRoleMeta(role string) (RoleMeta, bool) {
	m, ok := builtinRoles[strings.ToLower(strings.TrimSpace(role))]
	return m, ok
}

func ListBuiltinRoles() []RoleMeta {
	return []RoleMeta{
		builtinRoles[RoleSuperAdmin],
		builtinRoles[RoleOpsAdmin],
		builtinRoles[RoleDeveloper],
		builtinRoles[RoleAuditor],
	}
}

func ListSelectableModules() []ModuleOption {
	return append([]ModuleOption(nil), selectableModules...)
}

func SessionRoleFor(role string) string {
	if m, ok := GetRoleMeta(role); ok {
		return m.SessionRole
	}
	return "AUDITOR"
}

func EffectivePermissions(role string, extraModules []string) []string {
	meta, ok := GetRoleMeta(role)
	if !ok {
		meta = builtinRoles[RoleAuditor]
	}
	set := make(map[string]struct{}, len(meta.Permissions)+len(extraModules)*2)
	res := make([]string, 0, len(meta.Permissions)+len(extraModules)*2)
	add := func(code string) {
		c := strings.TrimSpace(code)
		if c == "" {
			return
		}
		if _, exists := set[c]; !exists {
			set[c] = struct{}{}
			res = append(res, c)
		}
	}
	for _, p := range meta.Permissions {
		add(p)
	}
	if !meta.ReadOnly {
		for _, m := range extraModules {
			add(m)
			if strings.HasSuffix(m, "_manage") {
				add(strings.TrimSuffix(m, "_manage") + "_view")
			}
		}
	}
	return res
}

type Principal struct {
	UserID         string
	Username       string
	Role           string // super_admin | ops_admin | developer | auditor
	AllowAllNodes  bool
	AllowLocalNode bool
	NodeGroupIDs   []uint
	Permissions    map[string]struct{}
}

func BuildPrincipal(userID, username, role string, allowAllNodes, allowLocalNode bool, nodeGroupIDs []uint, extraModules []string) Principal {
	perms := EffectivePermissions(role, extraModules)
	permSet := make(map[string]struct{}, len(perms))
	for _, p := range perms {
		permSet[p] = struct{}{}
	}
	return Principal{
		UserID:         userID,
		Username:       username,
		Role:           strings.ToLower(strings.TrimSpace(role)),
		AllowAllNodes:  allowAllNodes || strings.EqualFold(role, RoleSuperAdmin),
		AllowLocalNode: allowLocalNode || allowAllNodes || strings.EqualFold(role, RoleSuperAdmin),
		NodeGroupIDs:   nodeGroupIDs,
		Permissions:    permSet,
	}
}

func (p Principal) IsSuperAdmin() bool {
	return p.Role == RoleSuperAdmin
}

func (p Principal) HasPermission(code string) bool {
	if p.IsSuperAdmin() || code == "" {
		return true
	}
	if _, ok := p.Permissions[code]; ok {
		return true
	}
	if strings.HasSuffix(code, "_view") {
		manage := strings.TrimSuffix(code, "_view") + "_manage"
		if _, ok := p.Permissions[manage]; ok {
			return true
		}
	}
	return false
}

func (p Principal) CanAccessNode(nodeName string, nodeGroupID uint) bool {
	if p.IsSuperAdmin() || p.AllowAllNodes {
		return true
	}
	if nodeName == "" || nodeName == "local" {
		return p.AllowLocalNode
	}
	for _, gid := range p.NodeGroupIDs {
		if gid == nodeGroupID {
			return true
		}
	}
	return false
}

// AuthorizeRequest evaluates module, read-only, and node-scope policies for an API request.
func AuthorizeRequest(p Principal, method, rawPath, targetNode string, targetNodeGroupID uint) (bool, string) {
	if p.IsSuperAdmin() {
		return true, ""
	}
	cleanPath := strings.TrimSpace(rawPath)
	if idx := strings.IndexByte(cleanPath, '?'); idx >= 0 {
		cleanPath = cleanPath[:idx]
	}

	// 基础登录/个人中心/公共元数据接口放行
	if isSelfOrCommonPath(cleanPath) {
		return true, ""
	}

	// 超管专属控制面路径
	if isSuperAdminOnlyPath(method, cleanPath) {
		return false, "insufficient privileges: super administrator required"
	}

	// 节点范围鉴权（除 /api/v2/core/nodes/list 和 /simple/all 外）
	if !strings.HasPrefix(cleanPath, "/api/v2/core/") {
		if !p.CanAccessNode(targetNode, targetNodeGroupID) {
			return false, "access denied for target node"
		}
	}

	readOnlyReq := isReadOnlyRequest(method, cleanPath)

	// 只读审计角色拦截一切写操作
	if p.Role == RoleAuditor && !readOnlyReq {
		return false, "read-only auditor cannot perform write operations"
	}

	// 终端接口仅超管或运维管理员可用
	if strings.HasPrefix(cleanPath, "/api/v2/hosts/terminal") || strings.HasPrefix(cleanPath, "/api/v2/terminal") {
		if meta, ok := GetRoleMeta(p.Role); !ok || !meta.NodeAdmin {
			return false, "terminal access requires administrator or ops_admin role"
		}
		return true, ""
	}

	requiredPerm := resolveRequiredPermission(cleanPath, readOnlyReq)
	if requiredPerm != "" && !p.HasPermission(requiredPerm) {
		return false, "missing required permission: " + requiredPerm
	}
	return true, ""
}

func isSelfOrCommonPath(p string) bool {
	allowedPrefixes := []string{
		"/api/v2/core/auth/",
		"/api/v2/core/settings/search/base",
		"/api/v2/core/settings/file/download",
		"/api/v2/core/settings/memo",
		"/api/v2/core/nodes/list",
		"/api/v2/core/nodes/simple/all",
		"/api/v2/core/groups/search",
		"/api/v2/dashboard/",
		"/api/v2/health/check",
		"/api/v2/logs/tasks/executing/count",
	}
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}

func isSuperAdminOnlyPath(method, p string) bool {
	if strings.HasPrefix(p, "/api/v2/core/users") {
		return true
	}
	if strings.HasPrefix(p, "/api/v2/core/settings/upgrade") ||
		strings.HasPrefix(p, "/api/v2/core/settings/port") ||
		strings.HasPrefix(p, "/api/v2/core/settings/bind") ||
		strings.HasPrefix(p, "/api/v2/core/settings/ssl") ||
		strings.HasPrefix(p, "/api/v2/core/settings/proxy") ||
		strings.HasPrefix(p, "/api/v2/core/settings/menu") {
		return true
	}
	if p == "/api/v2/core/settings/update" {
		return true
	}
	if strings.HasPrefix(p, "/api/v2/core/nodes/") {
		// 允许所有已登录用户读取列表、简报与只读巡检大盘，写操作与远程批量升级/执行仅超管
		if p == "/api/v2/core/nodes/list" || p == "/api/v2/core/nodes/simple/all" {
			return false
		}
		if method == http.MethodGet && (p == "/api/v2/core/nodes/overview" || p == "/api/v2/core/nodes/monitor/config") {
			return false
		}
		return true
	}
	if p == "/api/v2/core/nodes" {
		return true
	}
	if strings.HasPrefix(p, "/api/v2/settings/upgrade") || strings.HasPrefix(p, "/api/v2/settings/node/exec") {
		return true
	}
	return false
}

func isReadOnlyRequest(method, p string) bool {
	if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
		return true
	}
	lower := strings.ToLower(p)
	readSuffixes := []string{
		"/search", "/list", "/load", "/info", "/detail", "/stats", "/status",
		"/overview", "/history", "/preview", "/logs", "/check", "/options", "/counts", "/tree",
		"/read", "/content", "/size", "/all", "/scan",
	}
	for _, suf := range readSuffixes {
		if strings.HasSuffix(lower, suf) {
			return true
		}
	}
	return false
}

func resolveRequiredPermission(p string, readOnly bool) string {
	suffix := "_manage"
	if readOnly {
		suffix = "_view"
	}
	switch {
	case strings.HasPrefix(p, "/api/v2/java") || strings.HasPrefix(p, "/api/v2/runtimes"):
		return "website_runtime" + suffix
	case strings.HasPrefix(p, "/api/v2/websites/ssl") || strings.HasPrefix(p, "/api/v2/websites/acme") ||
		strings.HasPrefix(p, "/api/v2/websites/dns") || strings.HasPrefix(p, "/api/v2/websites/ca"):
		return "website_cert" + suffix
	case strings.HasPrefix(p, "/api/v2/websites") || strings.HasPrefix(p, "/api/v2/host-nginx") || strings.HasPrefix(p, "/api/v2/openresty"):
		return "website" + suffix
	case strings.HasPrefix(p, "/api/v2/containers") || strings.HasPrefix(p, "/api/v2/images") || strings.HasPrefix(p, "/api/v2/core/ecosystem"):
		return "container" + suffix
	case strings.HasPrefix(p, "/api/v2/apps"):
		return "app" + suffix
	case strings.HasPrefix(p, "/api/v2/databases"):
		return "database" + suffix
	case strings.HasPrefix(p, "/api/v2/cronjobs"):
		return "cronjob" + suffix
	case strings.HasPrefix(p, "/api/v2/files"):
		return "host_file" + suffix
	case strings.HasPrefix(p, "/api/v2/hosts/firewall"):
		return "host_firewall" + suffix
	case strings.HasPrefix(p, "/api/v2/hosts/monitor"):
		return "host_monitor" + suffix
	case strings.HasPrefix(p, "/api/v2/hosts/ssh"):
		return "host_ssh" + suffix
	case strings.HasPrefix(p, "/api/v2/hosts/disk"):
		return "host_disk" + suffix
	case strings.HasPrefix(p, "/api/v2/hosts/network"):
		return "host_network" + suffix
	case strings.HasPrefix(p, "/api/v2/process"):
		return "host_process" + suffix
	case strings.HasPrefix(p, "/api/v2/logs") || strings.HasPrefix(p, "/api/v2/core/logs"):
		return "log_view"
	case strings.HasPrefix(p, "/api/v2/alert"):
		return "alert" + suffix
	case strings.HasPrefix(p, "/api/v2/backups") || strings.HasPrefix(p, "/api/v2/core/backups"):
		return "backup" + suffix
	case strings.HasPrefix(p, "/api/v2/toolbox"):
		return "toolbox" + suffix
	case strings.HasPrefix(p, "/api/v2/vms"):
		return "xpack_vm" + suffix
	case strings.HasPrefix(p, "/api/v2/ai/gpu"):
		return "ai_gpu" + suffix
	case strings.HasPrefix(p, "/api/v2/ai/mcp"):
		return "ai_mcp" + suffix
	case strings.HasPrefix(p, "/api/v2/ai/agents"):
		return "ai_agent" + suffix
	case strings.HasPrefix(p, "/api/v2/ai/"):
		return "ai_model" + suffix
	default:
		return ""
	}
}
