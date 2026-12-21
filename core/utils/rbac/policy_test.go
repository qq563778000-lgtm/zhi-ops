package rbac

import (
	"net/http"
	"testing"
)

func TestAuthorizeRequestMatrix(t *testing.T) {
	superAdmin := BuildPrincipal("__super_admin__", "admin", RoleSuperAdmin, true, true, nil, nil)
	ops := BuildPrincipal("user:2", "ops", RoleOpsAdmin, false, true, []uint{10}, nil)
	dev := BuildPrincipal("user:3", "dev", RoleDeveloper, false, false, []uint{20}, nil)
	auditor := BuildPrincipal("user:4", "audit", RoleAuditor, true, true, nil, nil)

	// Super admin can do everything
	if ok, _ := AuthorizeRequest(superAdmin, http.MethodPost, "/api/v2/core/users", "local", 0); !ok {
		t.Fatalf("super admin must access /core/users")
	}

	// Ops admin cannot manage users or upgrade, can manage containers on authorized node group
	if ok, _ := AuthorizeRequest(ops, http.MethodPost, "/api/v2/core/users", "local", 0); ok {
		t.Fatalf("ops admin must not access /core/users")
	}
	if ok, _ := AuthorizeRequest(ops, http.MethodPost, "/api/v2/containers/operate", "node-a", 10); !ok {
		t.Fatalf("ops admin should operate containers on authorized node group")
	}
	if ok, _ := AuthorizeRequest(ops, http.MethodPost, "/api/v2/containers/operate", "node-b", 99); ok {
		t.Fatalf("ops admin must be blocked from unauthorized node group")
	}

	// Developer can deploy java apps on group 20, cannot touch firewall/terminal/local node
	if ok, _ := AuthorizeRequest(dev, http.MethodPost, "/api/v2/java/apps/upgrade", "dev-node", 20); !ok {
		t.Fatalf("developer should upgrade java app on authorized group")
	}
	if ok, _ := AuthorizeRequest(dev, http.MethodPost, "/api/v2/java/apps/upgrade", "local", 0); ok {
		t.Fatalf("developer without AllowLocalNode must be blocked from local")
	}
	if ok, _ := AuthorizeRequest(dev, http.MethodPost, "/api/v2/hosts/firewall/port", "dev-node", 20); ok {
		t.Fatalf("developer must not manage firewall")
	}
	if ok, _ := AuthorizeRequest(dev, http.MethodGet, "/api/v2/hosts/terminal", "dev-node", 20); ok {
		t.Fatalf("developer must not access terminal")
	}

	// Auditor can search logs/containers, blocked on any mutation
	if ok, _ := AuthorizeRequest(auditor, http.MethodPost, "/api/v2/containers/search", "local", 0); !ok {
		t.Fatalf("auditor should read container search")
	}
	if ok, _ := AuthorizeRequest(auditor, http.MethodPost, "/api/v2/containers/del", "local", 0); ok {
		t.Fatalf("auditor must be blocked from deleting containers")
	}
}

func TestExtraModulesGrantPermission(t *testing.T) {
	devWithDB := BuildPrincipal("user:5", "dev-db", RoleDeveloper, true, true, nil, []string{"database_manage"})
	if !devWithDB.HasPermission("database_view") || !devWithDB.HasPermission("database_manage") {
		t.Fatalf("extra database_manage should imply database_view and database_manage")
	}
	if ok, _ := AuthorizeRequest(devWithDB, http.MethodPost, "/api/v2/databases/mysql/create", "local", 0); !ok {
		t.Fatalf("expected extra database_manage to allow database create")
	}
}
