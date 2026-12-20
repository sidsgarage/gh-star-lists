package cmd

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/charmbracelet/huh"
	"github.com/sidsgarage/gh-star-lists/internal/github"
	"github.com/sidsgarage/gh-star-lists/internal/sync"
	"github.com/spf13/cobra"
)

var (
	importAll bool
	dryRun    bool
	prefix    string
)

var importCmd = &cobra.Command{
	Use:   "gh star-lists import <username-or-list-url>",
	Short: "Import Star Lists from a GitHub user or a specific Star List URL",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := github.NewClient()
		if err != nil {
			return err
		}

		var listsToImport []github.StarList

		for _, rawArg := range args {
			target, err := github.ParseTarget(rawArg)
			if err != nil {
				return err
			}

			fmt.Printf("Fetching public Star Lists for @%s...\n", target.Username)
			userLists, err := client.GetUserStarLists(target.Username)
			if err != nil {
				return err
			}

			if len(userLists) == 0 {
				fmt.Printf("No public Star Lists found for @%s.\n", target.Username)
				continue
			}

			// Case 1: User pasted a direct URL to a specific list
			if target.ListSlug != "" {
				found := false
				for _, l := range userLists {
					if l.Slug == target.ListSlug {
						listsToImport = append(listsToImport, l)
						found = true
						break
					}
				}
				if !found {
					return fmt.Errorf("list %q not found on @%s's profile", target.ListSlug, target.Username)
				}
				continue
			}

			// Case 2: User passed --all flag
			if importAll {
				listsToImport = append(listsToImport, userLists...)
				continue
			}

			// Case 3: Interactive visual selector with "Select All"
			selected, err := promptListSelection(target.Username, userLists)
			if err != nil {
				return err
			}
			listsToImport = append(listsToImport, selected...)
		}

		return sync.ImportLists(client, listsToImport, sync.Options{
			DryRun: dryRun,
			Prefix: prefix,
		})
	},
}

// stripEmojis removes wide emoji characters that cause line-wrapping glitches in legacy Windows cmd.exe.
func stripEmojis(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r <= unicode.MaxASCII {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

func promptListSelection(username string, lists []github.StarList) ([]github.StarList, error) {
	const selectAllKey = "__SELECT_ALL__"
	var chosen []string

	totalRepos := 0
	for _, l := range lists {
		totalRepos += len(l.Repos)
	}

	options := []huh.Option[string]{
		huh.NewOption(fmt.Sprintf("* Select All (%d lists, %d repos)", len(lists), totalRepos), selectAllKey),
	}

	listMap := make(map[string]github.StarList)
	for _, l := range lists {
		cleanName := stripEmojis(l.Name)
		if cleanName == "" {
			cleanName = l.Slug
		}
		label := fmt.Sprintf("%s (%d repos)", cleanName, len(l.Repos))
		options = append(options, huh.NewOption(label, l.ID))
		listMap[l.ID] = l
	}

	height := len(options) + 2
	if height > 18 {
		height = 18
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title(fmt.Sprintf("Select Star Lists from @%s to import", username)).
				Description("Use Up/Down arrows to move, Space to toggle, Enter to confirm").
				Options(options...).
				Height(height).
				Value(&chosen),
		),
	)

	if err := form.Run(); err != nil {
		return nil, err
	}

	if len(chosen) == 0 {
		fmt.Println("No lists checked. Tip: press Spacebar to toggle a list, then Enter to confirm.")
		return nil, nil
	}

	// If "Select All" was checked, return every list
	for _, id := range chosen {
		if id == selectAllKey {
			return lists, nil
		}
	}

	var result []github.StarList
	for _, id := range chosen {
		if l, ok := listMap[id]; ok {
			result = append(result, l)
		}
	}
	return result, nil
}

func init() {
	importCmd.Flags().BoolVarP(&importAll, "all", "a", false, "Import all public Star Lists from the target user")
	importCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview which lists and repos would be imported without making changes")
	importCmd.Flags().StringVar(&prefix, "prefix", "", "Add a custom prefix to imported list names (e.g. 'torvalds-')")
	rootCmd.AddCommand(importCmd)
}
