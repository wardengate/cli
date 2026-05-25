package cmd

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/wardengate/cli/internal/api"
)

var (
	listSearch string
	listLimit  int
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List assets you can access",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := loadConfig()
		if err != nil {
			die(err)
		}
		client, err := sessionClient(cfg)
		if err != nil {
			die(err)
		}
		resp, err := client.ListAssets(api.AssetQuery{
			Search: listSearch,
			Limit:  listLimit,
		})
		if err != nil {
			die(err)
		}
		if len(resp.Results) == 0 {
			fmt.Println("No assets found.")
			return
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tADDRESS\tPROTOCOLS\tID")
		for _, asset := range resp.Results {
			protocols := formatProtocols(asset.PermedProtocols)
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", asset.Name, asset.Address, protocols, asset.ID)
		}
		w.Flush()
		if resp.Count > len(resp.Results) {
			fmt.Printf("\nShowing %d of %d assets. Use --limit to see more.\n", len(resp.Results), resp.Count)
		}
	},
}

func formatProtocols(protocols []api.PermedProtocol) string {
	names := make([]string, 0, len(protocols))
	for _, p := range protocols {
		names = append(names, p.Name)
	}
	return strings.Join(names, ",")
}

func init() {
	listCmd.Flags().StringVarP(&listSearch, "search", "s", "", "filter assets by name")
	listCmd.Flags().IntVarP(&listLimit, "limit", "n", 50, "max assets to list")
}
