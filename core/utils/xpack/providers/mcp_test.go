package providers

import (
	"net/http"
	"testing"
)

func TestValidateMCPAPIBoundaryMultiNodeAndHighRiskBlocks(t *testing.T) {
	// Multi-node numeric ID allowed for agent APIs
	if err := ValidateMCPAPIBoundary("12", http.MethodGet, "/api/v2/dashboard/current/node"); err != nil {
		t.Fatalf("expected multi-node dashboard read allowed, got %v", err)
	}
	if err := ValidateMCPAPIBoundary("12", http.MethodPost, "/api/v2/java/apps/logs"); err != nil {
		t.Fatalf("expected multi-node java logs read allowed, got %v", err)
	}

	// High-risk paths must be blocked for MCP
	blocked := []struct {
		nodeID string
		method string
		path   string
	}{
		{"local", http.MethodPost, "/api/v2/core/users"},
		{"local", http.MethodPost, "/api/v2/core/settings/upgrade"},
		{"local", http.MethodPost, "/api/v2/core/nodes/upgrade/batch"},
		{"local", http.MethodPost, "/api/v2/core/nodes/exec/batch"},
		{"12", http.MethodPost, "/api/v2/settings/node/exec"},
		{"12", http.MethodPost, "/api/v2/settings/upgrade/direct"},
		{"12", http.MethodGet, "/api/v2/core/nodes/overview"},
	}
	for _, tc := range blocked {
		if err := ValidateMCPAPIBoundary(tc.nodeID, tc.method, tc.path); err == nil {
			t.Fatalf("expected MCP boundary block for (%s, %s, %s)", tc.nodeID, tc.method, tc.path)
		}
	}
}
