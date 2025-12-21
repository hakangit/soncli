package jellyseerr

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"sonarr-sabnzbd-cli/internal/config"
	"sonarr-sabnzbd-cli/internal/jellyseerr"
)

var (
	requestsAll    bool
	requestsStatus string
	requestsJSON   bool
)

var requestsCmd = &cobra.Command{
	Use:   "requests",
	Short: "List media requests",
	Long:  `View all media requests from Jellyseerr with optional filtering by status.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		client := jellyseerr.NewClient(cfg.Jellyseerr)

		// Get requests
		var status string
		if !requestsAll && requestsStatus == "" {
			status = "approved" // Default to approved requests (ready to be processed in Sonarr/Radarr)
		} else {
			status = requestsStatus
		}

		response, err := client.GetRequests(1000, 0, status)
		if err != nil {
			return fmt.Errorf("failed to get requests: %w", err)
		}

		if requestsJSON {
			jsonData, err := json.MarshalIndent(response.Results, "", "  ")
			if err != nil {
				return fmt.Errorf("failed to marshal to JSON: %w", err)
			}
			fmt.Println(string(jsonData))
			return nil
		}

		// Display as table
		if len(response.Results) == 0 {
			fmt.Println("No requests found.")
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "ID\tType\tStatus\tRequested By\tCreated")
		fmt.Fprintln(w, "--\t----\t------\t------------\t-------")

		for _, req := range response.Results {
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n",
				req.ID,
				req.Type,
				req.GetStatusString(),
				req.RequestedBy.DisplayName,
				req.CreatedAt.Format("2006-01-02"),
			)
		}

		w.Flush()
		fmt.Printf("\nTotal: %d requests\n", len(response.Results))

		return nil
	},
}

func init() {
	jellyseerrCmd.AddCommand(requestsCmd)
	requestsCmd.Flags().BoolVar(&requestsAll, "all", false, "Show all requests (not just pending)")
	requestsCmd.Flags().StringVar(&requestsStatus, "status", "", "Filter by status (pending, approved, declined)")
	requestsCmd.Flags().BoolVar(&requestsJSON, "json", false, "Output in JSON format")
}
