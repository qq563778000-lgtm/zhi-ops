package agentupgrade

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func makeFakeELF(machine uint16) []byte {
	buf := make([]byte, 64)
	copy(buf[0:4], "\x7fELF")
	buf[4] = 2
	buf[5] = 1
	binary.LittleEndian.PutUint16(buf[18:20], machine)
	return buf
}

func makeArchiveBytes(t *testing.T, entries map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	for name, data := range entries {
		hdr := &tar.Header{
			Name:     name,
			Mode:     0755,
			Size:     int64(len(data)),
			Typeflag: tar.TypeReg,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestWriteAndVerifyStreamAndValidateArchive(t *testing.T) {
	tmp := t.TempDir()
	amd64 := makeFakeELF(0x3e)
	payload := makeArchiveBytes(t, map[string][]byte{
		"zhiops-v2.0.1-linux-amd64/zhiops-agent":                   amd64,
		"zhiops-v2.0.1-linux-amd64/zhictl":                         []byte("#!/bin/bash\n"),
		"zhiops-v2.0.1-linux-amd64/lang/zh.sh":                     []byte(""),
		"zhiops-v2.0.1-linux-amd64/initscript/zhiops-agent.service": []byte(""),
	})
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	dst := filepath.Join(tmp, "staging", "pkg.tar.gz")
	actual, n, err := WriteAndVerifyStream(dst, bytes.NewReader(payload), hexSum, 10<<20)
	if err != nil || actual != hexSum || n != int64(len(payload)) {
		t.Fatalf("stream write failed: actual=%s n=%d err=%v", actual, n, err)
	}
	if err := ValidateArchive(dst, "amd64", false); err != nil {
		t.Fatalf("expected valid agent-only archive, got %v", err)
	}
	if err := ValidateArchive(dst, "amd64", true); err == nil {
		t.Fatalf("expected error when core is required")
	}
	if err := ValidateArchive(dst, "arm64", false); err == nil {
		t.Fatalf("expected arch mismatch error")
	}

	// Oversized stream rejected
	if _, _, err := WriteAndVerifyStream(filepath.Join(tmp, "too-big.tar.gz"), bytes.NewReader(payload), hexSum, 16); err == nil {
		t.Fatalf("expected size limit error")
	}
}

func TestListBackupsAndResolveBackupDir(t *testing.T) {
	tmp := t.TempDir()
	root := UpgradeTmpDir(tmp)
	for _, name := range []string{"v2.0.0-20261201000000", "edge-20261221010101", "staging"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	backups := ListBackups(tmp)
	if len(backups) != 2 {
		t.Fatalf("expected 2 backups, got %d (%+v)", len(backups), backups)
	}
	if _, err := ResolveBackupDir(tmp, backups[0].Path); err != nil {
		t.Fatalf("expected valid backup path, got %v", err)
	}
	if _, err := ResolveBackupDir(tmp, filepath.Join(root, "..", "escape")); err == nil {
		t.Fatalf("expected path traversal rejection")
	}
}

func TestSanitizeTagAndNormalizeChannel(t *testing.T) {
	if tag, err := SanitizeTag("edge"); err != nil || tag != EdgeTag {
		t.Fatalf("unexpected edge sanitize: %q err=%v", tag, err)
	}
	if _, err := SanitizeTag("v2.1.0"); err != nil {
		t.Fatalf("unexpected semver sanitize err: %v", err)
	}
	if _, err := SanitizeTag("bad;tag"); err == nil {
		t.Fatalf("expected invalid tag error")
	}
	if NormalizeChannel("EDGE") != ChannelEdge || NormalizeChannel("other") != ChannelStable {
		t.Fatalf("unexpected channel normalization")
	}
}
