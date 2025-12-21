package jellyseerr

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"sonarr-sabnzbd-cli/internal/config"
	"sonarr-sabnzbd-cli/internal/jellyseerr"
)

var approveCmd = &cobra.Command{
	Use:   "approve <request-id> [request-id...]",
	Short: "Approve one or more media requests",
	Long:  `Approve pending media requests by ID. You can specify multiple IDs to approve them all at once.`,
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

			request, err := client.ApproveRequest(requestID)
			if err != nil {
				fmt.Printf("❌ Failed to approve request %d: %v\n", requestID, err)
				continue
			}

			fmt.Printf("✅ Approved request %d (%s - %s)\n",
				request.ID,
				request.Type,
				request.RequestedBy.DisplayName,
			)
			successCount++
		}

		if successCount == 0 {
			return fmt.Errorf("failed to approve any requests")
		}

		fmt.Printf("\n🎉 Successfully approved %d of %d requests\n", successCount, len(args))
		return nil
	},
}

func init() {
	jellyseerrCmd.AddCommand(approveCmd)
}
