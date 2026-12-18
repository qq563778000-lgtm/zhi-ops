package nodetls

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFingerprintVerification(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	fp := FingerprintDER(srv.Certificate().Raw)
	if len(fp) != 64 {
		t.Fatalf("unexpected fingerprint len: %q", fp)
	}

	// Matching fingerprint succeeds.
	tr, err := BuildHTTPTransport(Config{
		Mode:        ModeFingerprint,
		Fingerprint: "sha256:" + fp,
	}, 0)
	if err != nil {
		t.Fatalf("BuildHTTPTransport failed: %v", err)
	}
	client := &http.Client{Transport: tr}
	resp, err := client.Get(srv.URL)
	if err != nil {
		t.Fatalf("expected matching fingerprint request to succeed, got: %v", err)
	}
	_ = resp.Body.Close()

	// Wrong fingerprint fails TLS verification.
	badTr, err := BuildHTTPTransport(Config{
		Mode:        ModeFingerprint,
		Fingerprint: "0000000000000000000000000000000000000000000000000000000000000000",
	}, 0)
	if err != nil {
		t.Fatalf("BuildHTTPTransport failed: %v", err)
	}
	badClient := &http.Client{Transport: badTr}
	if _, err := badClient.Get(srv.URL); err == nil {
		t.Fatalf("expected wrong fingerprint request to fail")
	}

	// Skip mode succeeds.
	skipTr, err := BuildHTTPTransport(Config{Mode: ModeSkip}, 0)
	if err != nil {
		t.Fatalf("BuildHTTPTransport skip failed: %v", err)
	}
	if skipTr.TLSClientConfig.MinVersion != tls.VersionTLS12 {
		t.Fatalf("expected MinVersion TLS 1.2")
	}
}
