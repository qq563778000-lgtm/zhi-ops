package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/nodeconfig"
	"github.com/spf13/cobra"
)

var (
	nodePort    uint
	nodeToken   string
	nodeBaseDir string
	nodeVersion string
	nodeCert    string
	nodeKey     string
	nodeCA      string
)

var nodeCmd = &cobra.Command{
	Use:   "node",
	Short: "Manage remote node TLS/Token agent mode",
}

var nodeEnableCmd = &cobra.Command{
	Use:   "enable",
	Short: "Enable remote node HTTPS + Token mode for this zhiops-agent",
	RunE: func(cmd *cobra.Command, args []string) error {
		token := strings.TrimSpace(nodeToken)
		if token == "" {
			if existing, err := nodeconfig.LoadToken(); err == nil && existing != "" {
				token = existing
			} else {
				var gErr error
				token, gErr = nodeconfig.GenerateToken()
				if gErr != nil {
					return gErr
				}
			}
		}
		if err := nodeconfig.SaveToken(token); err != nil {
			return err
		}

		certPath := nodeconfig.DefaultServerCert
		keyPath := nodeconfig.DefaultServerKey
		if nodeCert != "" && nodeKey != "" {
			certBytes, err := os.ReadFile(nodeCert)
			if err != nil {
				return fmt.Errorf("read cert file %s: %w", nodeCert, err)
			}
			keyBytes, err := os.ReadFile(nodeKey)
			if err != nil {
				return fmt.Errorf("read key file %s: %w", nodeKey, err)
			}
			if err := os.MkdirAll(nodeconfig.DefaultTLSDir, 0o700); err != nil {
				return err
			}
			if err := os.WriteFile(certPath, certBytes, 0o600); err != nil {
				return err
			}
			if err := os.WriteFile(keyPath, keyBytes, 0o600); err != nil {
				return err
			}
		}
		if nodeCA != "" {
			caBytes, err := os.ReadFile(nodeCA)
			if err != nil {
				return fmt.Errorf("read ca cert file %s: %w", nodeCA, err)
			}
			if err := os.MkdirAll(nodeconfig.DefaultTLSDir, 0o700); err != nil {
				return err
			}
			if err := os.WriteFile(nodeconfig.DefaultCACert, caBytes, 0o600); err != nil {
				return err
			}
		}

		_, _, fp, err := nodeconfig.EnsureTLSFiles(certPath, keyPath)
		if err != nil {
			return err
		}

		cfg := &nodeconfig.NodeConfig{
			Scope:       "node",
			Port:        nodePort,
			BaseDir:     nodeBaseDir,
			Version:     strings.TrimSpace(nodeVersion),
			TLSCertPath: certPath,
			TLSKeyPath:  keyPath,
		}
		if nodeCA != "" {
			cfg.CACertPath = nodeconfig.DefaultCACert
		}
		if err := nodeconfig.Save(cfg); err != nil {
			return err
		}

		fmt.Printf("Node mode enabled.\n")
		fmt.Printf("Listen Port:     %d\n", cfg.Port)
		fmt.Printf("Node Token:      %s\n", token)
		fmt.Printf("TLS Fingerprint: %s\n", fp)
		if cfg.CACertPath != "" {
			fmt.Printf("mTLS CA Cert:    %s\n", cfg.CACertPath)
		}
		return nil
	},
}

var nodeStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Print current node mode, token and TLS fingerprint",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := nodeconfig.Load()
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Println("Scope: master (local unix socket)")
				return nil
			}
			return err
		}
		tok, _ := nodeconfig.LoadToken()
		certPath := cfg.TLSCertPath
		if certPath == "" {
			certPath = nodeconfig.DefaultServerCert
		}
		fp := ""
		if certData, rErr := os.ReadFile(certPath); rErr == nil {
			fp, _ = nodeconfig.CertFingerprint(certData)
		}
		caConfigured := false
		if cfg.CACertPath != "" {
			if _, sErr := os.Stat(cfg.CACertPath); sErr == nil {
				caConfigured = true
			}
		} else if _, sErr := os.Stat(nodeconfig.DefaultCACert); sErr == nil {
			caConfigured = true
		}

		fmt.Printf("Scope:           %s\n", cfg.Scope)
		fmt.Printf("Listen Port:     %d\n", cfg.Port)
		fmt.Printf("Base Dir:        %s\n", cfg.BaseDir)
		fmt.Printf("Node Token:      %s\n", tok)
		fmt.Printf("TLS Fingerprint: %s\n", fp)
		fmt.Printf("mTLS Required:   %v\n", caConfigured)
		return nil
	},
}

var nodeRotateTokenCmd = &cobra.Command{
	Use:   "rotate-token",
	Short: "Rotate node access token",
	RunE: func(cmd *cobra.Command, args []string) error {
		token := strings.TrimSpace(nodeToken)
		if token == "" {
			var err error
			token, err = nodeconfig.GenerateToken()
			if err != nil {
				return err
			}
		}
		if err := nodeconfig.SaveToken(token); err != nil {
			return err
		}
		fmt.Printf("New Node Token: %s\n", token)
		return nil
	},
}

var nodeDisableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable remote node mode and revert to local master unix socket",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := nodeconfig.Disable(); err != nil {
			return err
		}
		fmt.Println("Node mode disabled (reverted to local unix socket mode).")
		return nil
	},
}

func init() {
	nodeEnableCmd.Flags().UintVar(&nodePort, "port", nodeconfig.DefaultAgentPort, "HTTPS listen port")
	nodeEnableCmd.Flags().StringVar(&nodeToken, "token", "", "Access token (auto-generated if empty)")
	nodeEnableCmd.Flags().StringVar(&nodeBaseDir, "base-dir", nodeconfig.DefaultInstallBase, "Base install directory")
	nodeEnableCmd.Flags().StringVar(&nodeVersion, "version", "", "Override agent version string")
	nodeEnableCmd.Flags().StringVar(&nodeCert, "cert", "", "Path to custom server TLS certificate PEM")
	nodeEnableCmd.Flags().StringVar(&nodeKey, "key", "", "Path to custom server TLS private key PEM")
	nodeEnableCmd.Flags().StringVar(&nodeCA, "ca", "", "Path to optional mTLS client CA certificate PEM")

	nodeRotateTokenCmd.Flags().StringVar(&nodeToken, "token", "", "Explicit new token (auto-generated if empty)")

	nodeCmd.AddCommand(nodeEnableCmd, nodeStatusCmd, nodeRotateTokenCmd, nodeDisableCmd)
	RootCmd.AddCommand(nodeCmd)
}
