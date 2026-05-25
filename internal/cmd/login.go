package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/wardengate/cli/internal/api"
	"github.com/wardengate/cli/internal/config"
	"golang.org/x/term"
)

var (
	loginSite     string
	loginUser     string
	loginPassword string
	loginInsecure bool
	loginSSO      bool
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in to a JumpServer site",
	Example: `  wg login --site https://jump.example.com
  wg login --site https://jump.example.com --username admin
  wg login --site https://jump.example.com --sso`,
	Run: func(cmd *cobra.Command, args []string) {
		site := strings.TrimRight(strings.TrimSpace(loginSite), "/")
		if site == "" {
			die(fmt.Errorf("--site is required"))
		}

		if loginSSO {
			runOAuthLogin(site)
			return
		}
		runPasswordLogin(site)
	},
}

func runPasswordLogin(site string) {
	username := loginUser
	if username == "" {
		fmt.Print("Username: ")
		username, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		username = strings.TrimSpace(username)
	}
	password := loginPassword
	if password == "" {
		fmt.Print("Password: ")
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			die(err)
		}
		password = string(b)
	}

	client := api.New(site, "", "", loginInsecure)
	auth, err := client.Login(username, password)
	if err != nil {
		die(err)
	}
	client.SetToken(auth.Token)

	profile, err := client.Profile()
	if err != nil {
		die(err)
	}
	org, err := client.CurrentOrg()
	if err != nil {
		die(err)
	}

	cfg := &config.File{
		Site:     site,
		Token:    auth.Token,
		Username: profile.Username,
		OrgID:    org.ID,
		OrgName:  org.Name,
		Insecure: loginInsecure,
	}
	saveSession(cfg, profile.Name, profile.Username, org.Name)
}

func runOAuthLogin(site string) {
	tokens, err := api.LoginOAuth(site, loginInsecure)
	if err != nil {
		die(err)
	}

	client := api.New(site, tokens.AccessToken, "", loginInsecure)
	profile, err := client.Profile()
	if err != nil {
		die(err)
	}
	org, err := client.CurrentOrg()
	if err != nil {
		die(err)
	}

	cfg := &config.File{
		Site:         site,
		Token:        tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ClientID:     tokens.ClientID,
		Username:     profile.Username,
		OrgID:        org.ID,
		OrgName:      org.Name,
		Insecure:     loginInsecure,
	}
	if tokens.ExpiresIn > 0 {
		cfg.ExpiresAt = time.Now().Unix() + tokens.ExpiresIn
	}
	saveSession(cfg, profile.Name, profile.Username, org.Name)
}

func saveSession(cfg *config.File, name, username, orgName string) {
	if err := config.Save(cfg); err != nil {
		die(err)
	}
	path, _ := config.Path()
	fmt.Printf("Logged in as %s (%s)\n", name, username)
	fmt.Printf("Organization: %s\n", orgName)
	fmt.Printf("Config saved to %s\n", path)
}

func init() {
	loginCmd.Flags().StringVar(&loginSite, "site", "", "JumpServer base URL")
	loginCmd.Flags().StringVar(&loginUser, "username", "", "username")
	loginCmd.Flags().StringVar(&loginPassword, "password", "", "password (prompted if omitted)")
	loginCmd.Flags().BoolVar(&loginInsecure, "insecure", false, "skip TLS certificate verification")
	loginCmd.Flags().BoolVar(&loginSSO, "sso", false, "log in via browser OAuth (PKCE)")
}
