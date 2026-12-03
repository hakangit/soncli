package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"sonarr-sabnzbd-cli/internal/models"
)

func TestLoadConfigPreservesLocalhostAndPartialConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	cfgDir := filepath.Join(home, ".config", "sonarr-sabnzbd-cli")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	yamlContent := `sonarr:
  host: "localhost"
  port: 8989
  api_key: "sonarr-secret"
  timeout: 30s
sabnzbd:
  host: "localhost"
  port: 8080
  api_key: "sab-secret"
  timeout: 30s
jellyseerr:
  host: "10.0.0.5"
  port: 5055
  api_key: "jelly-secret"
  timeout: 15s
ui:
  colors: false
  max_results: 25
`
	if err := os.WriteFile(filepath.Join(cfgDir, "config.yaml"), []byte(yamlContent), 0o600); err != nil {
		t.Fatalf("write config.yaml: %v", err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig returned error: %v", err)
	}
	if cfg.Sonarr.Host != "localhost" || cfg.Sonarr.APIKey != "sonarr-secret" {
		t.Fatalf("expected localhost sonarr config to be preserved, got %+v", cfg.Sonarr)
	}
	if cfg.Sabnzbd.APIKey != "sab-secret" {
		t.Fatalf("expected sabnzbd api_key to be preserved, got %+v", cfg.Sabnzbd)
	}
	if cfg.Jellyseerr.Host != "10.0.0.5" || cfg.Jellyseerr.APIKey != "jelly-secret" {
		t.Fatalf("expected jellyseerr config to be preserved, got %+v", cfg.Jellyseerr)
	}
}

func TestLoadConfigEnvOverrides(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SONARR_CLI_SONARR_HOST", "sonarr.lan")
	t.Setenv("SONARR_CLI_SONARR_PORT", "9999")
	t.Setenv("SONARR_CLI_SONARR_API_KEY", "env-sonarr-key")
	t.Setenv("SONARR_CLI_SABNZBD_API_KEY", "env-sab-key")
	t.Setenv("SONARR_CLI_JELLYSEERR_HOST", "jelly.lan")
	t.Setenv("SONARR_CLI_JELLYSEERR_API_KEY", "env-jelly-key")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig returned error: %v", err)
	}
	if cfg.Sonarr.Host != "sonarr.lan" || cfg.Sonarr.Port != 9999 || cfg.Sonarr.APIKey != "env-sonarr-key" {
		t.Fatalf("expected SONARR_CLI_SONARR_* env overrides, got %+v", cfg.Sonarr)
	}
	if cfg.Sabnzbd.APIKey != "env-sab-key" {
		t.Fatalf("expected SONARR_CLI_SABNZBD_API_KEY override, got %+v", cfg.Sabnzbd)
	}
	if cfg.Jellyseerr.Host != "jelly.lan" || cfg.Jellyseerr.APIKey != "env-jelly-key" {
		t.Fatalf("expected SONARR_CLI_JELLYSEERR_* env overrides, got %+v", cfg.Jellyseerr)
	}
}

func TestSaveAndLoadConfigIncludesJellyseerr(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	want := &models.Config{
		Sonarr: models.SonarrConfig{
			Host:    "10.0.0.10",
			Port:    8989,
			APIKey:  "s-key",
			Timeout: 30 * time.Second,
		},
		Sabnzbd: models.SabnzbdConfig{
			Host:    "10.0.0.10",
			Port:    8080,
			APIKey:  "b-key",
			Timeout: 30 * time.Second,
		},
		Jellyseerr: models.JellyseerrConfig{
			Host:    "10.0.0.11",
			Port:    5055,
			APIKey:  "j-key",
			Timeout: 20 * time.Second,
		},
		UI: models.UIConfig{
			Colors:     true,
			MaxResults: 10,
		},
	}

	if err := SaveConfig(want); err != nil {
		t.Fatalf("SaveConfig returned error: %v", err)
	}

	got, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig returned error: %v", err)
	}
	if got.Jellyseerr.Host != "10.0.0.11" || got.Jellyseerr.Port != 5055 || got.Jellyseerr.APIKey != "j-key" {
		t.Fatalf("expected saved jellyseerr config, got %+v", got.Jellyseerr)
	}
}
