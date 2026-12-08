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

func TestCollectHostJdkCandidatesInRoots(t *testing.T) {
	tmp := t.TempDir()
	mustCreateJava := func(parts ...string) string {
		home := filepath.Join(parts...)
		javaBin := filepath.Join(home, "bin", "java")
		if err := os.MkdirAll(filepath.Dir(javaBin), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(javaBin, []byte("#!/bin/sh\n"), 0755); err != nil {
			t.Fatal(err)
		}
		return home
	}

	optRoot := filepath.Join(tmp, "opt")
	sdkRoot := filepath.Join(tmp, "home", "dev", ".sdkman", "candidates", "java")

	d1 := mustCreateJava(optRoot, "jdk-17")
	d2 := mustCreateJava(optRoot, "vendor", "jdk-21")
	macBundle := filepath.Join(optRoot, "zulu-11.jdk")
	d3 := mustCreateJava(macBundle, "Contents", "Home")
	d4 := mustCreateJava(sdkRoot, "17.0.12-tem")

	got := collectHostJdkCandidatesInRoots([]string{optRoot, sdkRoot})
	gotSet := make(map[string]struct{}, len(got))
	for _, item := range got {
		gotSet[filepath.Clean(item)] = struct{}{}
	}

	for _, want := range []string{d1, d2, d3, d4} {
		if _, ok := gotSet[filepath.Clean(want)]; !ok {
			t.Fatalf("expected JDK candidate %q in %v", want, got)
		}
	}
}

func TestParseSystemdJavaUnitAndCommandArgs(t *testing.T) {
	tmp := t.TempDir()
	workDir := filepath.Join(tmp, "order-svc")
	if err := os.MkdirAll(workDir, 0755); err != nil {
		t.Fatal(err)
	}

	// 1. Direct ExecStart Java command with line continuation
	unitContent := `[Unit]
Description=Legacy Order Service
[Service]
User=appuser
WorkingDirectory=` + workDir + `
PIDFile=/var/run/order.pid
StandardOutput=append:/var/log/order/app.log
ExecStart=/opt/jdk-17/bin/java -Xms512m \
  -Xmx1g -jar app/order-service.jar --server.port=8091 --spring.profiles.active=prod
`
	u1, ok := parseSystemdJavaUnit("order.service", "/etc/systemd/system/order.service", unitContent)
	if !ok {
		t.Fatalf("expected systemd unit to be detected as Java")
	}
	if u1.RunUser != "appuser" || u1.PidFile != "/var/run/order.pid" || u1.LogPath != "/var/log/order/app.log" {
		t.Fatalf("unexpected unit metadata: %+v", u1)
	}
	if u1.AppType != constant.JavaAppTypeJar || u1.PortHint != 8091 {
		t.Fatalf("unexpected parsed type/port: type=%q port=%d", u1.AppType, u1.PortHint)
	}
	wantJar := filepath.Join(workDir, "app", "order-service.jar")
	if filepath.Clean(u1.PackagePath) != filepath.Clean(wantJar) {
		t.Fatalf("PackagePath got %q, want %q", u1.PackagePath, wantJar)
	}
	if !strings.Contains(u1.JvmOpts, "-Xmx1g") || !strings.Contains(u1.ProgramArgs, "--spring.profiles.active=prod") {
		t.Fatalf("unexpected opts/args: jvm=%q prog=%q", u1.JvmOpts, u1.ProgramArgs)
	}

	// 2. Shell script wrapper with JAVA_HOME
	scriptPath := filepath.Join(workDir, "start.sh")
	scriptBody := `#!/bin/sh
export JAVA_HOME=/opt/custom-jdk-21
cd ` + workDir + `
exec $JAVA_HOME/bin/java -Dserver.port=9002 -jar billing.jar --env=staging
`
	if err := os.WriteFile(scriptPath, []byte(scriptBody), 0755); err != nil {
		t.Fatal(err)
	}
	wrappedUnit := `[Service]
WorkingDirectory=` + workDir + `
ExecStart=/bin/sh ` + scriptPath + `
`
	u2, ok := parseSystemdJavaUnit("billing.service", "/etc/systemd/system/billing.service", wrappedUnit)
	if !ok {
		t.Fatalf("expected shell-wrapped systemd unit to be detected as Java")
	}
	if u2.PortHint != 9002 || filepath.Clean(u2.PackagePath) != filepath.Clean(filepath.Join(workDir, "billing.jar")) {
		t.Fatalf("unexpected wrapped parse: %+v", u2)
	}
	if filepath.Clean(u2.CustomJavaHome) != filepath.Clean("/opt/custom-jdk-21") {
		t.Fatalf("CustomJavaHome got %q, want /opt/custom-jdk-21", u2.CustomJavaHome)
	}

	// 3. Non-Java unit should be ignored
	nonJava := `[Service]
ExecStart=/usr/sbin/nginx -g "daemon off;"
`
	if _, ok := parseSystemdJavaUnit("nginx.service", "/lib/systemd/system/nginx.service", nonJava); ok {
		t.Fatalf("nginx.service should not be classified as a Java unit")
	}
}

func TestBuildJavaAppScanItems(t *testing.T) {
	units := []scannedSystemdJavaUnit{
		{
			ServiceName: "orders.service",
			UnitPath:    "/etc/systemd/system/orders.service",
			AppType:     constant.JavaAppTypeJar,
			PackagePath: "/opt/orders/orders.jar",
			WorkDir:     "/opt/orders",
			PortHint:    8081,
		},
	}
	procs := []scannedProcJava{
		{
			PID:         101,
			ServiceUnit: "orders.service",
			PackagePath: "/opt/orders/orders.jar",
			WorkDir:     "/opt/orders",
			Ports:       []int{8081},
			MemoryMB:    256.5,
			CommandLine: "java -jar /opt/orders/orders.jar",
		},
		{
			PID:         202,
			PackagePath: "/srv/legacy/gateway.jar",
			WorkDir:     "/srv/legacy",
			AppType:     constant.JavaAppTypeJar,
			Ports:       []int{9090},
			MemoryMB:    128.0,
			CommandLine: "java -jar /srv/legacy/gateway.jar",
		},
	}
	existing := []model.JavaApp{
		{
			ID:          7,
			Name:        "orders-managed",
			ServiceName: "orders.service",
			PackagePath: "/opt/orders/orders.jar",
		},
	}

	items := buildJavaAppScanItems(units, procs, existing, false)
	if len(items) != 2 {
		t.Fatalf("expected 2 merged scan items (deduped PID 101 into orders.service), got %d: %+v", len(items), items)
	}

	var managedCount, unmanagedCount int
	for _, it := range items {
		if it.AlreadyManaged {
			managedCount++
			if it.ManagedAppID != 7 || it.PID != 101 || !it.Running || it.MemoryMB != 256.5 {
				t.Fatalf("unexpected merged managed item: %+v", it)
			}
		} else {
			unmanagedCount++
			if it.SourceType != "process" || it.DeployMode != constant.JavaDeployModeTraditional || it.Port != 9090 {
				t.Fatalf("unexpected unmanaged process item: %+v", it)
			}
		}
	}
	if managedCount != 1 || unmanagedCount != 1 {
		t.Fatalf("expected 1 managed + 1 unmanaged item, got %d / %d", managedCount, unmanagedCount)
	}
}

func TestSyncJavaAppArtifactsPreserveScripts(t *testing.T) {
	tmp := t.TempDir()
	workDir := filepath.Join(tmp, "external-app")
	binDir := filepath.Join(workDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	customRun := filepath.Join(binDir, "run.sh")
	sentinel := "#!/bin/sh\necho custom-do-not-overwrite\n"
	if err := os.WriteFile(customRun, []byte(sentinel), 0755); err != nil {
		t.Fatal(err)
	}

	app := &model.JavaApp{
		Name:            "external-app",
		DeployMode:      constant.JavaDeployModeTraditional,
		AppType:         constant.JavaAppTypeJar,
		WorkDir:         workDir,
		PackagePath:     filepath.Join(workDir, "app.jar"),
		Adopted:         true,
		PreserveScripts: true,
	}
	if err := syncJavaAppArtifacts(app); err != nil {
		t.Fatalf("syncJavaAppArtifacts with PreserveScripts=true returned error: %v", err)
	}
	after, err := os.ReadFile(customRun)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != sentinel {
		t.Fatalf("PreserveScripts=true modified existing run.sh: got %q", string(after))
	}
	if fileExistsNonDir(filepath.Join(binDir, "env.sh")) {
		t.Fatalf("PreserveScripts=true should not generate env.sh")
	}
}

