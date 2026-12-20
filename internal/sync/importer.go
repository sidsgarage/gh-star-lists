package sync

import (
	"fmt"

	"github.com/sidsgarage/gh-star-lists/internal/github"
)

type Options struct {
	DryRun bool
	Prefix string
}

// ImportLists clones the selected StarLists onto the authenticated user's profile.
func ImportLists(client *github.Client, lists []github.StarList, opts Options) error {
	if len(lists) == 0 {
		return nil
	}

	var existing map[string]github.StarList
	var err error

	if !opts.DryRun {
		existing, err = client.GetViewerStarLists()
		if err != nil {
			return err
		}
	}

	for _, list := range lists {
		targetName := opts.Prefix + list.Name

		if opts.DryRun {
			fmt.Printf("\n[DRY-RUN] Would star & add the following repos into %s (%d repositories):\n", targetName, len(list.Repos))
			for _, repo := range list.Repos {
				fmt.Printf("  • %s\n", repo.NameWithOwner)
			}
			continue
		}

		fmt.Printf("\nProcessing list: %s (%d repositories)\n", targetName, len(list.Repos))

		if opts.DryRun {
			fmt.Printf("\n[DRY-RUN] Would star & add the following repos into %s (%d repositories):\n", targetName, len(list.Repos))
			for _, repo := range list.Repos {
				fmt.Printf("  • %s\n", repo.NameWithOwner)
			}
			continue
		}

		fmt.Printf("\nProcessing list: %s (%d repositories)\n", targetName, len(list.Repos))

		// Reuse existing list if one with the same name exists; otherwise create a new one
		destList, exists := existing[targetName]
		if !exists {
			destList, err = client.CreateUserList(targetName, list.Description)
			if err != nil {
				return err
			}
			existing[targetName] = destList
			fmt.Printf("  + Created new Star List: %s\n", targetName)
		} else {
			fmt.Printf("  • Found existing Star List: %s (merging repos)\n", targetName)
		}

		// Assign each repository to the destination Star List
		for _, repo := range list.Repos {
			err := client.AddRepoToLists(repo.ID, []string{destList.ID})
			if err != nil {
				fmt.Printf("  ! Warning: skipped %s (%v)\n", repo.NameWithOwner, err)
				continue
			}
			fmt.Printf("  ✓ Added %s\n", repo.NameWithOwner)
		}
	}

	if opts.DryRun {
		fmt.Println("\nDry run complete. No changes were made to your GitHub account.")
	} else {
		fmt.Println("\nDone! All selected Star Lists have been imported.")
	}
	return nil
}
