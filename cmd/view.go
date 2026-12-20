package cmd

import (
	"fmt"

	"github.com/sidsgarage/gh-star-lists/internal/github"

	"github.com/spf13/cobra"
)

var viewCmd = &cobra.Command{
	Use:   "gh star-lists view <username>",
	Short: "Preview a user's public Star Lists and repository counts",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target, err := github.ParseTarget(args[0])
		if err != nil {
			return err
		}

		client, err := github.NewClient()
		if err != nil {
			return err
		}

		lists, err := client.GetUserStarLists(target.Username)
		if err != nil {
			return err
		}

		if len(lists) == 0 {
			fmt.Printf("No public Star Lists found for @%s.\n", target.Username)
			return nil
		}

		fmt.Printf("\nPublic Star Lists for @%s (%d total):\n\n", target.Username, len(lists))
		for _, l := range lists {
			desc := l.Description
			if desc == "" {
				desc = "No description"
			}
			fmt.Printf("  ★ %-25s (%d repos) — %s\n", l.Name, len(l.Repos), desc)
		}
		fmt.Println()
		return nil
	},
}

func init() {
	rootCmd.AddCommand(viewCmd)
}
