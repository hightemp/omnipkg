package snapd

// Snap is a subset of fields returned by snapd in /v2/find and /v2/snaps.
// This is intentionally partial and may be extended.
type Snap struct {
	Name        string   `json:"name"`
	SnapID      string   `json:"id"`
	Title       string   `json:"title"`
	Summary     string   `json:"summary"`
	Description string   `json:"description"`
	Version     string   `json:"version"`
	Channel     string   `json:"channel"`
	Confinement string   `json:"confinement"`
	Website     string   `json:"website"`
	Icon        string   `json:"icon"`
	CommonIDs   []string `json:"common-ids"`

	Publisher struct {
		Username    string `json:"username"`
		DisplayName string `json:"display-name"`
	} `json:"publisher"`

	// Channels is present in some find responses.
	Channels map[string]any `json:"channels"`
}

type FindOptions struct {
	Q       string
	Name    string
	Section string
	Scope   string
}
