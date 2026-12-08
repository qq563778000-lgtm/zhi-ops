package service

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/request"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/response"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/repo"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/task"
	"github.com/qq563778000-lgtm/zhi-ops/agent/constant"
	"github.com/qq563778000-lgtm/zhi-ops/agent/global"
	"gorm.io/gorm"
)

type JavaEnvService struct{}

type IJavaEnvService interface {
	List() ([]response.JavaEnvInfo, error)
	Validate(req request.JavaEnvValidateReq) (*response.JavaEnvValidation, error)
	Create(req request.JavaEnvCreate) (*response.JavaEnvInfo, error)
	Update(req request.JavaEnvUpdate) (*response.JavaEnvInfo, error)
	Delete(id uint) error
	SetDefault(id uint) error
	Scan() ([]response.JavaEnvScanItem, error)
	ScanImport(req request.JavaEnvScanImportReq) (int, error)
	Install(req request.JavaEnvInstallReq) error
	GetGlobalEnv() (*response.JavaGlobalEnvInfo, error)
	UpdateGlobalEnv(req request.JavaGlobalEnvUpdateReq) error
}

func NewIJavaEnvService() IJavaEnvService {
	return &JavaEnvService{}
}

const (
	javaProfileBeginMarker = "# BEGIN ZHIOPS JAVA ENV"
	javaProfileEndMarker   = "# END ZHIOPS JAVA ENV"
)

var (
	javaVersionQuoteRe = regexp.MustCompile(`(?:java|openjdk)\s+version\s+"([^"]+)"`)
	javaVersionAnyRe   = regexp.MustCompile(`(\d+(?:\.\d+)*(?:_\d+)?)`)
	javaEnvNameRe      = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)
	javaEnvKeyRe       = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
)

func (s *JavaEnvService) List() ([]response.JavaEnvInfo, error) {
	items, err := javaEnvRepo.List()
	if err != nil {
		return nil, err
	}
	res := make([]response.JavaEnvInfo, 0, len(items))
	for i := range items {
		item := items[i]
		info := toJavaEnvInfo(&item)
		// Refresh live status of binary existence without failing list
		if item.JavaBin != "" {
			if st, statErr := os.Stat(item.JavaBin); statErr == nil && !st.IsDir() {
				info.Status = constant.StatusNormal
				info.HasJar = fileExistsNonDir(filepath.Join(item.JdkPath, "bin", "jar"))
				info.HasJavac = fileExistsNonDir(filepath.Join(item.JdkPath, "bin", "javac"))
			} else {
				info.Status = constant.StatusError
			}
		}
		res = append(res, info)
	}
	return res, nil
}

func (s *JavaEnvService) Validate(req request.JavaEnvValidateReq) (*response.JavaEnvValidation, error) {
	return validateJdkInstallation(req.JdkPath), nil
}

func (s *JavaEnvService) Create(req request.JavaEnvCreate) (*response.JavaEnvInfo, error) {
	name := strings.TrimSpace(req.Name)
	if !javaEnvNameRe.MatchString(name) {
		return nil, fmt.Errorf("invalid JDK name %q: only letters, digits, ., _, - are allowed", name)
	}
	if exist, _ := javaEnvRepo.GetFirst(repo.WithByName(name)); exist != nil {
		return nil, fmt.Errorf("JDK environment %q already exists", name)
	}

	targetPath := strings.TrimSpace(req.JdkPath)
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = constant.JavaJdkSourceCustom
	}

	if strings.TrimSpace(req.ArchivePath) != "" {
		archivePath := filepath.Clean(strings.TrimSpace(req.ArchivePath))
		if !fileExistsNonDir(archivePath) {
			return nil, fmt.Errorf("JDK archive %q does not exist", archivePath)
		}
		installDir := strings.TrimSpace(req.InstallDir)
		baseJdkDir := defaultJdkInstallBaseDir()
		if installDir == "" || filepath.Clean(installDir) == filepath.Clean(baseJdkDir) {
			installDir = filepath.Join(baseJdkDir, name)
		}
		extractedHome, err := extractJdkArchive(archivePath, installDir)
		if err != nil {
			return nil, fmt.Errorf("extract JDK archive failed: %w", err)
		}
		targetPath = extractedHome
	}

	if targetPath == "" {
		return nil, fmt.Errorf("jdkPath or archivePath is required")
	}

	validation := validateJdkInstallation(targetPath)
	if !validation.Valid {
		return nil, fmt.Errorf("invalid JDK installation at %q: %s", targetPath, validation.Error)
	}

	if existByPath, _ := javaEnvRepo.GetFirst(withJdkPath(validation.JdkPath)); existByPath != nil {
		return nil, fmt.Errorf("JDK path %q is already registered as %q", validation.JdkPath, existByPath.Name)
	}

	envJSON, err := marshalEnvList(req.EnvVars)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	if req.IsDefault {
		_ = javaEnvRepo.ClearDefault(ctx)
	}

	item := &model.JavaEnv{
		Name:         name,
		JdkPath:      validation.JdkPath,
		JavaBin:      validation.JavaBin,
		Version:      validation.Version,
		MajorVersion: validation.MajorVersion,
		Vendor:       validation.Vendor,
		Arch:         validation.Arch,
		Source:       source,
		IsDefault:    req.IsDefault,
		EnvVars:      envJSON,
		Status:       constant.StatusNormal,
		Remark:       strings.TrimSpace(req.Remark),
	}
	if err := javaEnvRepo.Create(ctx, item); err != nil {
		return nil, err
	}
	if req.IsDefault {
		_ = applyGlobalJavaProfile(item.JdkPath, req.EnvVars)
	}
	info := toJavaEnvInfo(item)
	info.HasJar = validation.HasJar
	info.HasJavac = validation.HasJavac
	return &info, nil
}

func (s *JavaEnvService) Update(req request.JavaEnvUpdate) (*response.JavaEnvInfo, error) {
	item, err := javaEnvRepo.GetFirst(repo.WithByID(req.ID))
	if err != nil {
		return nil, fmt.Errorf("JDK environment not found")
	}
	name := strings.TrimSpace(req.Name)
	if !javaEnvNameRe.MatchString(name) {
		return nil, fmt.Errorf("invalid JDK name %q", name)
	}
	if other, _ := javaEnvRepo.GetFirst(repo.WithByName(name), repo.WithByNOTID(req.ID)); other != nil {
		return nil, fmt.Errorf("JDK environment %q already exists", name)
	}

	validation := validateJdkInstallation(req.JdkPath)
	if !validation.Valid {
		return nil, fmt.Errorf("invalid JDK installation at %q: %s", req.JdkPath, validation.Error)
	}

	envJSON, err := marshalEnvList(req.EnvVars)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	if req.IsDefault {
		_ = javaEnvRepo.ClearDefault(ctx)
	}

	item.Name = name
	item.JdkPath = validation.JdkPath
	item.JavaBin = validation.JavaBin
	item.Version = validation.Version
	item.MajorVersion = validation.MajorVersion
	item.Vendor = validation.Vendor
	item.Arch = validation.Arch
	item.IsDefault = req.IsDefault
	item.EnvVars = envJSON
	item.Status = constant.StatusNormal
	item.Remark = strings.TrimSpace(req.Remark)

	if err := javaEnvRepo.Save(ctx, item); err != nil {
		return nil, err
	}
	if req.IsDefault {
		_ = applyGlobalJavaProfile(item.JdkPath, req.EnvVars)
	}
	info := toJavaEnvInfo(item)
	info.HasJar = validation.HasJar
	info.HasJavac = validation.HasJavac
	return &info, nil
}

func (s *JavaEnvService) Delete(id uint) error {
	item, err := javaEnvRepo.GetFirst(repo.WithByID(id))
	if err != nil {
		return fmt.Errorf("JDK environment not found")
	}
	apps, err := javaAppRepo.List(withJavaAppJdkID(id))
	if err == nil && len(apps) > 0 {
		return fmt.Errorf("JDK %q is still referenced by %d Java application(s)", item.Name, len(apps))
	}
	return javaEnvRepo.DeleteBy(repo.WithByID(id))
}

func (s *JavaEnvService) SetDefault(id uint) error {
	item, err := javaEnvRepo.GetFirst(repo.WithByID(id))
	if err != nil {
		return fmt.Errorf("JDK environment not found")
	}
	validation := validateJdkInstallation(item.JdkPath)
	if !validation.Valid {
		return fmt.Errorf("JDK %q is invalid: %s", item.JdkPath, validation.Error)
	}
	ctx := context.Background()
	if err := javaEnvRepo.ClearDefault(ctx); err != nil {
		return err
	}
	item.IsDefault = true
	item.Status = constant.StatusNormal
	if err := javaEnvRepo.Save(ctx, item); err != nil {
		return err
	}
	return applyGlobalJavaProfile(item.JdkPath, unmarshalEnvList(item.EnvVars))
}

func (s *JavaEnvService) Scan() ([]response.JavaEnvScanItem, error) {
	registered, _ := javaEnvRepo.List()
	regByPath := make(map[string]struct{}, len(registered))
	for _, item := range registered {
		regByPath[filepath.Clean(item.JdkPath)] = struct{}{}
	}

	candidates := collectHostJdkCandidates()
	seen := make(map[string]struct{})
	var results []response.JavaEnvScanItem
	for _, candidate := range candidates {
		norm := normalizeJdkHomePath(candidate)
		if norm == "" {
			continue
		}
		if resolved, err := filepath.EvalSymlinks(norm); err == nil && resolved != "" {
			norm = normalizeJdkHomePath(resolved)
		}
		norm = filepath.Clean(norm)
		if _, dup := seen[norm]; dup {
			continue
		}
		seen[norm] = struct{}{}
		v := validateJdkInstallation(norm)
		if !v.Valid {
			continue
		}
		_, isReg := regByPath[v.JdkPath]
		suggestedName := buildSuggestedJdkName(v.Vendor, v.MajorVersion, v.Version, filepath.Base(v.JdkPath))
		results = append(results, response.JavaEnvScanItem{
			Name:         suggestedName,
			JdkPath:      v.JdkPath,
			JavaBin:      v.JavaBin,
			Version:      v.Version,
			MajorVersion: v.MajorVersion,
			Vendor:       v.Vendor,
			Arch:         v.Arch,
			Registered:   isReg,
		})
	}
	return results, nil
}

func (s *JavaEnvService) ScanImport(req request.JavaEnvScanImportReq) (int, error) {
	imported := 0
	for _, item := range req.Items {
		name := strings.TrimSpace(item.Name)
		if !javaEnvNameRe.MatchString(name) {
			name = sanitizeJdkName(name)
		}
		if exist, _ := javaEnvRepo.GetFirst(withJdkPath(normalizeJdkHomePath(item.JdkPath))); exist != nil {
			continue
		}
		// Ensure unique name
		baseName := name
		for suffix := 2; ; suffix++ {
			if exist, _ := javaEnvRepo.GetFirst(repo.WithByName(name)); exist == nil {
				break
			}
			name = fmt.Sprintf("%s-%d", baseName, suffix)
		}
		_, err := s.Create(request.JavaEnvCreate{
			Name:      name,
			JdkPath:   item.JdkPath,
			Source:    constant.JavaJdkSourceSystem,
			IsDefault: item.IsDefault,
			Remark:    item.Remark,
		})
		if err == nil {
			imported++
		}
	}
	return imported, nil
}

func (s *JavaEnvService) Install(req request.JavaEnvInstallReq) error {
	name := strings.TrimSpace(req.Name)
	if !javaEnvNameRe.MatchString(name) {
		return fmt.Errorf("invalid JDK name %q", name)
	}
	if exist, _ := javaEnvRepo.GetFirst(repo.WithByName(name)); exist != nil {
		return fmt.Errorf("JDK environment %q already exists", name)
	}
	installDir := strings.TrimSpace(req.InstallDir)
	if installDir == "" {
		installDir = filepath.Join(defaultJdkInstallBaseDir(), name)
	}
	downloadURL := strings.TrimSpace(req.DownloadURL)
	if downloadURL == "" {
		var err error
		downloadURL, err = resolveJdkDownloadURL(req.MajorVersion, req.Vendor, runtime.GOARCH)
		if err != nil {
			return err
		}
	}

	installTask, err := task.NewTaskWithOps(name, task.TaskInstall, task.TaskScopeRuntime, req.TaskID, 0)
	if err != nil {
		return err
	}
	installTask.AddSubTaskWithOps("Install JDK", func(t *task.Task) error {
		t.Logf("Downloading JDK from %s", downloadURL)
		tmpDir, err := os.MkdirTemp("", "zhiops-jdk-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmpDir)

		archiveName := "jdk.tar.gz"
		if strings.HasSuffix(strings.ToLower(downloadURL), ".zip") {
			archiveName = "jdk.zip"
		}
		archivePath := filepath.Join(tmpDir, archiveName)
		if err := downloadFileWithContext(t.TaskCtx, downloadURL, archivePath); err != nil {
			return fmt.Errorf("download JDK failed: %w", err)
		}
		t.Logf("Extracting JDK into %s", installDir)
		extractedHome, err := extractJdkArchive(archivePath, installDir)
		if err != nil {
			return fmt.Errorf("extract JDK failed: %w", err)
		}
		created, err := s.Create(request.JavaEnvCreate{
			Name:      name,
			JdkPath:   extractedHome,
			Source:    constant.JavaJdkSourceDownloaded,
			IsDefault: req.SetDefault,
			Remark:    req.Remark,
		})
		if err != nil {
			return err
		}
		t.Logf("JDK %s (%s) installed at %s", created.Name, created.Version, created.JdkPath)
		return nil
	}, nil, 0, 30*time.Minute)

	go func() {
		_ = installTask.Execute()
	}()
	return nil
}

func (s *JavaEnvService) GetGlobalEnv() (*response.JavaGlobalEnvInfo, error) {
	res := &response.JavaGlobalEnvInfo{
		ProfilePath: constant.JavaGlobalProfilePath,
	}
	if def, err := javaEnvRepo.GetFirst(withDefaultJdk()); err == nil && def != nil {
		res.DefaultJdkID = def.ID
		res.JavaHome = def.JdkPath
		res.EnvVars = unmarshalEnvList(def.EnvVars)
	}
	if res.JavaHome == "" {
		res.JavaHome = strings.TrimSpace(os.Getenv("JAVA_HOME"))
	}
	if content, err := os.ReadFile(constant.JavaGlobalProfilePath); err == nil {
		res.ProfileContent = string(content)
		if parsedHome, parsedVars := parseJavaProfileScript(string(content)); parsedHome != "" {
			if res.JavaHome == "" {
				res.JavaHome = parsedHome
			}
			if len(res.EnvVars) == 0 {
				res.EnvVars = parsedVars
			}
		}
	}
	if bin, err := exec.LookPath("java"); err == nil {
		res.ActiveJavaBin = bin
		if v := validateJdkInstallation(bin); v.Valid {
			res.ActiveVersion = v.Version
			if res.JavaHome != "" && normalizeJdkHomePath(bin) != filepath.Clean(res.JavaHome) {
				res.PathWarning = fmt.Sprintf("Current PATH java (%s -> %s) differs from configured JAVA_HOME (%s). Re-login or run `source %s`.", bin, v.JdkPath, res.JavaHome, constant.JavaGlobalProfilePath)
			}
		}
	}
	return res, nil
}

func (s *JavaEnvService) UpdateGlobalEnv(req request.JavaGlobalEnvUpdateReq) error {
	ctx := context.Background()
	javaHome := normalizeJdkHomePath(req.JavaHome)
	if req.DefaultJdkID > 0 {
		item, err := javaEnvRepo.GetFirst(repo.WithByID(req.DefaultJdkID))
		if err != nil {
			return fmt.Errorf("JDK environment not found")
		}
		if err := javaEnvRepo.ClearDefault(ctx); err != nil {
			return err
		}
		item.IsDefault = true
		envJSON, err := marshalEnvList(req.EnvVars)
		if err != nil {
			return err
		}
		item.EnvVars = envJSON
		if err := javaEnvRepo.Save(ctx, item); err != nil {
			return err
		}
		javaHome = item.JdkPath
	} else if javaHome != "" {
		v := validateJdkInstallation(javaHome)
		if !v.Valid {
			return fmt.Errorf("invalid JAVA_HOME %q: %s", javaHome, v.Error)
		}
		javaHome = v.JdkPath
	}

	if req.ApplyProfile {
		if javaHome == "" {
			return fmt.Errorf("javaHome or defaultJdkID is required to write %s", constant.JavaGlobalProfilePath)
		}
		if err := applyGlobalJavaProfile(javaHome, req.EnvVars); err != nil {
			return err
		}
	}
	return nil
}

func defaultJdkInstallBaseDir() string {
	if strings.TrimSpace(global.Dir.BaseDir) != "" {
		return filepath.Join(global.Dir.BaseDir, "jdk")
	}
	return "/opt/zhiops/jdk"
}

func withJdkPath(jdkPath string) repo.DBOption {
	return func(g *gorm.DB) *gorm.DB {
		return g.Where("jdk_path = ?", filepath.Clean(jdkPath))
	}
}

func withDefaultJdk() repo.DBOption {
	return func(g *gorm.DB) *gorm.DB {
		return g.Where("is_default = ?", true)
	}
}

func normalizeJdkHomePath(input string) string {
	p := strings.TrimSpace(input)
	if p == "" {
		return ""
	}
	p = filepath.Clean(p)
	base := strings.ToLower(filepath.Base(p))
	if base == "java" || base == "java.exe" {
		parent := filepath.Dir(p)
		if strings.EqualFold(filepath.Base(parent), "bin") {
			return filepath.Dir(parent)
		}
		return parent
	}
	if base == "bin" {
		return filepath.Dir(p)
	}
	// Handle macOS/tar bundles with Contents/Home
	if info, err := os.Stat(filepath.Join(p, "Contents", "Home", "bin", "java")); err == nil && !info.IsDir() {
		return filepath.Join(p, "Contents", "Home")
	}
	return p
}

func validateJdkInstallation(rawPath string) *response.JavaEnvValidation {
	home := normalizeJdkHomePath(rawPath)
	res := &response.JavaEnvValidation{
		JdkPath: home,
	}
	if home == "" {
		res.Error = "empty JDK path"
		return res
	}
	javaBin := filepath.Join(home, "bin", "java")
	if runtime.GOOS == "windows" {
		if fileExistsNonDir(javaBin + ".exe") {
			javaBin += ".exe"
		}
	}
	if !fileExistsNonDir(javaBin) {
		res.Error = fmt.Sprintf("java binary not found at %s", javaBin)
		return res
	}
	res.JavaBin = javaBin
	res.HasJar = fileExistsNonDir(filepath.Join(home, "bin", "jar")) || fileExistsNonDir(filepath.Join(home, "bin", "jar.exe"))
	res.HasJavac = fileExistsNonDir(filepath.Join(home, "bin", "javac")) || fileExistsNonDir(filepath.Join(home, "bin", "javac.exe"))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, javaBin, "-version").CombinedOutput()
	rawOut := strings.TrimSpace(string(out))
	res.RawOutput = rawOut
	if err != nil {
		res.Error = fmt.Sprintf("failed to execute java -version: %v (%s)", err, rawOut)
		return res
	}
	ver, major, vendor, arch := parseJavaVersionOutput(rawOut)
	if ver == "" {
		res.Error = fmt.Sprintf("unable to parse java version from output: %s", rawOut)
		return res
	}
	res.Valid = true
	res.Version = ver
	res.MajorVersion = major
	res.Vendor = vendor
	res.Arch = arch
	return res
}

func parseJavaVersionOutput(raw string) (version string, major int, vendor string, arch string) {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	lower := strings.ToLower(raw)

	if m := javaVersionQuoteRe.FindStringSubmatch(raw); len(m) >= 2 {
		version = strings.TrimSpace(m[1])
	} else if len(lines) > 0 {
		if m := javaVersionAnyRe.FindStringSubmatch(lines[0]); len(m) >= 2 {
			version = strings.TrimSpace(m[1])
		}
	}

	if version != "" {
		parts := strings.Split(strings.Split(version, "_")[0], ".")
		if len(parts) >= 2 && parts[0] == "1" {
			major, _ = strconv.Atoi(parts[1])
		} else if len(parts) >= 1 {
			major, _ = strconv.Atoi(parts[0])
		}
	}

	switch {
	case strings.Contains(lower, "temurin") || strings.Contains(lower, "adoptium"):
		vendor = "Eclipse Temurin"
	case strings.Contains(lower, "dragonwell"):
		vendor = "Alibaba Dragonwell"
	case strings.Contains(lower, "corretto"):
		vendor = "Amazon Corretto"
	case strings.Contains(lower, "zulu"):
		vendor = "Azul Zulu"
	case strings.Contains(lower, "graalvm"):
		vendor = "GraalVM"
	case strings.Contains(lower, "bisheng"):
		vendor = "BiSheng JDK"
	case strings.Contains(lower, "kona"):
		vendor = "Tencent Kona"
	case strings.Contains(lower, "microsoft"):
		vendor = "Microsoft OpenJDK"
	case strings.Contains(lower, "java(tm)") || strings.Contains(lower, "oracle"):
		vendor = "Oracle JDK"
	case strings.Contains(lower, "openjdk"):
		vendor = "OpenJDK"
	default:
		vendor = "Custom JDK"
	}

	switch {
	case strings.Contains(lower, "aarch64") || strings.Contains(lower, "arm64"):
		arch = "arm64"
	case strings.Contains(lower, "64-bit"):
		arch = "amd64"
	case strings.Contains(lower, "32-bit"):
		arch = "386"
	default:
		arch = runtime.GOARCH
	}
	return version, major, vendor, arch
}

func collectHostJdkCandidates() []string {
	var candidates []string
	if envHome := strings.TrimSpace(os.Getenv("JAVA_HOME")); envHome != "" {
		candidates = append(candidates, envHome)
	}
	if bin, err := exec.LookPath("java"); err == nil {
		candidates = append(candidates, bin)
	}
	searchRoots := []string{
		"/usr/lib/jvm",
		"/usr/java",
		"/opt",
		"/opt/jdk",
		"/opt/java",
		"/opt/zhiops/jdk",
		"/usr/local/java",
		"/usr/local",
		"/app/jdk",
	}
	if global.Dir.BaseDir != "" {
		searchRoots = append(searchRoots, filepath.Join(global.Dir.BaseDir, "jdk"))
	}
	addHomeManagerRoots := func(homeDir string) {
		if strings.TrimSpace(homeDir) == "" {
			return
		}
		searchRoots = append(searchRoots,
			filepath.Join(homeDir, ".sdkman", "candidates", "java"),
			filepath.Join(homeDir, ".jenv", "versions"),
			filepath.Join(homeDir, ".jabba", "jdk"),
			filepath.Join(homeDir, ".asdf", "installs", "java"),
			filepath.Join(homeDir, ".local", "share", "mise", "installs", "java"),
		)
	}
	if homeDir, err := os.UserHomeDir(); err == nil {
		addHomeManagerRoots(homeDir)
	}
	addHomeManagerRoots("/root")
	if homeUsers, err := os.ReadDir("/home"); err == nil {
		for _, u := range homeUsers {
			if u.IsDir() {
				addHomeManagerRoots(filepath.Join("/home", u.Name()))
			}
		}
	}

	candidates = append(candidates, collectHostJdkCandidatesInRoots(searchRoots)...)
	return candidates
}

func collectHostJdkCandidatesInRoots(searchRoots []string) []string {
	var candidates []string
	seenRoots := make(map[string]struct{})
	checkDir := func(dir string) bool {
		if fileExistsNonDir(filepath.Join(dir, "bin", "java")) {
			candidates = append(candidates, dir)
			return true
		}
		if fileExistsNonDir(filepath.Join(dir, "Contents", "Home", "bin", "java")) {
			candidates = append(candidates, filepath.Join(dir, "Contents", "Home"))
			return true
		}
		return false
	}
	for _, root := range searchRoots {
		cleanRoot := filepath.Clean(root)
		if _, dup := seenRoots[cleanRoot]; dup {
			continue
		}
		seenRoots[cleanRoot] = struct{}{}

		entries, err := os.ReadDir(cleanRoot)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() && entry.Type()&os.ModeSymlink == 0 {
				continue
			}
			full := filepath.Join(cleanRoot, entry.Name())
			if checkDir(full) {
				continue
			}
			// Also scan depth-2 subdirectories (e.g. /opt/vendor/jdk-17, /usr/lib/jvm/custom/jdk-21)
			subEntries, subErr := os.ReadDir(full)
			if subErr != nil {
				continue
			}
			for _, sub := range subEntries {
				if !sub.IsDir() && sub.Type()&os.ModeSymlink == 0 {
					continue
				}
				subFull := filepath.Join(full, sub.Name())
				checkDir(subFull)
			}
		}
	}
	return candidates
}

func buildSuggestedJdkName(vendor string, major int, version, dirName string) string {
	prefix := "jdk"
	low := strings.ToLower(vendor)
	switch {
	case strings.Contains(low, "temurin"):
		prefix = "temurin"
	case strings.Contains(low, "dragonwell"):
		prefix = "dragonwell"
	case strings.Contains(low, "corretto"):
		prefix = "corretto"
	case strings.Contains(low, "zulu"):
		prefix = "zulu"
	case strings.Contains(low, "graal"):
		prefix = "graalvm"
	case strings.Contains(low, "oracle"):
		prefix = "oracle-jdk"
	case strings.Contains(low, "openjdk"):
		prefix = "openjdk"
	}
	if major > 0 {
		return sanitizeJdkName(fmt.Sprintf("%s-%d", prefix, major))
	}
	if version != "" {
		return sanitizeJdkName(fmt.Sprintf("%s-%s", prefix, version))
	}
	return sanitizeJdkName(dirName)
}

func sanitizeJdkName(raw string) string {
	cleaned := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '-'
	}, strings.TrimSpace(raw))
	cleaned = strings.Trim(cleaned, ".-_")
	if cleaned == "" {
		return "custom-jdk"
	}
	if len(cleaned) > 64 {
		cleaned = cleaned[:64]
	}
	return cleaned
}

func extractJdkArchive(archivePath, installDir string) (string, error) {
	installDir = filepath.Clean(installDir)
	if err := os.MkdirAll(installDir, constant.DirPerm); err != nil {
		return "", err
	}
	lower := strings.ToLower(archivePath)
	switch {
	case strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz"):
		if err := extractTarGzSafe(archivePath, installDir); err != nil {
			return "", err
		}
	case strings.HasSuffix(lower, ".zip"):
		if err := extractZipSafe(archivePath, installDir); err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("unsupported JDK archive format (expected .tar.gz, .tgz, or .zip): %s", filepath.Base(archivePath))
	}

	if fileExistsNonDir(filepath.Join(installDir, "bin", "java")) || fileExistsNonDir(filepath.Join(installDir, "bin", "java.exe")) {
		return installDir, nil
	}
	entries, err := os.ReadDir(installDir)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		candidate := normalizeJdkHomePath(filepath.Join(installDir, entry.Name()))
		if fileExistsNonDir(filepath.Join(candidate, "bin", "java")) || fileExistsNonDir(filepath.Join(candidate, "bin", "java.exe")) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("archive extracted to %s, but no bin/java executable was found inside", installDir)
}

func extractTarGzSafe(archivePath, destDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	gzr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gzr.Close()
	tr := tar.NewReader(gzr)
	cleanDest := filepath.Clean(destDir)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		rel := filepath.Clean(hdr.Name)
		if rel == "." || rel == "" {
			continue
		}
		target := filepath.Join(cleanDest, rel)
		if !isWithinDir(cleanDest, target) {
			return fmt.Errorf("illegal path in archive: %s", hdr.Name)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, os.FileMode(hdr.Mode)|0755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), constant.DirPerm); err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode))
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			out.Close()
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(target), constant.DirPerm); err != nil {
				return err
			}
			_ = os.Remove(target)
			if err := os.Symlink(hdr.Linkname, target); err != nil {
				return err
			}
		}
	}
	return nil
}

func extractZipSafe(archivePath, destDir string) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer zr.Close()
	cleanDest := filepath.Clean(destDir)
	for _, f := range zr.File {
		rel := filepath.Clean(f.Name)
		if rel == "." || rel == "" {
			continue
		}
		target := filepath.Join(cleanDest, rel)
		if !isWithinDir(cleanDest, target) {
			return fmt.Errorf("illegal path in zip: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, constant.DirPerm); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), constant.DirPerm); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		mode := f.Mode()
		if mode == 0 {
			mode = 0644
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func resolveJdkDownloadURL(major int, vendor, goArch string) (string, error) {
	if major <= 0 {
		return "", fmt.Errorf("invalid JDK major version %d", major)
	}
	arch := "x64"
	if goArch == "arm64" {
		arch = "aarch64"
	} else if goArch != "amd64" {
		return "", fmt.Errorf("unsupported CPU architecture %q for automatic JDK download; please specify custom downloadURL", goArch)
	}
	switch strings.ToLower(strings.TrimSpace(vendor)) {
	case "", "temurin", "adoptium", "eclipse temurin":
		return fmt.Sprintf("https://api.adoptium.net/v3/binary/latest/%d/ga/linux/%s/jdk/hotspot/normal/eclipse", major, arch), nil
	case "corretto", "amazon corretto":
		return fmt.Sprintf("https://corretto.aws/downloads/latest/amazon-corretto-%d-%s-linux-jdk.tar.gz", major, arch), nil
	case "tuna-temurin", "mirror-temurin":
		return fmt.Sprintf("https://api.adoptium.net/v3/binary/latest/%d/ga/linux/%s/jdk/hotspot/normal/eclipse", major, arch), nil
	default:
		return fmt.Sprintf("https://api.adoptium.net/v3/binary/latest/%d/ga/linux/%s/jdk/hotspot/normal/eclipse", major, arch), nil
	}
}

func downloadFileWithContext(ctx context.Context, urlStr, dstPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 25 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d downloading %s", resp.StatusCode, urlStr)
	}
	if err := os.MkdirAll(filepath.Dir(dstPath), constant.DirPerm); err != nil {
		return err
	}
	out, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, resp.Body)
	return err
}

func renderJavaProfileBlock(javaHome string, envVars []request.Environment) string {
	var b strings.Builder
	b.WriteString(javaProfileBeginMarker + "\n")
	b.WriteString(fmt.Sprintf("export JAVA_HOME=%s\n", shellSingleQuote(filepath.Clean(javaHome))))
	b.WriteString("export PATH=\"$JAVA_HOME/bin:$PATH\"\n")
	for _, ev := range envVars {
		k := strings.TrimSpace(ev.Key)
		if !javaEnvKeyRe.MatchString(k) || k == "JAVA_HOME" || k == "PATH" {
			continue
		}
		b.WriteString(fmt.Sprintf("export %s=%s\n", k, shellSingleQuote(ev.Value)))
	}
	b.WriteString(javaProfileEndMarker + "\n")
	return b.String()
}

func applyGlobalJavaProfile(javaHome string, envVars []request.Environment) error {
	return writeGlobalJavaProfile(constant.JavaGlobalProfilePath, javaHome, envVars)
}

func writeGlobalJavaProfile(profilePath, javaHome string, envVars []request.Environment) error {
	if err := os.MkdirAll(filepath.Dir(profilePath), constant.DirPerm); err != nil {
		return err
	}
	existing := ""
	if raw, err := os.ReadFile(profilePath); err == nil {
		existing = string(raw)
	}
	block := renderJavaProfileBlock(javaHome, envVars)
	var updated string
	if startIdx := strings.Index(existing, javaProfileBeginMarker); startIdx >= 0 {
		if endIdx := strings.Index(existing[startIdx:], javaProfileEndMarker); endIdx >= 0 {
			afterStart := startIdx + endIdx + len(javaProfileEndMarker)
			if afterStart < len(existing) && existing[afterStart] == '\n' {
				afterStart++
			}
			updated = existing[:startIdx] + block + existing[afterStart:]
		} else {
			updated = existing[:startIdx] + block
		}
	} else if strings.TrimSpace(existing) != "" {
		if !strings.HasSuffix(existing, "\n") {
			existing += "\n"
		}
		updated = existing + block
	} else {
		updated = "# Managed by ZhiOps\n" + block
	}
	return os.WriteFile(profilePath, []byte(updated), 0644)
}

func parseJavaProfileScript(content string) (string, []request.Environment) {
	var javaHome string
	var vars []request.Environment
	for _, line := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "export ") {
			continue
		}
		kv := strings.TrimPrefix(line, "export ")
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		val = strings.Trim(val, `"'`)
		if key == "JAVA_HOME" {
			javaHome = val
			continue
		}
		if key == "PATH" {
			continue
		}
		vars = append(vars, request.Environment{Key: key, Value: val})
	}
	return javaHome, vars
}

func marshalEnvList(envVars []request.Environment) (string, error) {
	cleaned := make([]request.Environment, 0, len(envVars))
	for _, ev := range envVars {
		k := strings.TrimSpace(ev.Key)
		if k == "" {
			continue
		}
		if !javaEnvKeyRe.MatchString(k) {
			return "", fmt.Errorf("invalid environment variable name %q", k)
		}
		cleaned = append(cleaned, request.Environment{Key: k, Value: ev.Value})
	}
	data, err := json.Marshal(cleaned)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func unmarshalEnvList(raw string) []request.Environment {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var list []request.Environment
	_ = json.Unmarshal([]byte(raw), &list)
	return list
}

func toJavaEnvInfo(m *model.JavaEnv) response.JavaEnvInfo {
	return response.JavaEnvInfo{
		ID:           m.ID,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
		Name:         m.Name,
		JdkPath:      m.JdkPath,
		JavaBin:      m.JavaBin,
		Version:      m.Version,
		MajorVersion: m.MajorVersion,
		Vendor:       m.Vendor,
		Arch:         m.Arch,
		Source:       m.Source,
		IsDefault:    m.IsDefault,
		EnvVars:      unmarshalEnvList(m.EnvVars),
		Status:       m.Status,
		Remark:       m.Remark,
	}
}

func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func fileExistsNonDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func isWithinDir(baseDir, targetPath string) bool {
	rel, err := filepath.Rel(filepath.Clean(baseDir), filepath.Clean(targetPath))
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}
