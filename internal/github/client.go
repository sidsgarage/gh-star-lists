package github

import (
	"fmt"

	"github.com/cli/go-gh/v2/pkg/api"
)

type Client struct {
	gql *api.GraphQLClient
}

func NewClient() (*Client, error) {
	gql, err := api.DefaultGraphQLClient()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize GitHub GraphQL client: %w", err)
	}
	return &Client{gql: gql}, nil
}

// GetUserStarLists fetches all public Star Lists (and up to 100 repos per list) for a user.
func (c *Client) GetUserStarLists(username string) ([]StarList, error) {
	query := `
	query($login: String!) {
		user(login: $login) {
			lists(first: 50) {
				nodes {
					id
					name
					slug
					description
					items(first: 100) {
						nodes {
							... on Repository {
								id
								nameWithOwner
							}
						}
					}
				}
			}
		}
	}`

	variables := map[string]interface{}{
		"login": username,
	}

	var resp struct {
		User struct {
			Lists struct {
				Nodes []struct {
					ID          string `json:"id"`
					Name        string `json:"name"`
					Slug        string `json:"slug"`
					Description string `json:"description"`
					Items       struct {
						Nodes []struct {
							ID            string `json:"id"`
							NameWithOwner string `json:"nameWithOwner"`
						} `json:"nodes"`
					} `json:"items"`
				} `json:"nodes"`
			} `json:"lists"`
		} `json:"user"`
	}

	if err := c.gql.Do(query, variables, &resp); err != nil {
		return nil, fmt.Errorf("failed to fetch lists for %s: %w", username, err)
	}

	var lists []StarList
	for _, n := range resp.User.Lists.Nodes {
		var repos []Repository
		for _, item := range n.Items.Nodes {
			if item.ID != "" {
				repos = append(repos, Repository{
					ID:            item.ID,
					NameWithOwner: item.NameWithOwner,
				})
			}
		}
		lists = append(lists, StarList{
			ID:          n.ID,
			Name:        n.Name,
			Slug:        n.Slug,
			Description: n.Description,
			Repos:       repos,
		})
	}
	return lists, nil
}

// GetViewerStarLists fetches the authenticated user's existing Star Lists (to avoid duplicates).
func (c *Client) GetViewerStarLists() (map[string]StarList, error) {
	query := `
	query {
		viewer {
			lists(first: 100) {
				nodes {
					id
					name
					slug
					description
				}
			}
		}
	}`

	var resp struct {
		Viewer struct {
			Lists struct {
				Nodes []struct {
					ID          string `json:"id"`
					Name        string `json:"name"`
					Slug        string `json:"slug"`
					Description string `json:"description"`
				} `json:"nodes"`
			} `json:"lists"`
		} `json:"viewer"`
	}

	if err := c.gql.Do(query, nil, &resp); err != nil {
		return nil, fmt.Errorf("failed to fetch your existing lists: %w", err)
	}

	existing := make(map[string]StarList)
	for _, n := range resp.Viewer.Lists.Nodes {
		existing[n.Name] = StarList{
			ID:          n.ID,
			Name:        n.Name,
			Slug:        n.Slug,
			Description: n.Description,
		}
	}
	return existing, nil
}

// CreateUserList creates a new Star List on the authenticated user's profile.
func (c *Client) CreateUserList(name, description string) (StarList, error) {
	mutation := `
	mutation($input: CreateUserListInput!) {
		createUserList(input: $input) {
			list {
				id
				name
				slug
				description
			}
		}
	}`

	input := map[string]interface{}{
		"name":        name,
		"description": description,
	}

	var resp struct {
		CreateUserList struct {
			List struct {
				ID          string `json:"id"`
				Name        string `json:"name"`
				Slug        string `json:"slug"`
				Description string `json:"description"`
			} `json:"list"`
		} `json:"createUserList"`
	}

	if err := c.gql.Do(mutation, map[string]interface{}{"input": input}, &resp); err != nil {
		return StarList{}, fmt.Errorf("failed to create list %q: %w", name, err)
	}

	l := resp.CreateUserList.List
	return StarList{
		ID:          l.ID,
		Name:        l.Name,
		Slug:        l.Slug,
		Description: l.Description,
	}, nil
}

// AddRepoToLists stars the repository (required by GitHub) and assigns it to the target list IDs.
func (c *Client) AddRepoToLists(repoID string, listIDs []string) error {
	mutation := `
	mutation($input: UpdateUserListsForItemInput!) {
		updateUserListsForItem(input: $input) {
			item {
				... on Repository {
					id
				}
			}
		}
	}`

	input := map[string]interface{}{
		"itemId":  repoID,
		"listIds": listIDs,
	}

	var resp map[string]interface{}
	if err := c.gql.Do(mutation, map[string]interface{}{"input": input}, &resp); err != nil {
		return fmt.Errorf("failed to assign repository to list: %w", err)
	}
	return nil
}
