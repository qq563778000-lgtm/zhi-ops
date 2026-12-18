package nodeconfig

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	DefaultConfigDir   = "/etc/zhiops"
	DefaultConfigPath  = "/etc/zhiops/node.json"
	DefaultTokenPath   = "/etc/zhiops/.nodeProxyID"
	DefaultTLSDir      = "/etc/zhiops/tls"
	DefaultServerCert  = "/etc/zhiops/tls/server.crt"
	DefaultServerKey   = "/etc/zhiops/tls/server.key"
	DefaultCACert      = "/etc/zhiops/tls/ca.crt"
	DefaultAgentPort   = uint(9999)
	DefaultInstallBase = "/opt"
)

type NodeConfig struct {
	Scope       string `json:"scope"`
	Port        uint   `json:"port"`
	BaseDir     string `json:"baseDir"`
	Version     string `json:"version,omitempty"`
	TLSCertPath string `json:"tlsCertPath,omitempty"`
	TLSKeyPath  string `json:"tlsKeyPath,omitempty"`
	CACertPath  string `json:"caCertPath,omitempty"`
}

func Load() (*NodeConfig, error) {
	return LoadFromPath(DefaultConfigPath)
}

func LoadFromPath(cfgPath string) (*NodeConfig, error) {
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, err
	}
	var cfg NodeConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse node config %s: %w", cfgPath, err)
	}
	if cfg.Port == 0 {
		cfg.Port = DefaultAgentPort
	}
	if strings.TrimSpace(cfg.BaseDir) == "" {
		cfg.BaseDir = DefaultInstallBase
	}
	return &cfg, nil
}

func Save(cfg *NodeConfig) error {
	return SaveToPath(DefaultConfigPath, cfg)
}

func SaveToPath(cfgPath string, cfg *NodeConfig) error {
	if cfg == nil {
		return errors.New("node config is nil")
	}
	if cfg.Port == 0 {
		cfg.Port = DefaultAgentPort
	}
	if strings.TrimSpace(cfg.BaseDir) == "" {
		cfg.BaseDir = DefaultInstallBase
	}
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cfgPath, append(data, '\n'), 0o600)
}

func Disable() error {
	if err := os.Remove(DefaultConfigPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func LoadToken() (string, error) {
	return LoadTokenFromPath(DefaultTokenPath)
}

func LoadTokenFromPath(tokenPath string) (string, error) {
	data, err := os.ReadFile(tokenPath)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func SaveToken(token string) error {
	return SaveTokenToPath(DefaultTokenPath, token)
}

func SaveTokenToPath(tokenPath, token string) error {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return errors.New("node token cannot be empty")
	}
	if err := os.MkdirAll(filepath.Dir(tokenPath), 0o700); err != nil {
		return err
	}
	return os.WriteFile(tokenPath, []byte(trimmed+"\n"), 0o600)
}

func GenerateToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func GenerateSelfSignedCert(extraHosts ...string) (certPEM, keyPEM []byte, fingerprint string, err error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, "", err
	}
	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return nil, nil, "", err
	}

	dnsSet := map[string]struct{}{"localhost": {}}
	ipSet := map[string]net.IP{
		"127.0.0.1": net.ParseIP("127.0.0.1"),
		"::1":       net.ParseIP("::1"),
	}
	if hostname, hErr := os.Hostname(); hErr == nil && strings.TrimSpace(hostname) != "" {
		dnsSet[strings.TrimSpace(hostname)] = struct{}{}
	}
	if addrs, aErr := net.InterfaceAddrs(); aErr == nil {
		for _, addr := range addrs {
			if ipNet, ok := addr.(*net.IPNet); ok && ipNet.IP != nil && !ipNet.IP.IsLinkLocalUnicast() {
				ipSet[ipNet.IP.String()] = ipNet.IP
			}
		}
	}
	for _, host := range extraHosts {
		h := strings.TrimSpace(host)
		if h == "" {
			continue
		}
		if ip := net.ParseIP(h); ip != nil {
			ipSet[ip.String()] = ip
		} else {
			dnsSet[h] = struct{}{}
		}
	}

	dnsNames := make([]string, 0, len(dnsSet))
	for name := range dnsSet {
		dnsNames = append(dnsNames, name)
	}
	ipAddrs := make([]net.IP, 0, len(ipSet))
	for _, ip := range ipSet {
		ipAddrs = append(ipAddrs, ip)
	}

	now := time.Now()
	tmpl := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"ZhiOps Agent"},
			CommonName:   "zhiops-agent",
		},
		NotBefore:             now.Add(-1 * time.Hour),
		NotAfter:              now.Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              dnsNames,
		IPAddresses:           ipAddrs,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv)
	if err != nil {
		return nil, nil, "", err
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})

	keyBytes, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		return nil, nil, "", err
	}
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyBytes})

	sum := sha256.Sum256(derBytes)
	fingerprint = strings.ToUpper(hex.EncodeToString(sum[:]))
	return certPEM, keyPEM, fingerprint, nil
}

func EnsureTLSFiles(certPath, keyPath string) (certPEM, keyPEM []byte, fingerprint string, err error) {
	if certPath == "" {
		certPath = DefaultServerCert
	}
	if keyPath == "" {
		keyPath = DefaultServerKey
	}
	cData, cErr := os.ReadFile(certPath)
	kData, kErr := os.ReadFile(keyPath)
	if cErr == nil && kErr == nil && len(cData) > 0 && len(kData) > 0 {
		fp, fpErr := CertFingerprint(cData)
		if fpErr == nil {
			return cData, kData, fp, nil
		}
	}
	certPEM, keyPEM, fingerprint, err = GenerateSelfSignedCert()
	if err != nil {
		return nil, nil, "", err
	}
	if err := os.MkdirAll(filepath.Dir(certPath), 0o700); err != nil {
		return nil, nil, "", err
	}
	if err := os.MkdirAll(filepath.Dir(keyPath), 0o700); err != nil {
		return nil, nil, "", err
	}
	if err := os.WriteFile(certPath, certPEM, 0o600); err != nil {
		return nil, nil, "", err
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		return nil, nil, "", err
	}
	return certPEM, keyPEM, fingerprint, nil
}

func CertFingerprint(certPEM []byte) (string, error) {
	block, _ := pem.Decode(certPEM)
	if block == nil {
		return "", errors.New("invalid certificate PEM")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(cert.Raw)
	return strings.ToUpper(hex.EncodeToString(sum[:])), nil
}

func NormalizeFingerprint(fp string) string {
	cleaned := strings.TrimSpace(fp)
	cleaned = strings.TrimPrefix(strings.ToLower(cleaned), "sha256:")
	cleaned = strings.ReplaceAll(cleaned, ":", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	return strings.ToUpper(cleaned)
}
