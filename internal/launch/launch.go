package launch

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type payload struct {
	Protocol string `json:"protocol"`
	Name     string `json:"name"`
	Endpoint struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	} `json:"endpoint"`
	Token struct {
		ID    string `json:"id"`
		Value string `json:"value"`
	} `json:"token"`
}

// Run opens a connection using the jms:// URL returned by JumpServer.
func Run(jmsURL, launcher string) error {
	jmsURL = strings.TrimSpace(jmsURL)
	if !strings.HasPrefix(jmsURL, "jms://") {
		return fmt.Errorf("invalid jms URL")
	}

	if launcher == "" {
		launcher = os.Getenv("WG_LAUNCHER")
	}
	if launcher != "" {
		return runCommand(launcher, jmsURL)
	}

	if err := tryJumpServerClient(jmsURL); err == nil {
		return nil
	}

	p, err := decode(jmsURL)
	if err != nil {
		return err
	}
	return launchDirect(p)
}

func tryJumpServerClient(jmsURL string) error {
	candidates := jumpServerClientPaths()
	for _, path := range candidates {
		if _, err := os.Stat(path); err != nil {
			continue
		}
		return runCommand(path, jmsURL)
	}
	return fmt.Errorf("JumpServerClient not found")
}

func jumpServerClientPaths() []string {
	name := "JumpServerClient"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	paths := []string{}
	if p, err := exec.LookPath(name); err == nil {
		paths = append(paths, p)
	}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, "AppData", "Local", "Programs", "WardenGate", "resources", "bin", "windows", name))
	}
	return paths
}

func decode(jmsURL string) (*payload, error) {
	raw := strings.TrimPrefix(jmsURL, "jms://")
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, fmt.Errorf("decode jms payload: %w", err)
	}
	var p payload
	if err := json.Unmarshal(decoded, &p); err != nil {
		return nil, fmt.Errorf("parse jms payload: %w", err)
	}
	return &p, nil
}

func launchDirect(p *payload) error {
	user := "JMS-" + p.Token.ID
	host := p.Endpoint.Host
	port := p.Endpoint.Port
	pass := p.Token.Value

	switch runtime.GOOS {
	case "windows":
		putty, err := exec.LookPath("putty.exe")
		if err != nil {
			putty = "putty.exe"
		}
		args := []string{
			"-ssh", fmt.Sprintf("%s@%s", user, host),
			"-P", fmt.Sprintf("%d", port),
			"-pw", pass,
		}
		cmd := exec.Command(putty, args...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Start()
	default:
		fmt.Printf("Connect manually:\n  ssh %s@%s -p %d\n  password: %s\n", user, host, port, pass)
		fmt.Println("\nInstall the WardenGate desktop client or set WG_LAUNCHER to JumpServerClient for automatic terminal launch.")
		return nil
	}
}

func runCommand(bin string, jmsURL string) error {
	parts := strings.Fields(bin)
	if len(parts) == 0 {
		return fmt.Errorf("empty launcher path")
	}
	args := append(parts[1:], jmsURL)
	cmd := exec.Command(parts[0], args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("launch %s: %w", parts[0], err)
	}
	return nil
}
