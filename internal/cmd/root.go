package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/wardengate/cli/internal/api"
	"github.com/wardengate/cli/internal/config"
)

var (
	cfgFile  string
	flagSite string
	Version  = "dev"
)

var rootCmd = &cobra.Command{
	Use:   "wg",
	Short: "WardenGate CLI — connect to JumpServer assets from the terminal",
	Long: `wg is a command-line client for WardenGate / JumpServer.

Authenticate once, list your assets, and launch SSH sessions the same way
the desktop app does — via connection tokens and your configured terminal.`,
	Version: Version,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(func() {})
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: ~/.config/wardengate/config.yaml)")
	rootCmd.PersistentFlags().StringVar(&flagSite, "site", "", "JumpServer site URL (overrides config)")

	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(connectCmd)
}

func loadConfig() (*config.File, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	if flagSite != "" {
		cfg.Site = flagSite
	}
	return cfg, nil
}

func sessionClient(cfg *config.File) (*api.Client, error) {
	if err := cfg.RequireSession(); err != nil {
		return nil, err
	}
	if cfg.IsExpired() && cfg.RefreshToken != "" && cfg.ClientID != "" {
		tokens, err := api.RefreshOAuth(cfg.Site, cfg.ClientID, cfg.RefreshToken, cfg.Insecure)
		if err != nil {
			return nil, fmt.Errorf("refresh token: %w", err)
		}
		cfg.Token = tokens.AccessToken
		cfg.RefreshToken = tokens.RefreshToken
		if tokens.ExpiresIn > 0 {
			cfg.ExpiresAt = time.Now().Unix() + tokens.ExpiresIn
		}
		if err := config.Save(cfg); err != nil {
			return nil, err
		}
	}
	return api.New(cfg.Site, cfg.Token, cfg.OrgID, cfg.Insecure), nil
}

func die(err error) {
	fmt.Fprintln(os.Stderr, "Error:", err)
	os.Exit(1)
}
