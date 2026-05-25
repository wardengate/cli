package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show login and session status",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := loadConfig()
		if err != nil {
			die(err)
		}
		if cfg.Token == "" {
			fmt.Println("Not logged in.")
			return
		}
		client, err := sessionClient(cfg)
		if err != nil {
			die(err)
		}
		profile, err := client.Profile()
		if err != nil {
			die(fmt.Errorf("session expired or invalid: %w", err))
		}
		org, err := client.CurrentOrg()
		if err != nil {
			die(err)
		}
		fmt.Printf("Site:         %s\n", cfg.Site)
		fmt.Printf("User:         %s (%s)\n", profile.Name, profile.Username)
		fmt.Printf("Organization: %s\n", org.Name)
		if cfg.Launcher != "" {
			fmt.Printf("Launcher:     %s\n", cfg.Launcher)
		}
	},
}
