package jellyseerr

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"sonarr-sabnzbd-cli/internal/config"
	"sonarr-sabnzbd-cli/internal/jellyseerr"
	"sonarr-sabnzbd-cli/internal/models"
)

var (
	request4k         bool
	requestJSON       bool
	requestAutoSelect int
)

var requestCmd = &cobra.Command{
	Use:   "request <search-query>",
	Short: "Search and request new media",
	Long:  `Search for TV shows or movies and request them to be added to your library.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		client := jellyseerr.NewClient(cfg.Jellyseerr)

		// Join args to form search query
		query := strings.Join(args, " ")

		fmt.Printf("🔍 Searching for '%s'...\n\n", query)

		// Search for media
		results, err := client.SearchMedia(query, 1)
		if err != nil {
			return fmt.Errorf("failed to search: %w", err)
		}

		if len(results) == 0 {
			fmt.Println("No results found.")
			return nil
		}

		if requestJSON {
			jsonData, err := json.MarshalIndent(results, "", "  ")
			if err != nil {
				return fmt.Errorf("failed to marshal to JSON: %w", err)
			}
			fmt.Println(string(jsonData))
			return nil
		}

		// Display results
		fmt.Println("Search Results:")
		fmt.Println("═══════════════════════════════════════════════════════════════")
		for i, result := range results {
			if i >= 10 {
				break // Limit to top 10 results
			}

			title := result.GetMediaTitle()
			year := ""
			if result.ReleaseDate != "" && len(result.ReleaseDate) >= 4 {
				year = result.ReleaseDate[:4]
			} else if result.FirstAirDate != "" && len(result.FirstAirDate) >= 4 {
				year = result.FirstAirDate[:4]
			}

			status := "Available to request"
			if result.MediaInfo != nil {
				switch result.MediaInfo.Status {
				case 1, 2, 3, 4:
					status = "Already requested or available"
				}
			}

			fmt.Printf("%d. %s (%s) [%s]\n", i+1, title, year, result.MediaType)
			if result.Overview != "" && len(result.Overview) > 100 {
				fmt.Printf("   %s...\n", result.Overview[:100])
			} else if result.Overview != "" {
				fmt.Printf("   %s\n", result.Overview)
			}
			fmt.Printf("   Rating: ⭐ %.1f/10 | Status: %s\n", result.VoteAverage, status)
			fmt.Println()
		}

		// Auto-select or prompt for selection
		var selectedIndex int
		if requestAutoSelect > 0 && requestAutoSelect <= len(results) {
			selectedIndex = requestAutoSelect - 1
			fmt.Printf("Auto-selecting #%d: %s\n\n", requestAutoSelect, results[selectedIndex].GetMediaTitle())
		} else {
			// Prompt user to select
			fmt.Print("Enter the number to request (or 0 to cancel): ")
			reader := bufio.NewReader(os.Stdin)
			input, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("failed to read input: %w", err)
			}

			choice, err := strconv.Atoi(strings.TrimSpace(input))
			if err != nil || choice < 1 || choice > len(results) {
				if choice == 0 {
					fmt.Println("Cancelled.")
					return nil
				}
				return fmt.Errorf("invalid selection")
			}

			selectedIndex = choice - 1
		}

		selected := results[selectedIndex]

		// Check if already requested
		if selected.MediaInfo != nil && selected.MediaInfo.Status != 0 {
			return fmt.Errorf("this media has already been requested or is available")
		}

		// Create the request
		createReq := models.JellyseerrCreateRequest{
			MediaID:   selected.ID,
			MediaType: selected.MediaType,
			Is4k:      request4k,
		}

		// For TV shows, we need to specify seasons. Request all seasons by default
		if selected.MediaType == "tv" {
			createReq.Seasons = "all"
		}

		fmt.Printf("📬 Requesting: %s (%s)...\n", selected.GetMediaTitle(), selected.MediaType)

		request, err := client.CreateRequest(createReq)
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		fmt.Printf("✅ Successfully created request #%d\n", request.ID)
		fmt.Printf("   Type: %s\n", request.Type)
		fmt.Printf("   Status: %s\n", request.GetStatusString())
		if request4k {
			fmt.Println("   Quality: 4K ✨")
		}

		return nil
	},
}

func init() {
	jellyseerrCmd.AddCommand(requestCmd)
	requestCmd.Flags().BoolVar(&request4k, "4k", false, "Request in 4K quality")
	requestCmd.Flags().BoolVar(&requestJSON, "json", false, "Output search results in JSON format")
	requestCmd.Flags().IntVar(&requestAutoSelect, "select", 0, "Auto-select result number (e.g., --select 1 for first result)")
}
