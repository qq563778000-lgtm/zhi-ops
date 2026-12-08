package service

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto/response"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/constant"
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/controller"
)

type scannedSystemdJavaUnit struct {
	ServiceName    string
	UnitPath       string
	Description    string
	RunUser        string
	WorkDir        string
	ExecStart      string
	PidFile        string
	LogPath        string
	CustomJavaHome string
	JavaBin        string
	AppType        string
	PackagePath    string
	JvmOpts        string
	ProgramArgs    string
	CustomCmd      string
	PortHint       int
	CommandLine    string
}

type scannedProcJava struct {
	PID            int
	RunUser        string
	WorkDir        string
	JavaBin        string
	CustomJavaHome string
	AppType        string
	PackagePath    string
	JvmOpts        string
	ProgramArgs    string
	CustomCmd      string
	PortHint       int
	Ports          []int
	MemoryMB       float64
	CommandLine    string
	ServiceUnit    string
}

type parsedJavaCmd struct {
	IsJava         bool
	JavaBin        string
	CustomJavaHome string
	AppType        string
	PackagePath    string
	JvmOpts        string
	ProgramArgs    string
	CustomCmd      string
	PortHint       int
	CommandLine    string
}

var (
	cgroupServiceRe = regexp.MustCompile(`([a-zA-Z0-9_.@-]+\.service)\b`)
	flagPortArgRe   = regexp.MustCompile(`^(?:--server\.port|-Dserver\.port|--port)=([0-9]{2,5})$`)
)

func scanHostJavaApps(existing []model.JavaApp) []response.JavaAppScanItem {
	unitDirs := []string{
		"/etc/systemd/system",
		"/run/systemd/system",
		"/lib/systemd/system",
		"/usr/lib/systemd/system",
	}
	units := scanSystemdJavaUnits(unitDirs)
	passwdMap := loadEtcPasswdUIDMap("/etc/passwd")
	listenPorts := scanProcListeningPorts("/proc")
	procs := scanProcJavaProcesses("/proc", passwdMap, listenPorts)
	return buildJavaAppScanItems(units, procs, existing, true)
}

func buildJavaAppScanItems(
	units []scannedSystemdJavaUnit,
	procs []scannedProcJava,
	existing []model.JavaApp,
	checkSystemdState bool,
) []response.JavaAppScanItem {
	matchedProcPID := make(map[int]struct{})
	var items []response.JavaAppScanItem

	for _, u := range units {
		var matched *scannedProcJava
		// 1. Match by systemd cgroup service name
		for i := range procs {
			if procs[i].ServiceUnit == u.ServiceName {
				matched = &procs[i]
				matchedProcPID[procs[i].PID] = struct{}{}
				break
			}
		}
		// 2. Fallback: match by MainPID from systemctl if available
		var active, autoStart bool
		var mainPID int
		if checkSystemdState {
			active, _ = controller.CheckActive(u.ServiceName)
			autoStart, _ = controller.CheckEnable(u.ServiceName)
			if out, err := exec.Command("systemctl", "show", "-p", "MainPID", "--value", u.ServiceName).Output(); err == nil {
				mainPID, _ = strconv.Atoi(strings.TrimSpace(string(out)))
			}
		}
		if matched == nil && mainPID > 0 {
			for i := range procs {
				if procs[i].PID == mainPID {
					matched = &procs[i]
					matchedProcPID[procs[i].PID] = struct{}{}
					break
				}
			}
		}
		// 3. Fallback: match by PackagePath
		if matched == nil && u.PackagePath != "" {
			cleanPkg := filepath.Clean(u.PackagePath)
			for i := range procs {
				if _, used := matchedProcPID[procs[i].PID]; used {
					continue
				}
				if procs[i].PackagePath != "" && filepath.Clean(procs[i].PackagePath) == cleanPkg {
					matched = &procs[i]
					matchedProcPID[procs[i].PID] = struct{}{}
					break
				}
			}
		}

		item := response.JavaAppScanItem{
			Key:            "unit:" + u.ServiceName,
			SourceType:     "systemd",
			Name:           sanitizeDiscoveredJavaAppName(strings.TrimSuffix(u.ServiceName, ".service")),
			DisplayName:    u.Description,
			DeployMode:     constant.JavaDeployModeService,
			AppType:        u.AppType,
			ServiceName:    u.ServiceName,
			UnitPath:       u.UnitPath,
			PID:            mainPID,
			Port:           u.PortHint,
			WorkDir:        u.WorkDir,
			PackagePath:    u.PackagePath,
			CustomJavaHome: u.CustomJavaHome,
			JavaBin:        u.JavaBin,
			JvmOpts:        u.JvmOpts,
			ProgramArgs:    u.ProgramArgs,
			CustomCmd:      u.CustomCmd,
			RunUser:        u.RunUser,
			LogPath:        u.LogPath,
			PidFile:        u.PidFile,
			CommandLine:    u.CommandLine,
			Running:        active,
			AutoStart:      autoStart,
		}
		if item.DisplayName == "" {
			item.DisplayName = strings.TrimSuffix(u.ServiceName, ".service")
		}
		if matched != nil {
			item.PID = matched.PID
			item.Running = true
			item.MemoryMB = matched.MemoryMB
			item.Ports = matched.Ports
			if len(matched.Ports) > 0 {
				item.Port = matched.Ports[0]
			} else if item.Port == 0 {
				item.Port = matched.PortHint
			}
			if item.WorkDir == "" {
				item.WorkDir = matched.WorkDir
			}
			if item.PackagePath == "" && matched.PackagePath != "" {
				item.PackagePath = matched.PackagePath
				item.AppType = matched.AppType
			}
			if item.CustomJavaHome == "" {
				item.CustomJavaHome = matched.CustomJavaHome
			}
			if item.JavaBin == "" {
				item.JavaBin = matched.JavaBin
			}
			if item.JvmOpts == "" {
				item.JvmOpts = matched.JvmOpts
			}
			if item.ProgramArgs == "" {
				item.ProgramArgs = matched.ProgramArgs
			}
			if item.RunUser == "" {
				item.RunUser = matched.RunUser
			}
			if matched.CommandLine != "" {
				item.CommandLine = matched.CommandLine
			}
		}
		if item.WorkDir == "" && item.PackagePath != "" {
			item.WorkDir = filepath.Dir(item.PackagePath)
		}
		if item.WorkDir == "" {
			item.WorkDir = "/opt"
		}
		if item.RunUser == "" {
			item.RunUser = "root"
		}
		if item.AppType == "" {
			item.AppType = constant.JavaAppTypeCustom
		}
		markManagedScanItem(&item, existing)
		items = append(items, item)
	}

	for _, p := range procs {
		if _, used := matchedProcPID[p.PID]; used {
			continue
		}
		baseName := ""
		if p.PackagePath != "" {
			baseName = strings.TrimSuffix(filepath.Base(p.PackagePath), filepath.Ext(p.PackagePath))
		} else if p.WorkDir != "" && p.WorkDir != "/" {
			baseName = filepath.Base(p.WorkDir)
		} else {
			baseName = fmt.Sprintf("java-%d", p.PID)
		}
		port := p.PortHint
		if len(p.Ports) > 0 {
			port = p.Ports[0]
		}
		workDir := p.WorkDir
		if workDir == "" && p.PackagePath != "" {
			workDir = filepath.Dir(p.PackagePath)
		}
		if workDir == "" {
			workDir = "/opt"
		}
		runUser := p.RunUser
		if runUser == "" {
			runUser = "root"
		}
		item := response.JavaAppScanItem{
			Key:            fmt.Sprintf("pid:%d", p.PID),
			SourceType:     "process",
			Name:           sanitizeDiscoveredJavaAppName(baseName),
			DisplayName:    baseName,
			DeployMode:     constant.JavaDeployModeTraditional,
			AppType:        p.AppType,
			PID:            p.PID,
			Port:           port,
			Ports:          p.Ports,
			MemoryMB:       p.MemoryMB,
			WorkDir:        workDir,
			PackagePath:    p.PackagePath,
			CustomJavaHome: p.CustomJavaHome,
			JavaBin:        p.JavaBin,
			JvmOpts:        p.JvmOpts,
			ProgramArgs:    p.ProgramArgs,
			CustomCmd:      p.CustomCmd,
			RunUser:        runUser,
			CommandLine:    p.CommandLine,
			Running:        true,
		}
		markManagedScanItem(&item, existing)
		items = append(items, item)
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].AlreadyManaged != items[j].AlreadyManaged {
			return !items[i].AlreadyManaged
		}
		if items[i].Running != items[j].Running {
			return items[i].Running
		}
		return items[i].Name < items[j].Name
	})
	return items
}

func markManagedScanItem(item *response.JavaAppScanItem, existing []model.JavaApp) {
	cleanPkg := ""
	if item.PackagePath != "" {
		cleanPkg = filepath.Clean(item.PackagePath)
	}
	cleanWork := ""
	if item.WorkDir != "" {
		cleanWork = filepath.Clean(item.WorkDir)
	}
	for i := range existing {
		app := &existing[i]
		if item.ServiceName != "" && app.ServiceName != "" && strings.EqualFold(app.ServiceName, item.ServiceName) {
			item.AlreadyManaged = true
			item.ManagedAppID = app.ID
			item.ManagedAppName = app.Name
			return
		}
		if cleanPkg != "" && app.PackagePath != "" && filepath.Clean(app.PackagePath) == cleanPkg {
			item.AlreadyManaged = true
			item.ManagedAppID = app.ID
			item.ManagedAppName = app.Name
			return
		}
		if cleanWork != "" && app.WorkDir != "" && filepath.Clean(app.WorkDir) == cleanWork && item.Port > 0 && app.Port == item.Port {
			item.AlreadyManaged = true
			item.ManagedAppID = app.ID
			item.ManagedAppName = app.Name
			return
		}
	}
}

func scanSystemdJavaUnits(unitDirs []string) []scannedSystemdJavaUnit {
	seenUnit := make(map[string]struct{})
	var units []scannedSystemdJavaUnit

	for _, dir := range unitDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if !strings.HasSuffix(name, ".service") || strings.Contains(name, "@") {
				continue
			}
			if _, dup := seenUnit[name]; dup {
				continue
			}
			seenUnit[name] = struct{}{}

			if entry.IsDir() {
				continue
			}
			fullPath := filepath.Join(dir, name)
			if target, linkErr := os.Readlink(fullPath); linkErr == nil && target == "/dev/null" {
				continue
			}
			raw, err := os.ReadFile(fullPath)
			if err != nil {
				continue
			}
			unit, ok := parseSystemdJavaUnit(name, fullPath, string(raw))
			if ok {
				units = append(units, unit)
			}
		}
	}
	return units
}

func parseSystemdJavaUnit(serviceName, unitPath, content string) (scannedSystemdJavaUnit, bool) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	// Unfold backslash line continuations
	normalized = strings.ReplaceAll(normalized, "\\\n", " ")

	var section string
	var desc, user, workDir, execStart, pidFile, logPath string
	for _, rawLine := range strings.Split(normalized, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(line, "["), "]"))
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		switch section {
		case "unit":
			if strings.EqualFold(key, "Description") {
				desc = val
			}
		case "service":
			switch {
			case strings.EqualFold(key, "User"):
				user = val
			case strings.EqualFold(key, "WorkingDirectory"):
				workDir = val
			case strings.EqualFold(key, "ExecStart"):
				if val != "" {
					execStart = val
				}
			case strings.EqualFold(key, "PIDFile"):
				pidFile = val
			case strings.EqualFold(key, "StandardOutput"):
				if strings.HasPrefix(val, "file:") {
					logPath = strings.TrimSpace(strings.TrimPrefix(val, "file:"))
				} else if strings.HasPrefix(val, "append:") {
					logPath = strings.TrimSpace(strings.TrimPrefix(val, "append:"))
				}
			}
		}
	}

	if execStart == "" {
		return scannedSystemdJavaUnit{}, false
	}

	parsed := parseExecStartJavaCommand(execStart, workDir)
	if !parsed.IsJava {
		return scannedSystemdJavaUnit{}, false
	}

	return scannedSystemdJavaUnit{
		ServiceName:    serviceName,
		UnitPath:       unitPath,
		Description:    desc,
		RunUser:        user,
		WorkDir:        workDir,
		ExecStart:      execStart,
		PidFile:        pidFile,
		LogPath:        logPath,
		CustomJavaHome: parsed.CustomJavaHome,
		JavaBin:        parsed.JavaBin,
		AppType:        parsed.AppType,
		PackagePath:    parsed.PackagePath,
		JvmOpts:        parsed.JvmOpts,
		ProgramArgs:    parsed.ProgramArgs,
		CustomCmd:      parsed.CustomCmd,
		PortHint:       parsed.PortHint,
		CommandLine:    parsed.CommandLine,
	}, true
}

func parseExecStartJavaCommand(execStart, workDir string) parsedJavaCmd {
	cleaned := strings.TrimSpace(execStart)
	for len(cleaned) > 0 && strings.ContainsRune("-@+!:", rune(cleaned[0])) {
		cleaned = strings.TrimSpace(cleaned[1:])
	}
	tokens := splitShellTokens(cleaned)
	if len(tokens) == 0 {
		return parsedJavaCmd{}
	}
	// Strip /usr/bin/env prefix
	if filepath.Base(tokens[0]) == "env" && len(tokens) > 1 {
		i := 1
		for i < len(tokens) && strings.Contains(tokens[i], "=") {
			i++
		}
		if i < len(tokens) {
			tokens = tokens[i:]
		}
	}

	// Unwrap `/bin/sh -c "..."` or `bash -c "..."`
	base0 := filepath.Base(tokens[0])
	if (base0 == "sh" || base0 == "bash") && len(tokens) >= 3 && (tokens[1] == "-c" || tokens[1] == "-lc") {
		innerTokens := splitShellTokens(tokens[2])
		if parsed := parseJavaCommandArgs(innerTokens, workDir); parsed.IsJava {
			return parsed
		}
	}

	// Unwrap `/bin/sh /path/to/script.sh`
	if (base0 == "sh" || base0 == "bash") && len(tokens) >= 2 && !strings.HasPrefix(tokens[1], "-") {
		scriptPath := resolveRelativePath(tokens[1], workDir)
		if parsed := inspectShellScriptForJava(scriptPath, workDir); parsed.IsJava {
			return parsed
		}
	}

	if parsed := parseJavaCommandArgs(tokens, workDir); parsed.IsJava {
		return parsed
	}

	// Maybe ExecStart directly runs a wrapper shell script
	if strings.HasSuffix(tokens[0], ".sh") {
		scriptPath := resolveRelativePath(tokens[0], workDir)
		if parsed := inspectShellScriptForJava(scriptPath, workDir); parsed.IsJava {
			return parsed
		}
	}
	return parsedJavaCmd{}
}

func inspectShellScriptForJava(scriptPath, workDir string) parsedJavaCmd {
	info, err := os.Stat(scriptPath)
	if err != nil || info.IsDir() || info.Size() > 128*1024 {
		return parsedJavaCmd{}
	}
	raw, err := os.ReadFile(scriptPath)
	if err != nil {
		return parsedJavaCmd{}
	}
	scriptWorkDir := workDir
	if scriptWorkDir == "" {
		scriptWorkDir = filepath.Dir(scriptPath)
	}
	var envJavaHome string
	content := strings.ReplaceAll(string(raw), "\r\n", "\n")
	content = strings.ReplaceAll(content, "\\\n", " ")
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export JAVA_HOME=") || strings.HasPrefix(line, "JAVA_HOME=") {
			val := strings.TrimPrefix(strings.TrimPrefix(line, "export "), "JAVA_HOME=")
			envJavaHome = strings.Trim(val, `"' `)
			continue
		}
		if strings.HasPrefix(line, "cd ") {
			dir := strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "cd ")), `"'`)
			if filepath.IsAbs(dir) {
				scriptWorkDir = dir
			}
			continue
		}
		if strings.HasPrefix(line, "exec ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "exec "))
		} else if strings.HasPrefix(line, "nohup ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "nohup "))
		}
		tokens := splitShellTokens(line)
		if len(tokens) == 0 {
			continue
		}
		// Expand simple $JAVA_HOME or ${JAVA_HOME} references if found
		if envJavaHome != "" {
			tokens[0] = strings.ReplaceAll(tokens[0], "${JAVA_HOME}", envJavaHome)
			tokens[0] = strings.ReplaceAll(tokens[0], "$JAVA_HOME", envJavaHome)
		}
		if parsed := parseJavaCommandArgs(tokens, scriptWorkDir); parsed.IsJava {
			if parsed.CustomJavaHome == "" && envJavaHome != "" && !strings.Contains(envJavaHome, "$") {
				parsed.CustomJavaHome = normalizeJdkHomePath(envJavaHome)
			}
			return parsed
		}
	}
	return parsedJavaCmd{}
}

func parseJavaCommandArgs(tokens []string, workDir string) parsedJavaCmd {
	if len(tokens) == 0 {
		return parsedJavaCmd{}
	}
	bin := tokens[0]
	binBase := strings.ToLower(filepath.Base(bin))
	isJavaBin := binBase == "java" || binBase == "javaw" || binBase == "java.exe"

	hasJarFlag := false
	jarIdx := -1
	jarPath := ""
	portHint := 0
	var jvmTokens []string
	var progTokens []string

	for i := 1; i < len(tokens); i++ {
		tok := tokens[i]
		if m := flagPortArgRe.FindStringSubmatch(tok); len(m) == 2 && portHint == 0 {
			portHint, _ = strconv.Atoi(m[1])
		}
		if jarIdx >= 0 {
			progTokens = append(progTokens, tok)
			continue
		}
		if tok == "-jar" && i+1 < len(tokens) {
			hasJarFlag = true
			jarIdx = i + 1
			jarPath = tokens[i+1]
			i++
			continue
		}
		if strings.HasPrefix(tok, "-D") || strings.HasPrefix(tok, "-X") || strings.HasPrefix(tok, "-XX:") ||
			strings.HasPrefix(tok, "-agent") || strings.HasPrefix(tok, "-javaagent") ||
			tok == "-server" || tok == "-client" || tok == "-ea" || tok == "-enableassertions" {
			jvmTokens = append(jvmTokens, tok)
			continue
		}
		if (tok == "-cp" || tok == "-classpath" || tok == "-p" || tok == "--module-path") && i+1 < len(tokens) {
			jvmTokens = append(jvmTokens, tok, tokens[i+1])
			i++
			continue
		}
		// Non-JVM token without -jar -> custom command (e.g. MainClass)
		jvmTokens = append(jvmTokens, tok)
	}

	if !isJavaBin && !hasJarFlag {
		return parsedJavaCmd{}
	}

	// Filter out shell redirect tokens from program args
	var cleanProg []string
	for _, t := range progTokens {
		if t == "&" || strings.HasPrefix(t, ">") || strings.HasPrefix(t, ">>") || strings.HasPrefix(t, "2>") || strings.HasPrefix(t, "1>") || t == ">/dev/null" || t == "2>&1" {
			break
		}
		cleanProg = append(cleanProg, t)
	}

	res := parsedJavaCmd{
		IsJava:      true,
		JavaBin:     bin,
		JvmOpts:     strings.Join(jvmTokens, " "),
		ProgramArgs: strings.Join(cleanProg, " "),
		PortHint:    portHint,
		CommandLine: strings.Join(tokens, " "),
	}
	if strings.Contains(bin, "/") || strings.Contains(bin, "\\") {
		res.CustomJavaHome = normalizeJdkHomePath(bin)
	}

	if hasJarFlag && jarPath != "" {
		res.PackagePath = resolveRelativePath(jarPath, workDir)
		lowPkg := strings.ToLower(res.PackagePath)
		if strings.HasSuffix(lowPkg, ".war") {
			res.AppType = constant.JavaAppTypeWar
		} else {
			res.AppType = constant.JavaAppTypeJar
		}
	} else {
		res.AppType = constant.JavaAppTypeCustom
		res.CustomCmd = res.CommandLine
		// Reset JvmOpts when full customCmd is used so it isn't duplicated
		res.JvmOpts = ""
		res.ProgramArgs = ""
	}
	return res
}

func scanProcJavaProcesses(procRoot string, passwdMap map[string]string, listenPorts map[int][]int) []scannedProcJava {
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return nil
	}
	var results []scannedProcJava
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, convErr := strconv.Atoi(entry.Name())
		if convErr != nil || pid <= 0 {
			continue
		}
		pidDir := filepath.Join(procRoot, entry.Name())
		rawCmd, err := os.ReadFile(filepath.Join(pidDir, "cmdline"))
		if err != nil || len(rawCmd) == 0 {
			continue
		}
		parts := bytes.Split(rawCmd, []byte{0})
		var argv []string
		for _, p := range parts {
			if len(p) > 0 {
				argv = append(argv, string(p))
			}
		}
		if len(argv) == 0 {
			continue
		}
		base0 := strings.ToLower(filepath.Base(argv[0]))
		exePath, _ := os.Readlink(filepath.Join(pidDir, "exe"))
		exeBase := strings.ToLower(filepath.Base(exePath))
		if base0 != "java" && base0 != "javaw" && exeBase != "java" && exeBase != "javaw" {
			continue
		}
		if exePath != "" && !strings.Contains(argv[0], "/") && !strings.Contains(argv[0], "\\") {
			argv[0] = exePath
		}

		cwd, _ := os.Readlink(filepath.Join(pidDir, "cwd"))
		parsed := parseJavaCommandArgs(argv, cwd)
		if !parsed.IsJava {
			continue
		}

		uid, memMB := readProcStatusMeta(filepath.Join(pidDir, "status"))
		runUser := passwdMap[uid]
		if runUser == "" {
			runUser = uid
		}
		serviceUnit := ""
		if cgRaw, cgErr := os.ReadFile(filepath.Join(pidDir, "cgroup")); cgErr == nil {
			if m := cgroupServiceRe.FindStringSubmatch(string(cgRaw)); len(m) >= 2 {
				serviceUnit = m[1]
			}
		}

		results = append(results, scannedProcJava{
			PID:            pid,
			RunUser:        runUser,
			WorkDir:        cwd,
			JavaBin:        parsed.JavaBin,
			CustomJavaHome: parsed.CustomJavaHome,
			AppType:        parsed.AppType,
			PackagePath:    parsed.PackagePath,
			JvmOpts:        parsed.JvmOpts,
			ProgramArgs:    parsed.ProgramArgs,
			CustomCmd:      parsed.CustomCmd,
			PortHint:       parsed.PortHint,
			Ports:          listenPorts[pid],
			MemoryMB:       memMB,
			CommandLine:    parsed.CommandLine,
			ServiceUnit:    serviceUnit,
		})
	}
	return results
}

func scanProcListeningPorts(procRoot string) map[int][]int {
	inodePorts := make(map[string]int)
	parseNetTCP := func(file string) {
		f, err := os.Open(file)
		if err != nil {
			return
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		first := true
		for scanner.Scan() {
			if first {
				first = false
				continue
			}
			fields := strings.Fields(scanner.Text())
			if len(fields) < 10 || fields[3] != "0A" { // 0A == TCP_LISTEN
				continue
			}
			colon := strings.LastIndexByte(fields[1], ':')
			if colon < 0 {
				continue
			}
			port, err := strconv.ParseInt(fields[1][colon+1:], 16, 32)
			if err != nil || port <= 0 || port > 65535 {
				continue
			}
			inode := fields[9]
			if inode != "" && inode != "0" {
				inodePorts[inode] = int(port)
			}
		}
	}
	parseNetTCP(filepath.Join(procRoot, "net", "tcp"))
	parseNetTCP(filepath.Join(procRoot, "net", "tcp6"))

	result := make(map[int][]int)
	if len(inodePorts) == 0 {
		return result
	}
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return result
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, convErr := strconv.Atoi(entry.Name())
		if convErr != nil || pid <= 0 {
			continue
		}
		fdDir := filepath.Join(procRoot, entry.Name(), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			continue
		}
		portSet := make(map[int]struct{})
		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil {
				continue
			}
			if strings.HasPrefix(link, "socket:[") && strings.HasSuffix(link, "]") {
				inode := strings.TrimSuffix(strings.TrimPrefix(link, "socket:["), "]")
				if p, ok := inodePorts[inode]; ok {
					portSet[p] = struct{}{}
				}
			}
		}
		if len(portSet) > 0 {
			ports := make([]int, 0, len(portSet))
			for p := range portSet {
				ports = append(ports, p)
			}
			sort.Ints(ports)
			result[pid] = ports
		}
	}
	return result
}

func loadEtcPasswdUIDMap(path string) map[string]string {
	m := make(map[string]string)
	raw, err := os.ReadFile(path)
	if err != nil {
		return m
	}
	for _, line := range strings.Split(string(raw), "\n") {
		parts := strings.Split(strings.TrimSpace(line), ":")
		if len(parts) >= 3 && parts[0] != "" && parts[2] != "" {
			m[parts[2]] = parts[0]
		}
	}
	return m
}

func readProcStatusMeta(statusPath string) (uid string, memMB float64) {
	raw, err := os.ReadFile(statusPath)
	if err != nil {
		return "", 0
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "Uid:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				uid = fields[1]
			}
		} else if strings.HasPrefix(line, "VmRSS:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				if kb, err := strconv.ParseFloat(fields[1], 64); err == nil {
					memMB = float64(int((kb/1024.0)*10)) / 10.0
				}
			}
		}
	}
	return uid, memMB
}

func splitShellTokens(input string) []string {
	var tokens []string
	var cur strings.Builder
	var quote rune
	escaped := false
	inToken := false

	for _, r := range input {
		if escaped {
			cur.WriteRune(r)
			escaped = false
			inToken = true
			continue
		}
		if r == '\\' && quote != '\'' {
			escaped = true
			inToken = true
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
			inToken = true
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			inToken = true
			continue
		}
		if r == ' ' || r == '\t' || r == '\n' {
			if inToken {
				tokens = append(tokens, cur.String())
				cur.Reset()
				inToken = false
			}
			continue
		}
		cur.WriteRune(r)
		inToken = true
	}
	if inToken {
		tokens = append(tokens, cur.String())
	}
	return tokens
}

func resolveRelativePath(target, workDir string) string {
	clean := strings.TrimSpace(target)
	if clean == "" {
		return ""
	}
	if filepath.IsAbs(clean) || workDir == "" || strings.HasPrefix(clean, "$") {
		return filepath.Clean(clean)
	}
	return filepath.Clean(filepath.Join(workDir, clean))
}

func sanitizeDiscoveredJavaAppName(raw string) string {
	cleaned := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '-'
	}, strings.TrimSpace(raw))
	cleaned = strings.Trim(cleaned, ".-_")
	if cleaned == "" {
		return "java-app"
	}
	// Ensure first char is alphanumeric to satisfy javaAppNameRe
	for len(cleaned) > 0 && !((cleaned[0] >= 'a' && cleaned[0] <= 'z') || (cleaned[0] >= 'A' && cleaned[0] <= 'Z') || (cleaned[0] >= '0' && cleaned[0] <= '9')) {
		cleaned = cleaned[1:]
	}
	if cleaned == "" {
		return "java-app"
	}
	if len(cleaned) > 64 {
		cleaned = cleaned[:64]
	}
	return cleaned
}

func findRunningJavaPIDBySignature(procRoot, pkgPath, workDir, customCmd string) int {
	if strings.TrimSpace(pkgPath) == "" && strings.TrimSpace(customCmd) == "" {
		return 0
	}
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return 0
	}
	cleanPkg := ""
	if pkgPath != "" {
		cleanPkg = filepath.Clean(pkgPath)
	}
	pkgBase := ""
	if pkgPath != "" {
		pkgBase = filepath.Base(pkgPath)
	}
	cleanWork := ""
	if workDir != "" {
		cleanWork = filepath.Clean(workDir)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, convErr := strconv.Atoi(entry.Name())
		if convErr != nil || pid <= 0 {
			continue
		}
		pidDir := filepath.Join(procRoot, entry.Name())
		rawCmd, err := os.ReadFile(filepath.Join(pidDir, "cmdline"))
		if err != nil || len(rawCmd) == 0 {
			continue
		}
		cmdStr := strings.ReplaceAll(string(rawCmd), "\x00", " ")
		if !strings.Contains(strings.ToLower(cmdStr), "java") && !strings.Contains(cmdStr, ".jar") && !strings.Contains(cmdStr, ".war") {
			continue
		}
		if cleanPkg != "" && strings.Contains(cmdStr, cleanPkg) {
			return pid
		}
		if pkgBase != "" && strings.Contains(cmdStr, pkgBase) {
			if cwd, _ := os.Readlink(filepath.Join(pidDir, "cwd")); cleanWork == "" || filepath.Clean(cwd) == cleanWork {
				return pid
			}
		}
		if customCmd != "" && strings.Contains(cmdStr, strings.TrimSpace(customCmd)) {
			return pid
		}
	}
	return 0
}
