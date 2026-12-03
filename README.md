# Soncli

[![Go](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A command-line interface for managing Sonarr (TV shows) and Sabnzbd (downloads).

## Features

- Sonarr integration: Search, add, and manage TV series
- Sabnzbd integration: Monitor downloads with progress bars
- ASCII art: Display 8x8 colored ASCII art posters for TV shows
- Shell completions: Support for Bash, Zsh, Fish, and PowerShell
- JSON output: Structured output for scripting and automation
- Interactive setup: Configuration wizard for first-time setup

## Installation

### Pre-built Binaries

Download the latest release for your OS and CPU architecture from the [GitHub Releases](https://github.com/hakangit/soncli/releases/latest) page:

| OS | Architecture | Archive |
|---|---|---|
| macOS (Apple Silicon) | `arm64` | `soncli-vX.Y.Z-darwin-arm64.tar.gz` |
| macOS (Intel) | `amd64` | `soncli-vX.Y.Z-darwin-amd64.tar.gz` |
| Linux (x86_64) | `amd64` | `soncli-vX.Y.Z-linux-amd64.tar.gz` |
| Linux (ARM64) | `arm64` | `soncli-vX.Y.Z-linux-arm64.tar.gz` |
| Linux (ARMv7) | `arm` | `soncli-vX.Y.Z-linux-arm.tar.gz` |
| Windows (x86_64) | `amd64` | `soncli-vX.Y.Z-windows-amd64.zip` |
| Windows (ARM64) | `arm64` | `soncli-vX.Y.Z-windows-arm64.zip` |

Every release also includes a `checksums.txt` file with SHA-256 checksums.

```bash
# Example (Linux amd64)
tar xzf soncli-vX.Y.Z-linux-amd64.tar.gz
sudo mv soncli /usr/local/bin/
```

### Build from Source

1. Clone and build:
```bash
git clone https://github.com/hakangit/soncli.git
cd soncli
go build -o soncli main.go
sudo mv soncli /usr/local/bin/
```

2. Run setup:
```bash
soncli setup
```

The setup wizard will guide you through configuring your connections.

### Manual Installation

If you prefer manual configuration, build from source and create the config file manually.

### Shell Completions

#### Zsh
```bash
soncli completion zsh > ~/.zsh/_soncli
echo "autoload -Uz compinit && compinit" >> ~/.zshrc
source ~/.zshrc
```

#### Bash
```bash
soncli completion bash > /etc/bash_completion.d/soncli
```

## Usage

### Sonarr Commands

```bash
# Search for TV series
sonarr search "Breaking Bad"

# Add a specific series by number
sonarr search "Breaking Bad" --add 1

# View your library with ASCII art
sonarr series --ascii

# Get series information
sonarr info
```

### Sabnzbd Commands

```bash
# View download queue with progress bars
sabnzbd queue

# View download history
sabnzbd history

# Get system information
sabnzbd info

# Add NZB by URL
sabnzbd add "https://example.com/file.nzb"

# Control downloads
sabnzbd pause
sabnzbd resume
sabnzbd speed 50
```

### Jellyseerr Commands

```bash
# View all pending requests
jellyseerr requests

# View all requests (approved, pending, etc.)
jellyseerr requests --all

# Filter by specific status
jellyseerr requests --status approved
jellyseerr requests --status pending

# Get detailed information about a request
jellyseerr info <request-id>
jellyseerr info 42 --verbose

# Approve requests
jellyseerr approve <request-id>
jellyseerr approve 42 43 44  # Bulk approve

# Deny requests
jellyseerr deny <request-id>
jellyseerr deny 42 43 44  # Bulk deny

# JSON output for scripting
jellyseerr requests --json
jellyseerr info 42 --json
```

### General

```bash
# Interactive setup wizard (first-time setup)
soncli setup

# Check service status
soncli status

# Generate shell completions
soncli completion [bash|zsh|fish|powershell]
```

## Configuration

### Setup

Run the setup wizard:
```bash
soncli setup
```

This will guide you through configuring your connections.

### Manual Configuration

If you prefer manual setup or need to configure for AI agents, create a config file at `~/.config/sonarr-sabnzbd-cli/config.yaml`:

**IMPORTANT:** The config directory is `~/.config/sonarr-sabnzbd-cli/` (not `soncli`)

```yaml
sonarr:
  host: "localhost"          # Your Sonarr server IP/hostname
  port: 8989                 # Default Sonarr port
  api_key: "your-api-key-here"  # Get from Sonarr Settings > General > API Key
  timeout: 30s

sabnzbd:
  host: "localhost"          # Your Sabnzbd server IP/hostname
  port: 8080                 # Default Sabnzbd port
  api_key: "your-api-key-here"  # Get from Sabnzbd Config > General > API Key
  username: ""               # Optional: only if authentication is enabled
  password: ""               # Optional: only if authentication is enabled
  timeout: 30s

jellyseerr:
  host: "localhost"          # Your Jellyseerr server IP/hostname
  port: 5055                 # Default Jellyseerr port
  api_key: "your-api-key-here"  # Get from Jellyseerr Settings > General > API Key
  timeout: 30s

# UI preferences
ui:
  colors: true               # Enable colored output
  max_results: 10            # Maximum search results to show
```

**Note for AI Agents:** The field name is `api_key` (with underscore), not `apikey`. The timeout value requires a unit suffix (e.g., `30s`).

### Non-Interactive Setup and Environment Variables

AI agents and scripts can configure `soncli` without interactive prompts:

```bash
# Configure via flags (only passed flags are updated; existing services are preserved)
soncli setup \
  --sonarr-host localhost --sonarr-port 8989 --sonarr-api-key "your-sonarr-key" \
  --sabnzbd-host localhost --sabnzbd-port 8080 --sabnzbd-api-key "your-sabnzbd-key" \
  --jellyseerr-host localhost --jellyseerr-port 5055 --jellyseerr-api-key "your-jellyseerr-key" \
  --no-test
```

Any config key can also be overridden with `SONARR_CLI_*` environment variables (dots replaced with underscores), for example:
- `SONARR_CLI_SONARR_HOST`, `SONARR_CLI_SONARR_PORT`, `SONARR_CLI_SONARR_API_KEY`
- `SONARR_CLI_SABNZBD_HOST`, `SONARR_CLI_SABNZBD_PORT`, `SONARR_CLI_SABNZBD_API_KEY`
- `SONARR_CLI_JELLYSEERR_HOST`, `SONARR_CLI_JELLYSEERR_PORT`, `SONARR_CLI_JELLYSEERR_API_KEY`

Run `soncli --help` or `soncli setup --help` to view the full configuration reference from the CLI.

## ASCII Art

Display 8x8 colored ASCII art posters:

```bash
sonarr search "Breaking Bad" --ascii
sonarr series --ascii
```

## JSON Output

Commands support JSON output for scripting:

```bash
sonarr series --json | jq '.[] | select(.monitored) | .title'
sabnzbd queue --json | jq '.slots[0].percentage'
```

## Development

```bash
# Install dependencies
go mod download

# Run tests
go test ./...

# Build
go build -o soncli main.go

# Lint
go vet ./...
```

## License

MIT License - see LICENSE file for details.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## Acknowledgments

- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Scalarr](https://github.com/zemmyang/scalarr) - Inspiration for ASCII art
- [Sonarr](https://sonarr.tv/) - TV show management
- [Sabnzbd](https://sabnzbd.org/) - Binary newsreader
