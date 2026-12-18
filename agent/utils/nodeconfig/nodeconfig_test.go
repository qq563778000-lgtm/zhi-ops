package nodeconfig

import (
	"path/filepath"
	"testing"
)

func TestSaveLoadNodeConfigAndToken(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "node.json")
	tokPath := filepath.Join(dir, ".nodeProxyID")

	tok, err := GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if len(tok) != 64 {
		t.Fatalf("expected 64-char hex token, got len %d", len(tok))
	}
	if err := SaveTokenToPath(tokPath, tok); err != nil {
		t.Fatalf("SaveTokenToPath failed: %v", err)
	}
	loadedTok, err := LoadTokenFromPath(tokPath)
	if err != nil || loadedTok != tok {
		t.Fatalf("LoadTokenFromPath = %q, %v; want %q", loadedTok, err, tok)
	}

	cfg := &NodeConfig{Scope: "node", Port: 9999, BaseDir: "/opt"}
	if err := SaveToPath(cfgPath, cfg); err != nil {
		t.Fatalf("SaveToPath failed: %v", err)
	}
	loadedCfg, err := LoadFromPath(cfgPath)
	if err != nil {
		t.Fatalf("LoadFromPath failed: %v", err)
	}
	if loadedCfg.Scope != "node" || loadedCfg.Port != 9999 || loadedCfg.BaseDir != "/opt" {
		t.Fatalf("unexpected loaded config: %+v", loadedCfg)
	}
}

func TestEnsureTLSFilesAndFingerprint(t *testing.T) {
	dir := t.TempDir()
	certPath := filepath.Join(dir, "tls", "server.crt")
	keyPath := filepath.Join(dir, "tls", "server.key")

	cert1, _, fp1, err := EnsureTLSFiles(certPath, keyPath)
	if err != nil {
		t.Fatalf("EnsureTLSFiles failed: %v", err)
	}
	if len(fp1) != 64 || len(cert1) == 0 {
		t.Fatalf("unexpected generated cert/fp: %d / %q", len(cert1), fp1)
	}

	_, _, fp2, err := EnsureTLSFiles(certPath, keyPath)
	if err != nil {
		t.Fatalf("second EnsureTLSFiles failed: %v", err)
	}
	if fp1 != fp2 {
		t.Fatalf("expected reused cert fingerprint %q, got %q", fp1, fp2)
	}
	if NormalizeFingerprint("sha256:"+fp1) != fp1 {
		t.Fatalf("NormalizeFingerprint mismatch")
	}
}
