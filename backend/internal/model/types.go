package model

// Package is a normalized DTO used by the UI.
// Source-specific fields are placed into Metadata.
type Package struct {
	ID               string         `json:"id"`
	Source           string         `json:"source"`
	Name             string         `json:"name"`
	Ref              string         `json:"ref"`
	Summary          string         `json:"summary"`
	Description      string         `json:"description"`
	VersionAvailable *string        `json:"versionAvailable"`
	VersionInstalled *string        `json:"versionInstalled"`
	Installed        bool           `json:"installed"`
	SizeDownload     *int64         `json:"sizeDownload"`
	Homepage         *string        `json:"homepage"`
	License          *string        `json:"license"`
	Publisher        *string        `json:"publisher"`
	Metadata         map[string]any `json:"metadata"`
	IconURL          *string        `json:"iconUrl"`
}

type SearchResult struct {
	Items       []Package `json:"items"`
	TotalApprox *int      `json:"totalApprox,omitempty"`
	SourcesUsed []string  `json:"sourcesUsed"`
}

type Page struct {
	Items       []Package `json:"items"`
	TotalApprox *int      `json:"totalApprox,omitempty"`
}
