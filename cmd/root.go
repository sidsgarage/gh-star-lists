package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gh-star-lists",
	Short: "Clone and import public GitHub Star Lists into your own account",
	Long: `gh-star-lists lets you easily import another user's public GitHub Star Lists
into your own profile via interactive selection, --all, or direct Star List URLs.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
