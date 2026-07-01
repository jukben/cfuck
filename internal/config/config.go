// Package config loads cfuck configuration, overlaying an optional TOML
// file onto built-in defaults.
package config

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Model                  string   `toml:"model"`
	Alias                  string   `toml:"alias"`
	MaxCandidates          int      `toml:"max_candidates"`
	TimeoutSeconds         int      `toml:"timeout_seconds"`
	DenyPatterns           []string `toml:"deny_patterns"`
	RequireConfirmPatterns []string `toml:"require_confirm_patterns"`
}

func defaultDeny() []string {
	return []string{
		`\brm\b`, `\bdd\b`, `\bmkfs\b`, `\bgit\s+push\b`, `\bgit\s+commit\b`,
		`\bkubectl\s+delete\b`, `\bcurl\b.*-X\s*(POST|PUT|DELETE)`, `>>?`, `\bmv\b`,
	}
}

func Defaults() Config {
	return Config{
		Model:                  "haiku",
		Alias:                  "fk",
		MaxCandidates:          3,
		TimeoutSeconds:         20,
		DenyPatterns:           defaultDeny(),
		RequireConfirmPatterns: defaultDeny(),
	}
}

func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "cfuck", "config.toml"), nil
}

func LoadFrom(path string) (Config, error) {
	cfg := Defaults()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func Load() (Config, error) {
	p, err := Path()
	if err != nil {
		return Defaults(), err
	}
	return LoadFrom(p)
}
