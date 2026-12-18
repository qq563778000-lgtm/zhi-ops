package nodetls

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

type VerifyMode string

const (
	ModeFingerprint VerifyMode = "fingerprint"
	ModeCA          VerifyMode = "ca"
	ModeSkip        VerifyMode = "skip"
)

type Config struct {
	Mode        VerifyMode
	Fingerprint string
	CACertPEM   string
	ClientCert  string
	ClientKey   string
}

func NormalizeFingerprint(fp string) string {
	cleaned := strings.TrimSpace(fp)
	cleaned = strings.TrimPrefix(strings.ToLower(cleaned), "sha256:")
	cleaned = strings.ReplaceAll(cleaned, ":", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	return strings.ToUpper(cleaned)
}

func FingerprintDER(rawCert []byte) string {
	sum := sha256.Sum256(rawCert)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func BuildTLSConfig(cfg Config) (*tls.Config, error) {
	mode := cfg.Mode
	if mode == "" {
		mode = ModeFingerprint
	}

	tlsCfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	if strings.TrimSpace(cfg.ClientCert) != "" && strings.TrimSpace(cfg.ClientKey) != "" {
		pair, err := tls.X509KeyPair([]byte(cfg.ClientCert), []byte(cfg.ClientKey))
		if err != nil {
			return nil, fmt.Errorf("invalid client certificate or key: %w", err)
		}
		tlsCfg.Certificates = []tls.Certificate{pair}
	}

	switch mode {
	case ModeCA:
		if strings.TrimSpace(cfg.CACertPEM) == "" {
			return nil, errors.New("CA certificate is required in ca verification mode")
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM([]byte(cfg.CACertPEM)) {
			return nil, errors.New("failed to parse CA certificate PEM")
		}
		tlsCfg.RootCAs = pool
		tlsCfg.InsecureSkipVerify = false
	case ModeFingerprint:
		expectedFP := NormalizeFingerprint(cfg.Fingerprint)
		tlsCfg.InsecureSkipVerify = true
		if expectedFP != "" {
			tlsCfg.VerifyPeerCertificate = func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
				if len(rawCerts) == 0 {
					return errors.New("remote node presented no TLS certificate")
				}
				actualFP := FingerprintDER(rawCerts[0])
				if actualFP != expectedFP {
					return fmt.Errorf("TLS certificate fingerprint mismatch: got %s, want %s", actualFP, expectedFP)
				}
				return nil
			}
		}
	case ModeSkip:
		tlsCfg.InsecureSkipVerify = true
	default:
		return nil, fmt.Errorf("unsupported TLS verification mode: %s", mode)
	}

	return tlsCfg, nil
}

func BuildHTTPTransport(cfg Config, responseHeaderTimeout time.Duration) (*http.Transport, error) {
	tlsCfg, err := BuildTLSConfig(cfg)
	if err != nil {
		return nil, err
	}
	if responseHeaderTimeout <= 0 {
		responseHeaderTimeout = 30 * time.Second
	}
	return &http.Transport{
		TLSClientConfig:   tlsCfg,
		ForceAttemptHTTP2: false,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          32,
		MaxIdleConnsPerHost:   16,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: responseHeaderTimeout,
		IdleConnTimeout:       60 * time.Second,
	}, nil
}
