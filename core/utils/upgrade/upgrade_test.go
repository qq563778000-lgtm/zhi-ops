package upgrade

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func makeFakeELF(machine uint16) []byte {
	buf := make([]byte, 64)
	copy(buf[0:4], "\x7fELF")
	buf[4] = 2 // 64-bit
	buf[5] = 1 // little-endian
	binary.LittleEndian.PutUint16(buf[18:20], machine)
	return buf
}

func writeTestTarGz(t *testing.T, dst string, entries map[string][]byte, symlinks map[string]string) {
	t.Helper()
	f, err := os.Create(dst)
	if err != nil {
		t.Fatalf("create archive: %v", err)
	}
	defer f.Close()
	gw := gzip.NewWriter(f)
	tw := tar.NewWriter(gw)
	for name, data := range entries {
		hdr := &tar.Header{
			Name:     name,
			Mode:     0755,
			Size:     int64(len(data)),
			Typeflag: tar.TypeReg,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("write header %s: %v", name, err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatalf("write data %s: %v", name, err)
		}
	}
	for name, target := range symlinks {
		hdr := &tar.Header{
			Name:     name,
			Linkname: target,
			Typeflag: tar.TypeSymlink,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("write symlink %s: %v", name, err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
}

func TestEvaluateUpdate(t *testing.T) {
	cases := []struct {
		name       string
		curVer     string
		curSha     string
		tgtVer     string
		tgtSha     string
		wantUpdate bool
		wantType   string
	}{
		{"newer semver", "v2.0.0", "aaa", "v2.0.1", "bbb", true, "version"},
		{"older semver ignored", "v2.1.0", "aaa", "v2.0.9", "bbb", false, ""},
		{"same version different sha", "v2.0.0", "aaa", "v2.0.0", "bbb", true, "build"},
		{"same version missing local sha", "v2.0.0", "", "v2.0.0", "bbb", true, "build"},
		{"same version identical sha case-insensitive", "v2.0.0", "ABCDEF", "v2.0.0", "abcdef", false, ""},
		{"same version missing remote sha", "v2.0.0", "aaa", "v2.0.0", "", false, ""},
		{"empty target version", "v2.0.0", "aaa", "", "bbb", false, ""},
		{"switch stable to edge", "v2.0.0", "aaa", "edge", "bbb", true, "version"},
		{"edge same channel newer sha", "edge", "aaa", "edge", "bbb", true, "build"},
		{"edge same channel identical sha", "edge", "aaa", "edge", "AAA", false, ""},
		{"switch edge back to stable", "edge", "aaa", "v2.0.1", "bbb", true, "version"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotUpdate, gotType := EvaluateUpdate(tc.curVer, tc.curSha, tc.tgtVer, tc.tgtSha)
			if gotUpdate != tc.wantUpdate || gotType != tc.wantType {
				t.Fatalf("got (%v, %q), want (%v, %q)", gotUpdate, gotType, tc.wantUpdate, tc.wantType)
			}
		})
	}
}

func TestParseChecksumFileAndNormalizeDigest(t *testing.T) {
	hashA := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	hashB := "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"
	content := hashA + "  build/zhiops-v2.0.0-linux-amd64.tar.gz\n" + hashB + " *zhiops-v2.0.0-linux-arm64.tar.gz\n"

	got, err := ParseChecksumFile(content, "zhiops-v2.0.0-linux-amd64.tar.gz")
	if err != nil || got != hashA {
		t.Fatalf("expected %s, got %s (err=%v)", hashA, got, err)
	}
	got, err = ParseChecksumFile(content, "zhiops-v2.0.0-linux-arm64.tar.gz")
	if err != nil || got != hashB {
		t.Fatalf("expected %s, got %s (err=%v)", hashB, got, err)
	}
	if _, err := ParseChecksumFile(content, "missing.tar.gz"); err == nil {
		t.Fatalf("expected error for missing asset checksum")
	}
	if got := NormalizeAssetDigest("sha256:" + hashA); got != hashA {
		t.Fatalf("expected normalized digest %s, got %s", hashA, got)
	}
	if got := NormalizeAssetDigest("md5:1234"); got != "" {
		t.Fatalf("expected empty for non-sha256 digest, got %s", got)
	}
}

func TestVerifyFileSHA256(t *testing.T) {
	tmp := t.TempDir()
	file := filepath.Join(tmp, "sample.bin")
	payload := []byte("zhiops-release-payload")
	if err := os.WriteFile(file, payload, 0644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	got, err := VerifyFileSHA256(file, hexSum)
	if err != nil || got != hexSum {
		t.Fatalf("expected match, got %s err=%v", got, err)
	}
	if _, err := VerifyFileSHA256(file, "0000000000000000000000000000000000000000000000000000000000000000"); err == nil {
		t.Fatalf("expected mismatch error")
	}
}

func TestValidateArchive(t *testing.T) {
	tmp := t.TempDir()
	amd64 := makeFakeELF(0x3e)
	arm64 := makeFakeELF(0xb7)

	goodAll := filepath.Join(tmp, "good-all.tar.gz")
	writeTestTarGz(t, goodAll, map[string][]byte{
		"zhiops-v2.0.0-linux-amd64/zhiops-core":                    amd64,
		"zhiops-v2.0.0-linux-amd64/zhiops-agent":                   amd64,
		"zhiops-v2.0.0-linux-amd64/zhictl":                         []byte("#!/bin/bash\n"),
		"zhiops-v2.0.0-linux-amd64/lang/en.sh":                     []byte(""),
		"zhiops-v2.0.0-linux-amd64/initscript/zhiops-core.service": []byte(""),
	}, nil)
	if err := ValidateArchive(goodAll, "amd64", true); err != nil {
		t.Fatalf("expected valid amd64 all-in-one archive, got %v", err)
	}
	if err := ValidateArchive(goodAll, "amd64", false); err != nil {
		t.Fatalf("expected valid amd64 agent-only archive, got %v", err)
	}
	if err := ValidateArchive(goodAll, "arm64", true); err == nil {
		t.Fatalf("expected arch mismatch error")
	}

	missingCore := filepath.Join(tmp, "missing-core.tar.gz")
	writeTestTarGz(t, missingCore, map[string][]byte{
		"pkg/zhiops-agent":                   arm64,
		"pkg/zhictl":                         []byte("#!/bin/bash\n"),
		"pkg/lang/en.sh":                     []byte(""),
		"pkg/initscript/zhiops-agent.service": []byte(""),
	}, nil)
	if err := ValidateArchive(missingCore, "arm64", true); err == nil {
		t.Fatalf("expected missing core error when requireCore=true")
	}
	if err := ValidateArchive(missingCore, "arm64", false); err != nil {
		t.Fatalf("expected valid agent-only archive without core, got %v", err)
	}

	traversal := filepath.Join(tmp, "traversal.tar.gz")
	writeTestTarGz(t, traversal, map[string][]byte{
		"../evil": amd64,
	}, nil)
	if err := ValidateArchive(traversal, "amd64", false); err == nil {
		t.Fatalf("expected path traversal error")
	}

	badSymlink := filepath.Join(tmp, "bad-symlink.tar.gz")
	writeTestTarGz(t, badSymlink, map[string][]byte{
		"pkg/zhiops-agent":                   amd64,
		"pkg/zhictl":                         []byte("#!/bin/bash\n"),
		"pkg/lang/en.sh":                     []byte(""),
		"pkg/initscript/zhiops-agent.service": []byte(""),
	}, map[string]string{
		"pkg/link": "../../etc/passwd",
	})
	if err := ValidateArchive(badSymlink, "amd64", false); err == nil {
		t.Fatalf("expected symlink escape error")
	}
}

func TestMetaAndStatusRoundTripAndResolveBackupDir(t *testing.T) {
	tmp := t.TempDir()
	meta := BuildMeta{
		Version:          "v2.0.0",
		Sha256:           "ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789",
		AssetName:        "zhiops-v2.0.0-linux-amd64.tar.gz",
		ReleaseUpdatedAt: "2026-12-21T00:00:00Z",
		InstalledAt:      "2026-12-21T01:00:00Z",
	}
	if err := SaveBuildMeta(tmp, meta); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadBuildMeta(tmp)
	if err != nil || loaded == nil {
		t.Fatalf("load meta failed: %v", err)
	}
	if loaded.Version != "v2.0.0" || loaded.Sha256 != "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789" {
		t.Fatalf("unexpected meta: %+v", loaded)
	}

	st, err := LoadUpgradeStatus(tmp)
	if err != nil || st.State != StateIdle {
		t.Fatalf("expected idle default status, got %+v err=%v", st, err)
	}
	if err := SaveUpgradeStatus(tmp, UpgradeStatus{State: StateSucceeded, TargetVersion: "v2.0.1"}); err != nil {
		t.Fatal(err)
	}
	st, err = LoadUpgradeStatus(tmp)
	if err != nil || st.State != StateSucceeded || st.TargetVersion != "v2.0.1" {
		t.Fatalf("unexpected status: %+v err=%v", st, err)
	}

	goodBackup := filepath.Join(UpgradeTmpDir(tmp), "v2.0.0-20261221120000")
	if _, err := ResolveBackupDir(tmp, goodBackup); err != nil {
		t.Fatalf("expected valid backup dir, got %v", err)
	}
	if _, err := ResolveBackupDir(tmp, filepath.Join(UpgradeTmpDir(tmp), "..", "escape")); err == nil {
		t.Fatalf("expected error for escaping backup dir")
	}
	if _, err := ResolveBackupDir(tmp, UpgradeTmpDir(tmp)); err == nil {
		t.Fatalf("expected error for root backup dir itself")
	}
}

func TestDropBackupCopiesTimestamped(t *testing.T) {
	tmp := t.TempDir()
	root := UpgradeTmpDir(tmp)
	names := []string{
		"v2.0.0-20261201000000",
		"v2.0.0-20261202000000",
		"edge-20261203000000",
		"staging",
	}
	for _, name := range names {
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		now := time.Now()
		_ = os.Chtimes(dir, now, now)
	}
	if err := DropBackupCopies(tmp, "2"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "v2.0.0-20261201000000")); !os.IsNotExist(err) {
		t.Fatalf("expected oldest backup to be pruned")
	}
	for _, keep := range []string{"v2.0.0-20261202000000", "edge-20261203000000", "staging"} {
		if _, err := os.Stat(filepath.Join(root, keep)); err != nil {
			t.Fatalf("expected %s to remain, err=%v", keep, err)
		}
	}
}

func TestSanitizeTagAndReleaseNotesCounts(t *testing.T) {
	if _, err := SanitizeTag("v2.0.0"); err != nil {
		t.Fatalf("expected valid tag, got %v", err)
	}
	if tag, err := SanitizeTag("edge"); err != nil || tag != EdgeTag {
		t.Fatalf("expected valid edge tag, got %q err=%v", tag, err)
	}
	if got := NormalizeChannel("EDGE"); got != ChannelEdge {
		t.Fatalf("expected edge channel, got %q", got)
	}
	if got := NormalizeChannel("unknown"); got != ChannelStable {
		t.Fatalf("expected stable fallback channel, got %q", got)
	}
	if _, err := SanitizeTag("v2.0.0; rm -rf /"); err == nil {
		t.Fatalf("expected invalid tag rejection")
	}
	body := "## Features\n- one\n- two\n## Bug Fixes\n- fix1\n## 优化\n* opt1\n"
	n, o, f := ParseReleaseNotesCounts(body)
	if n != 2 || o != 1 || f != 1 {
		t.Fatalf("got (%d,%d,%d), want (2,1,1)", n, o, f)
	}
}
