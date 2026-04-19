// Package config provides configuration management for aiditor.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds the application configuration.
type Config struct {
	Proxy    ProxyConfig    `yaml:"proxy"`
	LiteLLM  LiteLLMConfig  `yaml:"litellm"`
	Storage  StorageConfig  `yaml:"storage"`
	Logging  LoggingConfig  `yaml:"logging"`
	CA       CAConfig       `yaml:"ca"`
	Fingerprints FingerprintConfig `yaml:"fingerprints"`
}

// ProxyConfig holds proxy server settings.
type ProxyConfig struct {
	Port    int    `yaml:"port"`
	Host    string `yaml:"host"`
	Verbose bool   `yaml:"verbose"`
}

// LiteLLMConfig holds LiteLLM integration settings.
type LiteLLMConfig struct {
	URL     string `yaml:"url"`
	Enabled bool   `yaml:"enabled"`
	Timeout int    `yaml:"timeout"` // seconds
}

// StorageConfig holds storage settings.
type StorageConfig struct {
	BufferPath string `yaml:"buffer_path"`
	MaxSize    int64  `yaml:"max_size"` // bytes, 0 = unlimited
}

// LoggingConfig holds logging settings.
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"` // "json" or "console"
	File   string `yaml:"file"`   // empty = stdout
}

// CAConfig holds CA certificate settings.
type CAConfig struct {
	CertPath string `yaml:"cert_path"`
	KeyPath  string `yaml:"key_path"`
}

// FingerprintConfig holds fingerprint settings.
type FingerprintConfig struct {
	Directory string `yaml:"directory"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	aiditorDir := filepath.Join(homeDir, ".aiditor")

	return &Config{
		Proxy: ProxyConfig{
			Port:    8080,
			Host:    "127.0.0.1",
			Verbose: false,
		},
		LiteLLM: LiteLLMConfig{
			URL:     "http://localhost:4000",
			Enabled: true,
			Timeout: 30,
		},
		Storage: StorageConfig{
			BufferPath: filepath.Join(aiditorDir, "buffer.db"),
			MaxSize:    0, // unlimited
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "console",
			File:   "",
		},
		CA: CAConfig{
			CertPath: filepath.Join(aiditorDir, "ca.crt"),
			KeyPath:  filepath.Join(aiditorDir, "ca.key"),
		},
		Fingerprints: FingerprintConfig{
			Directory: "./fingerprints",
		},
	}
}

// Load reads configuration from a YAML file.
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil // Use defaults if config doesn't exist
		}
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	return cfg, nil
}

// Save writes configuration to a YAML file.
func (c *Config) Save(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing config file: %w", err)
	}

	return nil
}

// ConfigPath returns the default config file path.
func ConfigPath() string {
	homeDir, _ := os.UserHomeDir()
	return filepath.Join(homeDir, ".aiditor", "config.yaml")
}
