package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/wardengate/cli/internal/config"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Clear saved credentials",
	Run: func(cmd *cobra.Command, args []string) {
		if err := config.Clear(); err != nil {
			die(err)
		}
		fmt.Println("Logged out.")
	},
}
