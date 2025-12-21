package jellyseerr

import (
	"github.com/spf13/cobra"
	"sonarr-sabnzbd-cli/cmd"
)

// jellyseerrCmd represents the jellyseerr command
var jellyseerrCmd = &cobra.Command{
	Use:   "jellyseerr",
	Short: "Manage Jellyseerr (media request manager)",
	Long:  `Commands for managing your Jellyseerr instance including viewing, approving, and creating media requests.`,
}

func init() {
	cmd.RootCmd().AddCommand(jellyseerrCmd)
}
