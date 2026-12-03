package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"sonarr-sabnzbd-cli/internal/api/sabnzbd"
	"sonarr-sabnzbd-cli/internal/api/sonarr"
	"sonarr-sabnzbd-cli/internal/config"
	"sonarr-sabnzbd-cli/internal/models"
)

var (
	cfg           *models.Config
	sonarrClient  *sonarr.Client
	sabnzbdClient *sabnzbd.Client

	setupSonarrHost     string
	setupSonarrPort     int
	setupSonarrAPIKey   string
	setupSonarrTimeout  time.Duration
	setupSabnzbdHost    string
	setupSabnzbdPort    int
	setupSabnzbdAPIKey  string
	setupSabnzbdUser    string
	setupSabnzbdPass    string
	setupSabnzbdTimeout time.Duration
	setupJellyHost      string
	setupJellyPort      int
	setupJellyAPIKey    string
	setupJellyTimeout   time.Duration
	setupNoTest         bool
	setupNonInteractive bool
)

var rootCmd = &cobra.Command{
	Use:   "soncli",
	Short: "CLI tool for managing Sonarr, Sabnzbd, and Jellyseerr",
	Long: `A command-line interface for managing Sonarr (TV show automation),
Sabnzbd (binary newsreader), and Jellyseerr (media requests).

Configuration (non-interactive / AI agents):
  Config file: ~/.config/sonarr-sabnzbd-cli/config.yaml (also checks ./config.yaml)

  1. Pass flags to setup (no interactive prompts):
     soncli setup --sonarr-host localhost --sonarr-port 8989 --sonarr-api-key KEY \
       --sabnzbd-host localhost --sabnzbd-port 8080 --sabnzbd-api-key KEY \
       --jellyseerr-host localhost --jellyseerr-port 5055 --jellyseerr-api-key KEY \
       --no-test

  2. Or write ~/.config/sonarr-sabnzbd-cli/config.yaml directly (use api_key with
     underscore and duration suffixes such as 30s):
     sonarr:     { host, port, api_key, timeout }
     sabnzbd:    { host, port, api_key, username, password, timeout }
     jellyseerr: { host, port, api_key, timeout }
     ui:         { colors, max_results }

  3. Or override any setting with SONARR_CLI_* environment variables:
     SONARR_CLI_SONARR_HOST, SONARR_CLI_SONARR_PORT, SONARR_CLI_SONARR_API_KEY
     SONARR_CLI_SABNZBD_HOST, SONARR_CLI_SABNZBD_PORT, SONARR_CLI_SABNZBD_API_KEY
     SONARR_CLI_JELLYSEERR_HOST, SONARR_CLI_JELLYSEERR_PORT, SONARR_CLI_JELLYSEERR_API_KEY

Run "soncli setup --help" or "soncli docs" for full examples.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		cfg, err = config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		// Initialize API clients
		sonarrClient = sonarr.NewClient(
			cfg.Sonarr.Host,
			cfg.Sonarr.Port,
			cfg.Sonarr.APIKey,
			cfg.Sonarr.Timeout,
		)

		sabnzbdClient = sabnzbd.NewClient(
			cfg.Sabnzbd.Host,
			cfg.Sabnzbd.Port,
			cfg.Sabnzbd.APIKey,
			cfg.Sabnzbd.Username,
			cfg.Sabnzbd.Password,
			cfg.Sabnzbd.Timeout,
		)

		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}

// GetConfig returns the loaded configuration
func GetConfig() *models.Config {
	return cfg
}

// GetSonarrClient returns the Sonarr API client
func GetSonarrClient() *sonarr.Client {
	return sonarrClient
}

// GetSabnzbdClient returns the Sabnzbd API client
func GetSabnzbdClient() *sabnzbd.Client {
	return sabnzbdClient
}

// RootCmd returns the root command
// runSetupWizard runs an interactive setup wizard
func runSetupWizard() error {
	fmt.Println("🚀 Sonarr-Sabnzbd CLI Setup Wizard")
	fmt.Println("===================================")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	// Sonarr setup
	fmt.Println("📺 Sonarr Configuration")
	fmt.Println("----------------------")

	sonarrHost := promptWithDefault(reader, "Sonarr Host", "localhost")
	sonarrPortStr := promptWithDefault(reader, "Sonarr Port", "8989")
	sonarrAPIKey := promptRequired(reader, "Sonarr API Key (get from Settings > General > API Key)")

	sonarrPort, err := strconv.Atoi(sonarrPortStr)
	if err != nil {
		return fmt.Errorf("invalid port number: %w", err)
	}

	// Sabnzbd setup
	fmt.Println()
	fmt.Println("📥 Sabnzbd Configuration")
	fmt.Println("-----------------------")

	sabnzbdHost := promptWithDefault(reader, "Sabnzbd Host", "localhost")
	sabnzbdPortStr := promptWithDefault(reader, "Sabnzbd Port", "8080")
	sabnzbdAPIKey := promptRequired(reader, "Sabnzbd API Key (get from Config > General > API Key)")

	sabnzbdPort, err := strconv.Atoi(sabnzbdPortStr)
	if err != nil {
		return fmt.Errorf("invalid port number: %w", err)
	}

	// Optional authentication for Sabnzbd
	sabnzbdUsername := promptOptional(reader, "Sabnzbd Username (leave empty if no auth)")
	sabnzbdPassword := ""
	if sabnzbdUsername != "" {
		sabnzbdPassword = promptOptional(reader, "Sabnzbd Password")
	}

	// Create config
	cfg := &models.Config{
		Sonarr: models.SonarrConfig{
			Host:    sonarrHost,
			Port:    sonarrPort,
			APIKey:  sonarrAPIKey,
			Timeout: 30 * time.Second,
		},
		Sabnzbd: models.SabnzbdConfig{
			Host:     sabnzbdHost,
			Port:     sabnzbdPort,
			APIKey:   sabnzbdAPIKey,
			Username: sabnzbdUsername,
			Password: sabnzbdPassword,
			Timeout:  30 * time.Second,
		},
		UI: models.UIConfig{
			Colors:     true,
			MaxResults: 10,
		},
	}

	// Test connections
	fmt.Println()
	fmt.Println("🔍 Testing Connections...")
	fmt.Println("------------------------")

	// Test Sonarr
	fmt.Print("📺 Testing Sonarr connection... ")
	sonarrClient := sonarr.NewClient(sonarrHost, sonarrPort, sonarrAPIKey, 30*time.Second)
	if _, err := sonarrClient.GetSystemStatus(); err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
		fmt.Println("⚠️  Configuration saved but Sonarr connection failed. Check your settings.")
	} else {
		fmt.Println("✅ Success!")
	}

	// Test Sabnzbd
	fmt.Print("📥 Testing Sabnzbd connection... ")
	sabnzbdClient := sabnzbd.NewClient(sabnzbdHost, sabnzbdPort, sabnzbdAPIKey, sabnzbdUsername, sabnzbdPassword, 30*time.Second)
	if _, err := sabnzbdClient.GetVersion(); err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
		fmt.Println("⚠️  Configuration saved but Sabnzbd connection failed. Check your settings.")
	} else {
		fmt.Println("✅ Success!")
	}

	// Save config
	fmt.Println()
	fmt.Print("💾 Saving configuration... ")
	if err := config.SaveConfig(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}
	fmt.Println("✅ Saved!")

	fmt.Println()
	fmt.Println("🎉 Setup complete! You can now use the CLI:")
	fmt.Println("   sonarr-sabnzbd-cli status    # Check service status")
	fmt.Println("   sonarr search \"Breaking Bad\" --add 1    # Search and add shows")
	fmt.Println("   sabnzbd queue               # View download queue")

	return nil
}

// promptWithDefault prompts user with a default value
func promptWithDefault(reader *bufio.Reader, prompt, defaultValue string) string {
	fmt.Printf("%s [%s]: ", prompt, defaultValue)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" {
		return defaultValue
	}
	return input
}

// promptRequired prompts user for required input
func promptRequired(reader *bufio.Reader, prompt string) string {
	for {
		fmt.Printf("%s: ", prompt)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		if input != "" {
			return input
		}
		fmt.Println("This field is required. Please enter a value.")
	}
}

// promptOptional prompts user for optional input
func promptOptional(reader *bufio.Reader, prompt string) string {
	fmt.Printf("%s (optional): ", prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func RootCmd() *cobra.Command {
	return rootCmd
}

// statusCmd represents the status command
var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check the status of Sonarr and Sabnzbd services",
	Long:  `Check the connectivity and status of both Sonarr and Sabnzbd services.`,
	RunE: func(command *cobra.Command, args []string) error {
		fmt.Println("Checking service status...")

		// Check Sonarr status
		fmt.Print("Sonarr: ")
		sonarrStatus, err := sonarrClient.GetSystemStatus()
		if err != nil {
			fmt.Printf("❌ Error - %v\n", err)
		} else {
			fmt.Printf("✅ Connected - Version %s\n", sonarrStatus.Version)
		}

		// Check Sabnzbd status
		fmt.Print("Sabnzbd: ")
		sabnzbdVersion, err := sabnzbdClient.GetVersion()
		if err != nil {
			fmt.Printf("❌ Error - %v\n", err)
		} else {
			fmt.Printf("✅ Connected - Version %s\n", sabnzbdVersion)
		}

		return nil
	},
}

// hasNonInteractiveSetupFlags reports whether any non-interactive setup flag was passed.
func hasNonInteractiveSetupFlags(command *cobra.Command) bool {
	if setupNonInteractive {
		return true
	}
	flags := command.Flags()
	for _, name := range []string{
		"sonarr-host", "sonarr-port", "sonarr-api-key", "sonarr-timeout",
		"sabnzbd-host", "sabnzbd-port", "sabnzbd-api-key", "sabnzbd-username", "sabnzbd-password", "sabnzbd-timeout",
		"jellyseerr-host", "jellyseerr-port", "jellyseerr-api-key", "jellyseerr-timeout",
	} {
		if flags.Changed(name) {
			return true
		}
	}
	return false
}

// runNonInteractiveSetup updates and saves configuration from CLI flags without stdin prompts.
func runNonInteractiveSetup(command *cobra.Command) error {
	current, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load existing config: %w", err)
	}

	flags := command.Flags()
	if flags.Changed("sonarr-host") {
		current.Sonarr.Host = setupSonarrHost
	}
	if flags.Changed("sonarr-port") {
		current.Sonarr.Port = setupSonarrPort
	}
	if flags.Changed("sonarr-api-key") {
		current.Sonarr.APIKey = setupSonarrAPIKey
	}
	if flags.Changed("sonarr-timeout") {
		current.Sonarr.Timeout = setupSonarrTimeout
	}
	if flags.Changed("sabnzbd-host") {
		current.Sabnzbd.Host = setupSabnzbdHost
	}
	if flags.Changed("sabnzbd-port") {
		current.Sabnzbd.Port = setupSabnzbdPort
	}
	if flags.Changed("sabnzbd-api-key") {
		current.Sabnzbd.APIKey = setupSabnzbdAPIKey
	}
	if flags.Changed("sabnzbd-username") {
		current.Sabnzbd.Username = setupSabnzbdUser
	}
	if flags.Changed("sabnzbd-password") {
		current.Sabnzbd.Password = setupSabnzbdPass
	}
	if flags.Changed("sabnzbd-timeout") {
		current.Sabnzbd.Timeout = setupSabnzbdTimeout
	}
	if flags.Changed("jellyseerr-host") {
		current.Jellyseerr.Host = setupJellyHost
	}
	if flags.Changed("jellyseerr-port") {
		current.Jellyseerr.Port = setupJellyPort
	}
	if flags.Changed("jellyseerr-api-key") {
		current.Jellyseerr.APIKey = setupJellyAPIKey
	}
	if flags.Changed("jellyseerr-timeout") {
		current.Jellyseerr.Timeout = setupJellyTimeout
	}

	out := command.OutOrStdout()
	if !setupNoTest {
		if current.Sonarr.APIKey != "" {
			client := sonarr.NewClient(current.Sonarr.Host, current.Sonarr.Port, current.Sonarr.APIKey, current.Sonarr.Timeout)
			if _, err := client.GetSystemStatus(); err != nil {
				fmt.Fprintf(out, "Warning: Sonarr connection check failed: %v\n", err)
			} else {
				fmt.Fprintln(out, "Sonarr connection OK")
			}
		}
		if current.Sabnzbd.APIKey != "" {
			client := sabnzbd.NewClient(current.Sabnzbd.Host, current.Sabnzbd.Port, current.Sabnzbd.APIKey, current.Sabnzbd.Username, current.Sabnzbd.Password, current.Sabnzbd.Timeout)
			if _, err := client.GetVersion(); err != nil {
				fmt.Fprintf(out, "Warning: Sabnzbd connection check failed: %v\n", err)
			} else {
				fmt.Fprintln(out, "Sabnzbd connection OK")
			}
		}
	}

	if err := config.SaveConfig(current); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	cfgPath, err := config.ConfigPath()
	if err == nil {
		fmt.Fprintf(out, "Configuration saved to %s\n", cfgPath)
	} else {
		fmt.Fprintln(out, "Configuration saved")
	}
	return nil
}

// setupCmd represents the setup command
var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Configure Sonarr, Sabnzbd, and Jellyseerr (interactive or via flags)",
	Long: `Configure Sonarr, Sabnzbd, and Jellyseerr connections interactively or non-interactively.

Interactive mode (no configuration flags):
  soncli setup

Non-interactive / AI agent mode (pass any configuration flag or --non-interactive):
  Only the flags you pass are updated; existing settings for other services are preserved.

  soncli setup \
    --sonarr-host 10.0.0.10 --sonarr-port 8989 --sonarr-api-key YOUR_SONARR_KEY \
    --sabnzbd-host 10.0.0.10 --sabnzbd-port 8080 --sabnzbd-api-key YOUR_SABNZBD_KEY \
    --jellyseerr-host 10.0.0.10 --jellyseerr-port 5055 --jellyseerr-api-key YOUR_JELLYSEERR_KEY \
    --no-test

Direct YAML configuration (~/.config/sonarr-sabnzbd-cli/config.yaml):
  Note: field name is "api_key" (with underscore), and timeouts require a duration unit (e.g. "30s").

  sonarr:
    host: "localhost"
    port: 8989
    api_key: "your-sonarr-api-key"
    timeout: "30s"
  sabnzbd:
    host: "localhost"
    port: 8080
    api_key: "your-sabnzbd-api-key"
    username: ""
    password: ""
    timeout: "30s"
  jellyseerr:
    host: "localhost"
    port: 5055
    api_key: "your-jellyseerr-api-key"
    timeout: "30s"
  ui:
    colors: true
    max_results: 10

Environment variable overrides (prefix SONARR_CLI_, dots replaced by underscores):
  SONARR_CLI_SONARR_HOST, SONARR_CLI_SONARR_PORT, SONARR_CLI_SONARR_API_KEY, SONARR_CLI_SONARR_TIMEOUT
  SONARR_CLI_SABNZBD_HOST, SONARR_CLI_SABNZBD_PORT, SONARR_CLI_SABNZBD_API_KEY, SONARR_CLI_SABNZBD_USERNAME, SONARR_CLI_SABNZBD_PASSWORD
  SONARR_CLI_JELLYSEERR_HOST, SONARR_CLI_JELLYSEERR_PORT, SONARR_CLI_JELLYSEERR_API_KEY, SONARR_CLI_JELLYSEERR_TIMEOUT`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if hasNonInteractiveSetupFlags(cmd) {
			return runNonInteractiveSetup(cmd)
		}
		return runSetupWizard()
	},
}

// completionCmd represents the completion command
var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate completion script",
	Long: `To load completions:

Bash:

  $ source <(sonarr-sabnzbd-cli completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ sonarr-sabnzbd-cli completion bash > /etc/bash_completion.d/sonarr-sabnzbd-cli
  # macOS:
  $ sonarr-sabnzbd-cli completion bash > /usr/local/etc/bash_completion.d/sonarr-sabnzbd-cli

Zsh:

  # If shell completion is not already enabled in your environment,
  # you will need to enable it.  You can execute the following once:

  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ sonarr-sabnzbd-cli completion zsh > "${fpath[1]}/_sonarr-sabnzbd-cli"

  # You will need to start a new shell for this setup to take effect.

fish:

  $ sonarr-sabnzbd-cli completion fish | source

  # To load completions for each session, execute once:
  $ sonarr-sabnzbd-cli completion fish > ~/.config/fish/completions/sonarr-sabnzbd-cli.fish

PowerShell:

  PS> sonarr-sabnzbd-cli completion powershell | Out-String | Invoke-Expression

  # To load completions for every new session, run:
  PS> sonarr-sabnzbd-cli completion powershell > sonarr-sabnzbd-cli.ps1
  # and source this file from your PowerShell profile.
`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.ExactValidArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		switch args[0] {
		case "bash":
			cmd.Root().GenBashCompletion(cmd.OutOrStdout())
		case "zsh":
			cmd.Root().GenZshCompletion(cmd.OutOrStdout())
		case "fish":
			cmd.Root().GenFishCompletion(cmd.OutOrStdout(), true)
		case "powershell":
			cmd.Root().GenPowerShellCompletionWithDesc(cmd.OutOrStdout())
		}
	},
}

func init() {
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")

	setupCmd.Flags().StringVar(&setupSonarrHost, "sonarr-host", "localhost", "Sonarr host or IP")
	setupCmd.Flags().IntVar(&setupSonarrPort, "sonarr-port", 8989, "Sonarr port")
	setupCmd.Flags().StringVar(&setupSonarrAPIKey, "sonarr-api-key", "", "Sonarr API key")
	setupCmd.Flags().DurationVar(&setupSonarrTimeout, "sonarr-timeout", 30*time.Second, "Sonarr HTTP timeout (e.g. 30s)")
	setupCmd.Flags().StringVar(&setupSabnzbdHost, "sabnzbd-host", "localhost", "Sabnzbd host or IP")
	setupCmd.Flags().IntVar(&setupSabnzbdPort, "sabnzbd-port", 8080, "Sabnzbd port")
	setupCmd.Flags().StringVar(&setupSabnzbdAPIKey, "sabnzbd-api-key", "", "Sabnzbd API key")
	setupCmd.Flags().StringVar(&setupSabnzbdUser, "sabnzbd-username", "", "Sabnzbd username (optional)")
	setupCmd.Flags().StringVar(&setupSabnzbdPass, "sabnzbd-password", "", "Sabnzbd password (optional)")
	setupCmd.Flags().DurationVar(&setupSabnzbdTimeout, "sabnzbd-timeout", 30*time.Second, "Sabnzbd HTTP timeout (e.g. 30s)")
	setupCmd.Flags().StringVar(&setupJellyHost, "jellyseerr-host", "localhost", "Jellyseerr host or IP")
	setupCmd.Flags().IntVar(&setupJellyPort, "jellyseerr-port", 5055, "Jellyseerr port")
	setupCmd.Flags().StringVar(&setupJellyAPIKey, "jellyseerr-api-key", "", "Jellyseerr API key")
	setupCmd.Flags().DurationVar(&setupJellyTimeout, "jellyseerr-timeout", 30*time.Second, "Jellyseerr HTTP timeout (e.g. 30s)")
	setupCmd.Flags().BoolVar(&setupNoTest, "no-test", false, "Skip connection checks in non-interactive setup")
	setupCmd.Flags().BoolVar(&setupNonInteractive, "non-interactive", false, "Save configuration without interactive prompts")

	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(setupCmd)
	rootCmd.AddCommand(completionCmd)
}
