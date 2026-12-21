package upgrade

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/core/utils/common"
	"golang.org/x/net/proxy"
)

const (
	DefaultGitHubAPIBaseURL = "https://api.github.com/repos/qq563778000-lgtm/zhi-ops"
	ChannelStable           = "stable"
	ChannelEdge             = "edge"
	EdgeTag                 = "edge"
)

type GitHubRelease struct {
	TagName     string        `json:"tag_name"`
	Name        string        `json:"name"`
	Body        string        `json:"body"`
	Draft       bool          `json:"draft"`
	Prerelease  bool          `json:"prerelease"`
	PublishedAt string        `json:"published_at"`
	UpdatedAt   string        `json:"updated_at"`
	Assets      []GitHubAsset `json:"assets"`
}

type GitHubAsset struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	Digest             string `json:"digest"`
	BrowserDownloadURL string `json:"browser_download_url"`
	UpdatedAt          string `json:"updated_at"`
}

var (
	sha256HexRe = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
	validTagRe  = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+([+-][0-9A-Za-z.-]+)?$`)
)

func GitHubAPIBaseURL() string {
	if custom := strings.TrimSpace(os.Getenv("ZHIOPS_GITHUB_API_URL")); custom != "" {
		return strings.TrimRight(custom, "/")
	}
	return DefaultGitHubAPIBaseURL
}

func NormalizeChannel(channel string) string {
	if strings.EqualFold(strings.TrimSpace(channel), ChannelEdge) {
		return ChannelEdge
	}
	return ChannelStable
}

func SanitizeTag(tag string) (string, error) {
	trimmed := strings.TrimSpace(tag)
	if strings.EqualFold(trimmed, EdgeTag) {
		return EdgeTag, nil
	}
	if !validTagRe.MatchString(trimmed) {
		return "", fmt.Errorf("invalid release version tag: %q", tag)
	}
	return trimmed, nil
}

func AssetNameFor(version, arch string) string {
	return fmt.Sprintf("zhiops-%s-linux-%s.tar.gz", version, arch)
}

func ChecksumAssetNameFor(version, arch string) string {
	return AssetNameFor(version, arch) + ".sha256"
}

func ReleaseDownloadURL(repoBase, version, assetName string) string {
	base := strings.TrimRight(strings.TrimSpace(repoBase), "/")
	return fmt.Sprintf("%s/%s/%s", base, url.PathEscape(version), url.PathEscape(assetName))
}

func NormalizeAssetDigest(digest string) string {
	trimmed := strings.TrimSpace(digest)
	trimmed = strings.TrimPrefix(strings.ToLower(trimmed), "sha256:")
	if sha256HexRe.MatchString(trimmed) {
		return trimmed
	}
	return ""
}

func ParseChecksumFile(content, expectedAssetName string) (string, error) {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	var fallback string
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		hash := strings.ToLower(strings.TrimSpace(fields[0]))
		if !sha256HexRe.MatchString(hash) {
			continue
		}
		if len(fields) == 1 {
			if fallback == "" {
				fallback = hash
			}
			continue
		}
		name := strings.TrimPrefix(fields[1], "*")
		name = path.Base(strings.ReplaceAll(name, "\\", "/"))
		if expectedAssetName == "" || name == expectedAssetName {
			return hash, nil
		}
		if fallback == "" {
			fallback = hash
		}
	}
	if expectedAssetName != "" {
		return "", fmt.Errorf("sha256 checksum for %s not found", expectedAssetName)
	}
	if fallback != "" {
		return fallback, nil
	}
	return "", errors.New("no valid sha256 checksum found")
}

func VerifyFileSHA256(filePath, expectedHex string) (string, error) {
	expected := strings.ToLower(strings.TrimSpace(expectedHex))
	if !sha256HexRe.MatchString(expected) {
		return "", fmt.Errorf("invalid expected sha256: %q", expectedHex)
	}
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	actual := hex.EncodeToString(h.Sum(nil))
	if actual != expected {
		return actual, fmt.Errorf("sha256 mismatch: expected %s, got %s", expected, actual)
	}
	return actual, nil
}

// EvaluateUpdate determines whether a target release represents a version upgrade
// or a same-version build refresh compared to the locally installed version/sha256.
func EvaluateUpdate(currentVersion, currentSha256, targetTag, targetSha256 string) (bool, string) {
	curVer := strings.TrimSpace(currentVersion)
	tgtVer := strings.TrimSpace(targetTag)
	if tgtVer == "" {
		return false, ""
	}
	if curVer == "" {
		return true, "version"
	}
	curHash := strings.ToLower(strings.TrimSpace(currentSha256))
	tgtHash := strings.ToLower(strings.TrimSpace(targetSha256))

	if strings.EqualFold(tgtVer, EdgeTag) {
		if !strings.EqualFold(curVer, EdgeTag) {
			return true, "version"
		}
		if tgtHash == "" {
			return false, ""
		}
		if curHash == "" || curHash != tgtHash {
			return true, "build"
		}
		return false, ""
	}
	if strings.EqualFold(curVer, EdgeTag) {
		return true, "version"
	}

	if common.ComparePanelVersion(tgtVer, curVer) {
		return true, "version"
	}
	if common.ComparePanelVersion(curVer, tgtVer) {
		return false, ""
	}
	// Equal versions: compare SHA256 build fingerprints.
	if tgtHash == "" {
		return false, ""
	}
	if curHash == "" || curHash != tgtHash {
		return true, "build"
	}
	return false, ""
}

// ValidateArchive inspects a release tar.gz package for path traversal,
// required files, and matching Linux ELF architecture.
func ValidateArchive(tarGzPath, targetArch string, requireCore bool) error {
	f, err := os.Open(tarGzPath)
	if err != nil {
		return err
	}
	defer f.Close()

	gzr, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("invalid gzip archive: %w", err)
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	var (
		hasCore       bool
		hasAgent      bool
		hasCtl        bool
		hasLang       bool
		hasInitscript bool
		rootPrefix    string
		coreChecked   bool
		agentChecked  bool
	)

	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("invalid tar archive: %w", err)
		}
		if err := validateTarEntryName(hdr.Name); err != nil {
			return err
		}
		if hdr.Typeflag == tar.TypeSymlink || hdr.Typeflag == tar.TypeLink {
			if err := validateTarLinkTarget(hdr.Name, hdr.Linkname); err != nil {
				return err
			}
		}

		clean := strings.TrimPrefix(path.Clean(strings.ReplaceAll(hdr.Name, "\\", "/")), "./")
		if clean == "." || clean == "" {
			continue
		}
		parts := strings.SplitN(clean, "/", 2)
		if rootPrefix == "" && len(parts) == 2 {
			rootPrefix = parts[0]
		}
		rel := clean
		if rootPrefix != "" && strings.HasPrefix(clean, rootPrefix+"/") {
			rel = strings.TrimPrefix(clean, rootPrefix+"/")
		}

		switch {
		case rel == "zhiops-core":
			hasCore = true
			if targetArch != "" && hdr.Typeflag == tar.TypeReg {
				if err := checkELFArch(tr, targetArch); err != nil {
					return fmt.Errorf("zhiops-core arch check failed: %w", err)
				}
				coreChecked = true
			}
		case rel == "zhiops-agent":
			hasAgent = true
			if targetArch != "" && hdr.Typeflag == tar.TypeReg {
				if err := checkELFArch(tr, targetArch); err != nil {
					return fmt.Errorf("zhiops-agent arch check failed: %w", err)
				}
				agentChecked = true
			}
		case rel == "zhictl":
			hasCtl = true
		case rel == "lang" || strings.HasPrefix(rel, "lang/"):
			hasLang = true
		case rel == "initscript" || strings.HasPrefix(rel, "initscript/"):
			hasInitscript = true
		}
	}

	if !hasAgent {
		return errors.New("release archive missing zhiops-agent")
	}
	if requireCore && !hasCore {
		return errors.New("release archive missing zhiops-core")
	}
	if !hasCtl {
		return errors.New("release archive missing zhictl")
	}
	if !hasLang {
		return errors.New("release archive missing lang directory")
	}
	if !hasInitscript {
		return errors.New("release archive missing initscript directory")
	}
	if targetArch != "" && !agentChecked {
		return errors.New("release archive zhiops-agent is not a regular binary file")
	}
	if requireCore && targetArch != "" && !coreChecked {
		return errors.New("release archive zhiops-core is not a regular binary file")
	}
	return nil
}

func validateTarEntryName(name string) error {
	norm := strings.ReplaceAll(name, "\\", "/")
	if strings.HasPrefix(norm, "/") {
		return fmt.Errorf("archive contains absolute path: %s", name)
	}
	cleaned := path.Clean(norm)
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return fmt.Errorf("archive contains path traversal: %s", name)
	}
	for _, seg := range strings.Split(norm, "/") {
		if seg == ".." {
			return fmt.Errorf("archive contains path traversal: %s", name)
		}
	}
	return nil
}

func validateTarLinkTarget(name, linkname string) error {
	norm := strings.ReplaceAll(linkname, "\\", "/")
	if strings.HasPrefix(norm, "/") {
		return fmt.Errorf("archive symlink %s points to absolute path %s", name, linkname)
	}
	target := path.Clean(path.Join(path.Dir(strings.ReplaceAll(name, "\\", "/")), norm))
	if target == ".." || strings.HasPrefix(target, "../") {
		return fmt.Errorf("archive symlink %s escapes root: %s", name, linkname)
	}
	return nil
}

func checkELFArch(r io.Reader, targetArch string) error {
	var hdr [20]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return fmt.Errorf("unable to read ELF header: %w", err)
	}
	if string(hdr[0:4]) != "\x7fELF" {
		return errors.New("binary is not a valid Linux ELF executable")
	}
	var machine uint16
	switch hdr[5] {
	case 1: // little-endian
		machine = binary.LittleEndian.Uint16(hdr[18:20])
	case 2: // big-endian
		machine = binary.BigEndian.Uint16(hdr[18:20])
	default:
		return fmt.Errorf("unknown ELF endianness: %d", hdr[5])
	}
	switch targetArch {
	case "amd64":
		if machine != 0x3e {
			return fmt.Errorf("expected amd64 (EM_X86_64), got ELF machine 0x%x", machine)
		}
	case "arm64":
		if machine != 0xb7 {
			return fmt.Errorf("expected arm64 (EM_AARCH64), got ELF machine 0x%x", machine)
		}
	default:
		return fmt.Errorf("unsupported target architecture: %s", targetArch)
	}
	return nil
}

func NewHTTPClient(proxyType, proxyURLStr, proxyPort, proxyUser, proxyPass string, timeout time.Duration) (*http.Client, error) {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: false},
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       30 * time.Second,
	}

	pType := strings.ToLower(strings.TrimSpace(proxyType))
	pURL := strings.TrimSpace(proxyURLStr)
	pPort := strings.TrimSpace(proxyPort)
	if pType != "" && pType != "close" && pURL != "" && pPort != "" {
		hostPort := pURL
		if !strings.Contains(hostPort, "://") {
			hostPort = pType + "://" + hostPort
		}
		if pType == "http" || pType == "https" {
			parsed, err := url.Parse(fmt.Sprintf("%s:%s", strings.TrimRight(hostPort, "/"), pPort))
			if err != nil {
				return nil, fmt.Errorf("invalid proxy url: %w", err)
			}
			if proxyUser != "" {
				parsed.User = url.UserPassword(proxyUser, proxyPass)
			}
			transport.Proxy = http.ProxyURL(parsed)
		} else if pType == "socks5" {
			var auth *proxy.Auth
			if proxyUser != "" {
				auth = &proxy.Auth{User: proxyUser, Password: proxyPass}
			}
			addr := strings.TrimPrefix(strings.TrimPrefix(pURL, "socks5://"), "http://")
			addr = fmt.Sprintf("%s:%s", strings.TrimRight(addr, "/"), pPort)
			dialer, err := proxy.SOCKS5("tcp", addr, auth, proxy.Direct)
			if err != nil {
				return nil, fmt.Errorf("invalid socks5 proxy: %w", err)
			}
			transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
				return dialer.Dial(network, address)
			}
		}
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			if len(via) > 0 && via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
				return errors.New("refusing HTTPS redirect to an insecure scheme")
			}
			return nil
		},
	}, nil
}

func ParseReleaseNotesCounts(body string) (newCount, optCount, fixCount int) {
	section := ""
	for _, raw := range strings.Split(body, "\n") {
		line := strings.TrimSpace(raw)
		lower := strings.ToLower(line)
		if strings.HasPrefix(line, "#") {
			switch {
			case strings.Contains(lower, "feat") || strings.Contains(line, "新增") || strings.Contains(line, "功能"):
				section = "new"
			case strings.Contains(lower, "perf") || strings.Contains(lower, "optim") || strings.Contains(line, "优化") || strings.Contains(line, "改进"):
				section = "opt"
			case strings.Contains(lower, "fix") || strings.Contains(line, "修复") || strings.Contains(lower, "bug"):
				section = "fix"
			default:
				section = ""
			}
			continue
		}
		if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			switch section {
			case "new":
				newCount++
			case "opt":
				optCount++
			case "fix":
				fixCount++
			}
		}
	}
	return newCount, optCount, fixCount
}

func FindAsset(release *GitHubRelease, name string) *GitHubAsset {
	if release == nil {
		return nil
	}
	for i := range release.Assets {
		if release.Assets[i].Name == name {
			return &release.Assets[i]
		}
	}
	return nil
}

func FindBackupRoot(installDir string, name string) string {
	return filepath.Join(UpgradeTmpDir(installDir), name)
}
