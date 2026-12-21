package security

import "testing"

func TestIsFrontendPath(t *testing.T) {
	allowed := []string{
		"/ecosystem",
		"/ecosystem/",
		"/nodes",
		"/nodes/",
		"/apps/all",
		"/hosts/monitor/export",
		"/websites/dns-record",
		"/websites/nginx",
		"/websites/runtimes/java",
		"/s/AbCdEfGh1234",
	}
	for _, p := range allowed {
		if !IsFrontendPath(p) {
			t.Fatalf("IsFrontendPath(%q) = false, want true", p)
		}
	}

	denied := []string{
		"/api/v2/apps/search",
		"/unknown-route",
		"/entrance-secret",
	}
	for _, p := range denied {
		if IsFrontendPath(p) {
			t.Fatalf("IsFrontendPath(%q) = true, want false", p)
		}
	}
}
