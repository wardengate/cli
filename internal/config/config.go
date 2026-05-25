package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	dirName  = "wardengate"
	fileName = "config.yaml"
)

// File holds persisted CLI settings and credentials.
type File struct {
	Site         string `yaml:"site"`
	Token        string `yaml:"token"`
	RefreshToken string `yaml:"refresh_token,omitempty"`
	ExpiresAt    int64  `yaml:"expires_at,omitempty"`
	ClientID     string `yaml:"client_id,omitempty"`
	Username     string `yaml:"username"`
	OrgID        string `yaml:"org_id"`
	OrgName      string `yaml:"org_name"`
	Launcher     string `yaml:"launcher,omitempty"`
	Insecure     bool   `yaml:"insecure,omitempty"`
}

func (c *File) IsExpired() bool {
	if c.ExpiresAt == 0 {
		return false
	}
	return time.Now().Unix() >= c.ExpiresAt-60
}

func Path() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, fileName), nil
}

func configDir() (string, error) {
	var base string
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		base = xdg
	} else if home, err := os.UserHomeDir(); err == nil {
		if os.Getenv("APPDATA") != "" {
			base = os.Getenv("APPDATA")
		} else {
			base = filepath.Join(home, ".config")
		}
	} else {
		return "", err
	}
	return filepath.Join(base, dirName), nil
}

func Load() (*File, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &File{}, nil
		}
		return nil, err
	}
	var cfg File
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &cfg, nil
}

func Save(cfg *File) error {
	dir, err := configDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, fileName)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	return nil
}

func (c *File) RequireSession() error {
	if c.Site == "" {
		return fmt.Errorf("not logged in: run `wg login --site https://your-server`")
	}
	if c.Token == "" {
		return fmt.Errorf("not logged in: run `wg login`")
	}
	return nil
}

func Clear() error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
