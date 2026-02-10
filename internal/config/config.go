package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/JasonDoug/goviewmodels/internal/model"
)

const (
	DefaultConfigDir    = ".goviewmodels"
	DefaultConfigFile   = "config.json"
	DefaultLibraryDir   = "library"
	DefaultManifestFile = "manifest.json"
)

// Config holds all application configuration.
type Config struct {
	RepoPath        string            `json:"repo_path"`
	ExtraPaths      []string          `json:"extra_paths,omitempty"`
	SkipApps        []model.SourceApp `json:"skip_apps,omitempty"`
	Concurrency     int               `json:"concurrency,omitempty"`
	PreferHardlinks bool              `json:"prefer_hardlinks"`
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		RepoPath:        filepath.Join(home, DefaultConfigDir),
		PreferHardlinks: true,
	}
}

// Load reads config from ~/.goviewmodels/config.json.
// Returns default config if file doesn't exist.
func Load() (*Config, error) {
	cfg := DefaultConfig()

	path := filepath.Join(cfg.RepoPath, DefaultConfigFile)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Save writes config to disk.
func (c *Config) Save() error {
	if err := os.MkdirAll(c.RepoPath, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(c.RepoPath, DefaultConfigFile), data, 0644)
}

// LibraryDir returns the full path to the library directory.
func (c *Config) LibraryDir() string {
	return filepath.Join(c.RepoPath, DefaultLibraryDir)
}

// ManifestPath returns the full path to the manifest file.
func (c *Config) ManifestPath() string {
	return filepath.Join(c.RepoPath, DefaultManifestFile)
}
