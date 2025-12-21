package jellyseerr

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"sonarr-sabnzbd-cli/internal/config"
	"sonarr-sabnzbd-cli/internal/jellyseerr"
)

var denyCmd = &cobra.Command{
	Use:   "deny <request-id> [request-id...]",
	Short: "Deny one or more media requests",
	Long:  `Deny pending media requests by ID. You can specify multiple IDs to deny them all at once.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		client := jellyseerr.NewClient(cfg.Jellyseerr)

		successCount := 0
		for _, arg := range args {
			requestID, err := strconv.Atoi(arg)
			if err != nil {
				fmt.Printf("❌ Invalid request ID '%s': %v\n", arg, err)
				continue
			}

			request, err := client.DeclineRequest(requestID)
			if err != nil {
				fmt.Printf("❌ Failed to deny request %d: %v\n", requestID, err)
				continue
			}

			fmt.Printf("🚫 Denied request %d (%s - %s)\n",
				request.ID,
				request.Type,
				request.RequestedBy.DisplayName,
			)
			successCount++
		}

		if successCount == 0 {
			return fmt.Errorf("failed to deny any requests")
		}

		fmt.Printf("\nSuccessfully denied %d of %d requests\n", successCount, len(args))
		return nil
	},
}

func init() {
	jellyseerrCmd.AddCommand(denyCmd)
}
