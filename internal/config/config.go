package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"
	"sonarr-sabnzbd-cli/internal/models"
)

func newViper() *viper.Viper {
	v := viper.New()
	v.SetDefault("sonarr.host", "localhost")
	v.SetDefault("sonarr.port", 8989)
	v.SetDefault("sonarr.api_key", "")
	v.SetDefault("sonarr.timeout", 30*time.Second)
	v.SetDefault("sabnzbd.host", "localhost")
	v.SetDefault("sabnzbd.port", 8080)
	v.SetDefault("sabnzbd.api_key", "")
	v.SetDefault("sabnzbd.username", "")
	v.SetDefault("sabnzbd.password", "")
	v.SetDefault("sabnzbd.timeout", 30*time.Second)
	v.SetDefault("jellyseerr.host", "localhost")
	v.SetDefault("jellyseerr.port", 5055)
	v.SetDefault("jellyseerr.api_key", "")
	v.SetDefault("jellyseerr.timeout", 30*time.Second)
	v.SetDefault("ui.colors", true)
	v.SetDefault("ui.max_results", 10)
	v.SetEnvPrefix("SONARR_CLI")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	return v
}

// ConfigPath returns the default configuration file path.
func ConfigPath() (string, error) {
	configDir, err := getConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "config.yaml"), nil
}

// LoadConfig loads the configuration from file and environment variables
func LoadConfig() (*models.Config, error) {
	v := newViper()

	// Set config file name and paths
	v.SetConfigName("config")
	v.SetConfigType("yaml")

	// Add config paths
	configDir, err := getConfigDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get config directory: %w", err)
	}

	v.AddConfigPath(configDir)
	v.AddConfigPath(".")

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found, create default file on disk
			if _, createErr := createDefaultConfig(configDir); createErr != nil {
				return nil, createErr
			}
		} else {
			return nil, fmt.Errorf("failed to read config: %w", err)
		}
	}

	var cfg models.Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

func formatTimeout(d time.Duration) string {
	if d <= 0 {
		return (30 * time.Second).String()
	}
	return d.String()
}

// SaveConfig saves the configuration to file
func SaveConfig(cfg *models.Config) error {
	configPath, err := ConfigPath()
	if err != nil {
		return fmt.Errorf("failed to get config directory: %w", err)
	}

	v := viper.New()
	v.SetConfigType("yaml")
	v.Set("sonarr.host", cfg.Sonarr.Host)
	v.Set("sonarr.port", cfg.Sonarr.Port)
	v.Set("sonarr.api_key", cfg.Sonarr.APIKey)
	v.Set("sonarr.timeout", formatTimeout(cfg.Sonarr.Timeout))
	v.Set("sabnzbd.host", cfg.Sabnzbd.Host)
	v.Set("sabnzbd.port", cfg.Sabnzbd.Port)
	v.Set("sabnzbd.api_key", cfg.Sabnzbd.APIKey)
	v.Set("sabnzbd.username", cfg.Sabnzbd.Username)
	v.Set("sabnzbd.password", cfg.Sabnzbd.Password)
	v.Set("sabnzbd.timeout", formatTimeout(cfg.Sabnzbd.Timeout))
	v.Set("jellyseerr.host", cfg.Jellyseerr.Host)
	v.Set("jellyseerr.port", cfg.Jellyseerr.Port)
	v.Set("jellyseerr.api_key", cfg.Jellyseerr.APIKey)
	v.Set("jellyseerr.timeout", formatTimeout(cfg.Jellyseerr.Timeout))
	v.Set("ui.colors", cfg.UI.Colors)
	v.Set("ui.max_results", cfg.UI.MaxResults)

	return v.WriteConfigAs(configPath)
}

// getConfigDir returns the configuration directory path
func getConfigDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	configDir := filepath.Join(homeDir, ".config", "sonarr-sabnzbd-cli")

	// Create directory if it doesn't exist
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", err
	}

	return configDir, nil
}

// createDefaultConfig creates a default configuration file
func createDefaultConfig(_ string) (*models.Config, error) {
	// Create config with placeholder values - user must configure
	cfg := &models.Config{
		Sonarr: models.SonarrConfig{
			Host:    "localhost",
			Port:    8989,
			APIKey:  "", // User must set this
			Timeout: 30 * time.Second,
		},
		Sabnzbd: models.SabnzbdConfig{
			Host:     "localhost",
			Port:     8080,
			APIKey:   "", // User must set this
			Username: "",
			Password: "",
			Timeout:  30 * time.Second,
		},
		Jellyseerr: models.JellyseerrConfig{
			Host:    "localhost",
			Port:    5055,
			APIKey:  "", // User must set this
			Timeout: 30 * time.Second,
		},
		UI: models.UIConfig{
			Colors:     true,
			MaxResults: 10,
		},
	}

	// Save the default config
	if err := SaveConfig(cfg); err != nil {
		return nil, fmt.Errorf("failed to save default config: %w", err)
	}

	return cfg, nil
}
