package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/wardengate/cli/internal/api"
	"github.com/wardengate/cli/internal/launch"
)

var (
	connectAccount  string
	connectProtocol string
	connectLauncher string
	connectDryRun   bool
)

var connectCmd = &cobra.Command{
	Use:   "connect [asset]",
	Short: "Open a connection to an asset",
	Long: `Request a connection token and launch your terminal client.

The asset argument can be an asset ID or name (partial name search is supported).

Examples:
  wg connect prod-web-01
  wg connect prod-web-01 --account root --protocol ssh
  wg connect --launcher "C:\Program Files\WardenGate\JumpServerClient.exe" my-server`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := loadConfig()
		if err != nil {
			die(err)
		}
		client, err := sessionClient(cfg)
		if err != nil {
			die(err)
		}

		asset, err := client.ResolveAsset(args[0])
		if err != nil {
			die(err)
		}
		if _, err := asset.PickProtocol(connectProtocol); err != nil {
			die(err)
		}
		account, err := asset.PickAccount(connectAccount)
		if err != nil {
			die(err)
		}

		jmsURL, err := client.ConnectAsset(asset.ID, account.ID, connectProtocol, "")
		if err != nil {
			die(err)
		}

		launcher := connectLauncher
		if launcher == "" {
			launcher = cfg.Launcher
		}

		if connectDryRun {
			fmt.Println(jmsURL)
			return
		}

		label := accountLabel(account)
		fmt.Printf("Connecting to %s (%s) as %s...\n", asset.Name, connectProtocol, label)
		if err := launch.Run(jmsURL, launcher); err != nil {
			die(err)
		}
	},
}

func accountLabel(a *api.PermedAccount) string {
	if a.Username != "" {
		return a.Username
	}
	if a.Name != "" {
		return a.Name
	}
	return a.ID
}

func init() {
	connectCmd.Flags().StringVarP(&connectAccount, "account", "a", "", "account name, username, or id")
	connectCmd.Flags().StringVarP(&connectProtocol, "protocol", "p", "ssh", "protocol to use")
	connectCmd.Flags().StringVar(&connectLauncher, "launcher", "", "path to JumpServerClient or terminal launcher")
	connectCmd.Flags().BoolVar(&connectDryRun, "dry-run", false, "print jms:// URL without launching")
}
