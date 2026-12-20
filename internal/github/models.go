package github

// StarList represents a GitHub user's Star List and its repositories.
type StarList struct {
	ID          string
	Name        string
	Slug        string
	Description string
	Repos       []Repository
}

// Repository represents a minimal GitHub repository node.
type Repository struct {
	ID            string
	NameWithOwner string
}

// TargetInput holds the parsed result of what the user passed to the CLI.
type TargetInput struct {
	Username string
	ListSlug string // Empty if a plain username was passed; populated if a full URL was pasted
}
