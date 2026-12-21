package service

import (
	"net/http"
	"testing"
)

func TestNormalizeNodeArchAndAgentJSONResponse(t *testing.T) {
	if normalizeNodeArch("x86_64") != "amd64" || normalizeNodeArch("aarch64") != "arm64" {
		t.Fatalf("unexpected arch normalization")
	}
	if err := checkAgentJSONResponse(http.StatusOK, []byte(`{"code":200,"message":"ok"}`)); err != nil {
		t.Fatalf("expected nil for 200 ok response, got %v", err)
	}
	if err := checkAgentJSONResponse(http.StatusOK, []byte(`{"code":500,"message":"checksum mismatch"}`)); err == nil {
		t.Fatalf("expected error for code=500 response")
	}
	if err := checkAgentJSONResponse(http.StatusBadGateway, []byte(`bad gateway`)); err == nil {
		t.Fatalf("expected error for HTTP 502 response")
	}
}
