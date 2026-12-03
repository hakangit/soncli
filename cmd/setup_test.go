package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
	"sonarr-sabnzbd-cli/internal/config"
)

func TestHelpDocumentsAgenticConfiguration(t *testing.T) {
	for _, want := range []string{
		"~/.config/sonarr-sabnzbd-cli/config.yaml",
		"api_key",
		"SONARR_CLI_SONARR_API_KEY",
		"--sonarr-api-key",
		"jellyseerr",
	} {
		if !strings.Contains(rootCmd.Long, want) {
			t.Errorf("rootCmd.Long missing %q", want)
		}
		if !strings.Contains(setupCmd.Long, want) {
			t.Errorf("setupCmd.Long missing %q", want)
		}
	}
}

func TestSetupNonInteractiveFlags(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs([]string{
		"setup",
		"--sonarr-host", "10.0.0.2",
		"--sonarr-port", "8989",
		"--sonarr-api-key", "s-key",
		"--sabnzbd-host", "10.0.0.3",
		"--sabnzbd-port", "8081",
		"--sabnzbd-api-key", "b-key",
		"--jellyseerr-host", "10.0.0.4",
		"--jellyseerr-port", "5055",
		"--jellyseerr-api-key", "j-key",
		"--no-test",
	})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("non-interactive setup failed: %v (output: %s)", err, out.String())
	}

	raw, err := os.ReadFile(filepath.Join(home, ".config", "sonarr-sabnzbd-cli", "config.yaml"))
	if err != nil {
		t.Fatalf("read saved config.yaml: %v", err)
	}
	if !strings.Contains(string(raw), "api_key:") {
		t.Fatalf("expected api_key field in saved YAML, got:\n%s", string(raw))
	}

	loaded, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if loaded.Sonarr.Host != "10.0.0.2" || loaded.Sonarr.APIKey != "s-key" {
		t.Fatalf("unexpected sonarr config: %+v", loaded.Sonarr)
	}
	if loaded.Sabnzbd.Host != "10.0.0.3" || loaded.Sabnzbd.Port != 8081 || loaded.Sabnzbd.APIKey != "b-key" {
		t.Fatalf("unexpected sabnzbd config: %+v", loaded.Sabnzbd)
	}
	if loaded.Jellyseerr.Host != "10.0.0.4" || loaded.Jellyseerr.APIKey != "j-key" {
		t.Fatalf("unexpected jellyseerr config: %+v", loaded.Jellyseerr)
	}

	// Updating only Jellyseerr in a fresh invocation must preserve Sonarr and Sabnzbd.
	setupCmd.Flags().VisitAll(func(f *pflag.Flag) {
		_ = f.Value.Set(f.DefValue)
		f.Changed = false
	})
	out.Reset()
	rootCmd.SetArgs([]string{
		"setup",
		"--jellyseerr-api-key", "j-key-2",
		"--no-test",
	})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("partial non-interactive setup failed: %v", err)
	}
	loaded, err = config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig after partial update failed: %v", err)
	}
	if loaded.Sonarr.APIKey != "s-key" || loaded.Sabnzbd.APIKey != "b-key" || loaded.Jellyseerr.APIKey != "j-key-2" {
		t.Fatalf("partial update did not preserve existing settings: %+v", loaded)
	}
}
