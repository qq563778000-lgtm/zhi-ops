package service

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/request"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/constant"
)

func TestParseJavaVersionOutput(t *testing.T) {
	cases := []struct {
		name      string
		raw       string
		wantVer   string
		wantMajor int
		wantVend  string
		wantArch  string
	}{
		{
			name: "Temurin 17",
			raw: `openjdk version "17.0.12" 2024-07-16
OpenJDK Runtime Environment Temurin-17.0.12+7 (build 17.0.12+7)
OpenJDK 64-Bit Server VM Temurin-17.0.12+7 (build 17.0.12+7, mixed mode, sharing)`,
			wantVer:   "17.0.12",
			wantMajor: 17,
			wantVend:  "Eclipse Temurin",
			wantArch:  "amd64",
		},
		{
			name: "Oracle JDK 8",
			raw: `java version "1.8.0_412"
Java(TM) SE Runtime Environment (build 1.8.0_412-b08)
Java HotSpot(TM) 64-Bit Server VM (build 25.412-b08, mixed mode)`,
			wantVer:   "1.8.0_412",
			wantMajor: 8,
			wantVend:  "Oracle JDK",
			wantArch:  "amd64",
		},
		{
			name: "Corretto 21 aarch64",
			raw: `openjdk version "21.0.4" 2024-07-16 LTS
OpenJDK Runtime Environment Corretto-21.0.4.7.1 (build 21.0.4+7-LTS)
OpenJDK 64-Bit Server VM Corretto-21.0.4.7.1 (build 21.0.4+7-LTS, mixed mode, sharing, aarch64)`,
			wantVer:   "21.0.4",
			wantMajor: 21,
			wantVend:  "Amazon Corretto",
			wantArch:  "arm64",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ver, major, vend, arch := parseJavaVersionOutput(tc.raw)
			if ver != tc.wantVer || major != tc.wantMajor || vend != tc.wantVend || arch != tc.wantArch {
				t.Fatalf("got (%q, %d, %q, %q), want (%q, %d, %q, %q)", ver, major, vend, arch, tc.wantVer, tc.wantMajor, tc.wantVend, tc.wantArch)
			}
		})
	}
}

func TestNormalizeJdkHomePath(t *testing.T) {
	tmp := t.TempDir()
	jdkDir := filepath.Join(tmp, "jdk-17")
	binDir := filepath.Join(jdkDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	javaBin := filepath.Join(binDir, "java")
	if err := os.WriteFile(javaBin, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}

	if got := normalizeJdkHomePath(javaBin); got != jdkDir {
		t.Fatalf("from java bin: got %q, want %q", got, jdkDir)
	}
	if got := normalizeJdkHomePath(binDir); got != jdkDir {
		t.Fatalf("from bin dir: got %q, want %q", got, jdkDir)
	}

	macBundle := filepath.Join(tmp, "zulu-17.jdk")
	macJava := filepath.Join(macBundle, "Contents", "Home", "bin", "java")
	if err := os.MkdirAll(filepath.Dir(macJava), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(macJava, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	wantMac := filepath.Join(macBundle, "Contents", "Home")
	if got := normalizeJdkHomePath(macBundle); got != wantMac {
		t.Fatalf("from mac bundle: got %q, want %q", got, wantMac)
	}
}

func TestExtractJdkArchive(t *testing.T) {
	tmp := t.TempDir()

	// 1. tar.gz extraction with nested top-level directory
	tgzPath := filepath.Join(tmp, "temurin-17.tar.gz")
	f, err := os.Create(tgzPath)
	if err != nil {
		t.Fatal(err)
	}
	gzw := gzip.NewWriter(f)
	tw := tar.NewWriter(gzw)
	content := []byte("#!/bin/sh\necho ok\n")
	if err := tw.WriteHeader(&tar.Header{
		Name:     "jdk-17.0.12+7/bin/java",
		Mode:     0755,
		Size:     int64(len(content)),
		Typeflag: tar.TypeReg,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatal(err)
	}
	_ = tw.Close()
	_ = gzw.Close()
	_ = f.Close()

	tgzOut := filepath.Join(tmp, "out-tgz")
	gotHome, err := extractJdkArchive(tgzPath, tgzOut)
	if err != nil {
		t.Fatalf("extractJdkArchive tar.gz failed: %v", err)
	}
	wantHome := filepath.Join(tgzOut, "jdk-17.0.12+7")
	if gotHome != wantHome {
		t.Fatalf("tar.gz home got %q, want %q", gotHome, wantHome)
	}

	// 2. zip extraction
	zipPath := filepath.Join(tmp, "custom-21.zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	w, err := zw.Create("jdk-21/bin/java")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(content); err != nil {
		t.Fatal(err)
	}
	_ = zw.Close()
	_ = zf.Close()

	zipOut := filepath.Join(tmp, "out-zip")
	gotZipHome, err := extractJdkArchive(zipPath, zipOut)
	if err != nil {
		t.Fatalf("extractJdkArchive zip failed: %v", err)
	}
	wantZipHome := filepath.Join(zipOut, "jdk-21")
	if gotZipHome != wantZipHome {
		t.Fatalf("zip home got %q, want %q", gotZipHome, wantZipHome)
	}

	// 3. zip traversal rejection
	evilZip := filepath.Join(tmp, "evil.zip")
	ef, _ := os.Create(evilZip)
	ew := zw2(ef)
	fw, _ := ew.Create("../../escaped")
	_, _ = fw.Write([]byte("bad"))
	_ = ew.Close()
	_ = ef.Close()
	if _, err := extractJdkArchive(evilZip, filepath.Join(tmp, "out-evil")); err == nil {
		t.Fatalf("expected error for zip path traversal, got nil")
	}
}

func zw2(f *os.File) *zip.Writer {
	return zip.NewWriter(f)
}

func TestGlobalJavaProfileRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	profilePath := filepath.Join(tmp, "zhiops-java.sh")
	initial := "# custom pre-existing header\nexport FOO=bar\n"
	if err := os.WriteFile(profilePath, []byte(initial), 0644); err != nil {
		t.Fatal(err)
	}

	vars := []request.Environment{
		{Key: "JAVA_TOOL_OPTIONS", Value: "-Dfile.encoding=UTF-8"},
		{Key: "MAVEN_OPTS", Value: "-Xmx512m"},
	}
	if err := writeGlobalJavaProfile(profilePath, "/opt/jdk/temurin-17", vars); err != nil {
		t.Fatalf("first writeGlobalJavaProfile failed: %v", err)
	}
	// Idempotent second update replacing JAVA_HOME
	if err := writeGlobalJavaProfile(profilePath, "/opt/jdk/temurin-21", vars); err != nil {
		t.Fatalf("second writeGlobalJavaProfile failed: %v", err)
	}

	raw, err := os.ReadFile(profilePath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "# custom pre-existing header") {
		t.Fatalf("lost pre-existing comment: %s", text)
	}
	if strings.Count(text, javaProfileBeginMarker) != 1 {
		t.Fatalf("expected exactly 1 begin marker, got: %s", text)
	}
	javaHome, parsedVars := parseJavaProfileScript(text)
	if javaHome != "/opt/jdk/temurin-21" {
		t.Fatalf("parsed JAVA_HOME = %q, want /opt/jdk/temurin-21", javaHome)
	}
	if len(parsedVars) < 2 {
		t.Fatalf("expected parsed env vars, got %+v", parsedVars)
	}
}

func TestJavaAppArtifactsAndBackups(t *testing.T) {
	tmp := t.TempDir()
	workDir := filepath.Join(tmp, "demo-svc")
	pkgPath := filepath.Join(workDir, "demo.jar")
	if err := os.MkdirAll(workDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pkgPath, []byte("jar-v1-bytes"), 0644); err != nil {
		t.Fatal(err)
	}

	app := &model.JavaApp{
		Name:        "demo-svc",
		DeployMode:  constant.JavaDeployModeService,
		AppType:     constant.JavaAppTypeJar,
		WorkDir:     workDir,
		PackagePath: pkgPath,
		Version:     "1.0.0",
		Port:        8080,
		JvmOpts:     "-Xms256m -Xmx512m",
		ProgramArgs: "--spring.profiles.active=prod",
		EnvVars:     `[{"key":"APP_ENV","value":"prod"}]`,
		LogPath:     filepath.Join(workDir, "logs", "demo-svc.log"),
		ServiceName: "zhiops-java-demo-svc.service",
		MaxBackups:  2,
	}

	unit := renderJavaSystemdUnit(app)
	if !strings.Contains(unit, "SuccessExitStatus=143") || !strings.Contains(unit, "ExecStart=/bin/sh ") {
		t.Fatalf("unexpected systemd unit:\n%s", unit)
	}
	envScript := renderJavaAppEnvScript(app, "/opt/jdk-17", []request.Environment{{Key: "GLOBAL_K", Value: "v1"}, {Key: "APP_ENV", Value: "override-me"}})
	if !strings.Contains(envScript, "export JAVA_HOME='/opt/jdk-17'") || !strings.Contains(envScript, "export APP_ENV='prod'") {
		t.Fatalf("unexpected env.sh:\n%s", envScript)
	}
	runScript := renderJavaRunScript(app, "/opt/jdk-17/bin/java")
	if !strings.Contains(runScript, "exec '/opt/jdk-17/bin/java' -Xms256m -Xmx512m -jar ") {
		t.Fatalf("unexpected run.sh:\n%s", runScript)
	}
	startScript := renderJavaTraditionalStartScript(app)
	stopScript := renderJavaTraditionalStopScript(app)
	if !strings.Contains(startScript, "nohup /bin/sh") || !strings.Contains(stopScript, "kill -TERM") {
		t.Fatalf("unexpected traditional scripts:\n%s\n%s", startScript, stopScript)
	}

	// Backup creation + listing + pruning
	b1, err := createJavaAppBackup(app, "before 1.0.1")
	if err != nil || b1 == nil {
		t.Fatalf("backup 1 failed: %v", err)
	}
	if b1.SHA256 == "" || b1.Version != "1.0.0" {
		t.Fatalf("invalid backup metadata: %+v", b1)
	}
	_ = os.WriteFile(pkgPath, []byte("jar-v2-bytes"), 0644)
	app.Version = "1.0.1"
	time.Sleep(5 * time.Millisecond)
	if _, err := createJavaAppBackup(app, "before 1.0.2"); err != nil {
		t.Fatalf("backup 2 failed: %v", err)
	}
	app.Version = "1.0.2"
	time.Sleep(5 * time.Millisecond)
	if _, err := createJavaAppBackup(app, "before 1.0.3"); err != nil {
		t.Fatalf("backup 3 failed: %v", err)
	}
	pruneJavaAppBackups(app)
	list := listJavaAppBackupsDir(javaAppBackupsDir(app))
	if len(list) != 2 {
		t.Fatalf("expected 2 backups after pruning (maxBackups=2), got %d", len(list))
	}
}

func TestFilterLogLines(t *testing.T) {
	raw := "2026-12-08 INFO Started Application\n2026-12-08 ERROR Connection refused\n2026-12-08 WARN Retry 1"
	got := filterLogLines(raw, "error")
	if got != "2026-12-08 ERROR Connection refused" {
		t.Fatalf("unexpected filtered log output: %q", got)
	}
	if all := filterLogLines(raw, ""); all != raw {
		t.Fatalf("expected unfiltered output when filter is empty")
	}
}

