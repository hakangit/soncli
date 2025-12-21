package jellyseerr

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"sonarr-sabnzbd-cli/internal/config"
	"sonarr-sabnzbd-cli/internal/jellyseerr"
)

var (
	infoVerbose bool
	infoJSON    bool
)

var infoCmd = &cobra.Command{
	Use:   "info <request-id>",
	Short: "Get detailed information about a specific request",
	Long:  `View detailed information about a media request including status, requester, and media details.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		client := jellyseerr.NewClient(cfg.Jellyseerr)

		requestID, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid request ID: %w", err)
		}

		request, err := client.GetRequestByID(requestID)
		if err != nil {
			return fmt.Errorf("failed to get request: %w", err)
		}

		if infoJSON {
			jsonData, err := json.MarshalIndent(request, "", "  ")
			if err != nil {
				return fmt.Errorf("failed to marshal to JSON: %w", err)
			}
			fmt.Println(string(jsonData))
			return nil
		}

		// Display formatted output
		fmt.Printf("📺 Request #%d\n", request.ID)
		fmt.Printf("═══════════════════════════════════════\n")
		fmt.Printf("Type:         %s\n", request.Type)
		fmt.Printf("Status:       %s\n", request.GetStatusString())
		fmt.Printf("Requested by: %s\n", request.RequestedBy.DisplayName)
		fmt.Printf("Created:      %s\n", request.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("Updated:      %s\n", request.UpdatedAt.Format("2006-01-02 15:04:05"))

		if request.Is4k {
			fmt.Printf("Quality:      4K ✨\n")
		}

		if request.ModifiedBy != nil {
			fmt.Printf("Modified by:  %s\n", request.ModifiedBy.DisplayName)
		}

		if infoVerbose {
			fmt.Printf("\nMedia Details:\n")
			fmt.Printf("  Media ID:   %d\n", request.Media.ID)
			fmt.Printf("  TMDB ID:    %d\n", request.Media.TMDBID)
			if request.Media.TVDBID != 0 {
				fmt.Printf("  TVDB ID:    %d\n", request.Media.TVDBID)
			}
			fmt.Printf("  Server ID:  %d\n", request.ServerID)
			fmt.Printf("  Profile ID: %d\n", request.ProfileID)
			if request.RootFolder != "" {
				fmt.Printf("  Root Folder: %s\n", request.RootFolder)
			}

			if len(request.Seasons) > 0 {
				fmt.Printf("\nSeasons:\n")
				for _, season := range request.Seasons {
					fmt.Printf("  Season %d: %s\n", season.SeasonNumber, getSeasonStatus(season.Status))
				}
			}
		}

		return nil
	},
}

func getSeasonStatus(status int) string {
	switch status {
	case 1:
		return "Pending"
	case 2:
		return "Approved"
	case 3:
		return "Declined"
	default:
		return "Unknown"
	}
}

func init() {
	jellyseerrCmd.AddCommand(infoCmd)
	infoCmd.Flags().BoolVarP(&infoVerbose, "verbose", "v", false, "Show detailed technical information")
	infoCmd.Flags().BoolVar(&infoJSON, "json", false, "Output in JSON format")
}
