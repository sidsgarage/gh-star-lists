package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gh star-lists <username-or-list-url> [flags]",
	Short: "Clone and import public GitHub Star Lists into your own account",
	Long: `gh star-lists lets you easily import another user's public GitHub Star Lists
into your own profile via interactive selection, --all, or direct Star List URLs.

Interactive Controls:
  • Up/Down arrows : Navigate through lists
  • Spacebar       : Toggle selection (or check "* Select All")
  • Enter          : Confirm and start importing

Examples:
  gh star-lists <username>                                      # Interactive list selector
  gh star-lists <username> --all                                # Import all public lists
  gh star-lists https://github.com<user>/lists/<list>    # Import a single list URL
  gh star-lists view <username>                                 # Preview lists without importing`,
	Args: cobra.ArbitraryArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return cmd.Help()
		}
		return importCmd.RunE(cmd, args)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolVarP(&importAll, "all", "a", false, "Import all public Star Lists from the target user")
	rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview which lists and repos would be imported without making changes")
	rootCmd.Flags().StringVar(&prefix, "prefix", "", "Add a custom prefix to imported list names (e.g. 'curated-')")
}
