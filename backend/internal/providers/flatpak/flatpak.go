package flatpak

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"omnipkg/backend/internal/model"
	"omnipkg/backend/internal/providers"
)

type Provider struct {
	bin string

	timeoutSearch  time.Duration
	timeoutGet     time.Duration
	timeoutList    time.Duration
	timeoutCatalog time.Duration
}

func New(bin string) *Provider {
	return &Provider{
		bin:            bin,
		timeoutSearch:  12 * time.Second,
		timeoutGet:     20 * time.Second,
		timeoutList:    25 * time.Second,
		timeoutCatalog: 60 * time.Second,
	}
}

func (p *Provider) Source() string { return "flatpak" }

func (p *Provider) Search(ctx context.Context, query string, opts providers.SearchOptions) ([]model.Package, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, errors.New("empty query")
	}
	ctx, cancel := context.WithTimeout(ctx, p.timeoutSearch)
	defer cancel()

	// Prefer stable columns output.
	args := []string{"search", "--columns=application,name,description,version,branch,remotes", q}
	out, err := exec.CommandContext(ctx, p.bin, args...).CombinedOutput()
	if err != nil {
		// Fallback to plain search output (best-effort) as a single-column line.
		out, err2 := exec.CommandContext(ctx, p.bin, "search", q).CombinedOutput()
		if err2 != nil {
			return nil, fmt.Errorf("flatpak search: %w: %s", err, strings.TrimSpace(string(out)))
		}
		rows := parseColumnsTSV(out)
		items := make([]model.Package, 0, len(rows))
		for _, r := range rows {
			// unknown layout, keep raw line
			line := strings.Join(r, "\t")
			if strings.TrimSpace(line) == "" {
				continue
			}
			items = append(items, model.Package{
				ID:          line,
				Source:      "flatpak",
				Name:        line,
				Ref:         line,
				Summary:     "",
				Description: "",
				Metadata:    map[string]any{},
			})
		}
		return applyLimitOffset(items, opts.Limit, opts.Offset), nil
	}

	rows := parseColumnsTSV(out)
	items := make([]model.Package, 0, len(rows))
	for _, r := range rows {
		// application, name, description, version, branch, remotes
		appID := at(r, 0)
		if appID == "" {
			continue
		}
		// flatpak prints "No matches found" for empty results in some versions.
		if strings.Contains(strings.ToLower(appID), "no matches") {
			continue
		}
		// Heuristic: a Flatpak application id looks like reverse DNS and contains dots.
		if strings.ContainsAny(appID, " \t") || !strings.Contains(appID, ".") {
			continue
		}

		name := at(r, 1)
		desc := at(r, 2)
		ver := at(r, 3)
		branch := at(r, 4)
		remotes := at(r, 5)
		if name == "" {
			name = appID
		}
		var vAvailable *string
		if ver != "" {
			vv := ver
			vAvailable = &vv
		}
		md := map[string]any{}
		if branch != "" {
			md["branch"] = branch
		}
		if remotes != "" {
			md["remotes"] = remotes
		}
		items = append(items, model.Package{
			ID:               appID,
			Source:           "flatpak",
			Name:             name,
			Ref:              appID,
			Summary:          desc,
			Description:      "",
			VersionAvailable: vAvailable,
			Installed:        false,
			Metadata:         md,
		})
	}
	return applyLimitOffset(items, opts.Limit, opts.Offset), nil
}

func (p *Provider) Get(ctx context.Context, ref string) (model.Package, error) {
	appID := strings.TrimSpace(ref)
	if appID == "" {
		return model.Package{}, errors.New("empty ref")
	}
	ctx, cancel := context.WithTimeout(ctx, p.timeoutGet)
	defer cancel()

	// Prefer installed info.
	out, err := exec.CommandContext(ctx, p.bin, "info", appID).CombinedOutput()
	if err == nil {
		kv := parseKeyValueIndented(out)
		return pkgFromInfo(appID, kv), nil
	}

	// If not installed, we need a remote; try flathub first, then any configured remote.
	remotes, e := p.listRemotes(ctx)
	if e != nil || len(remotes) == 0 {
		return model.Package{}, fmt.Errorf("flatpak remote-info: no remotes configured")
	}

	try := make([]string, 0, len(remotes))
	for _, r := range remotes {
		if r == "flathub" {
			try = append(try, r)
			break
		}
	}
	try = append(try, remotes...)

	var lastErr error
	for _, remote := range try {
		out2, err2 := exec.CommandContext(ctx, p.bin, "remote-info", remote, appID).CombinedOutput()
		if err2 != nil {
			lastErr = fmt.Errorf("flatpak remote-info %s %s: %w: %s", remote, appID, err2, strings.TrimSpace(string(out2)))
			continue
		}
		kv := parseKeyValueIndented(out2)
		pk := pkgFromInfo(appID, kv)
		if pk.Metadata == nil {
			pk.Metadata = map[string]any{}
		}
		pk.Metadata["remote"] = remote
		return pk, nil
	}
	if lastErr != nil {
		return model.Package{}, lastErr
	}
	return model.Package{}, fmt.Errorf("flatpak remote-info failed")
}

func (p *Provider) ListInstalled(ctx context.Context, _ providers.ListOptions) ([]model.Package, error) {
	ctx, cancel := context.WithTimeout(ctx, p.timeoutList)
	defer cancel()

	args := []string{"list", "--columns=application,name,description,version,branch,origin"}
	out, err := exec.CommandContext(ctx, p.bin, args...).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("flatpak list: %w: %s", err, strings.TrimSpace(string(out)))
	}

	rows := parseColumnsTSV(out)
	items := make([]model.Package, 0, len(rows))
	for _, r := range rows {
		appID := at(r, 0)
		name := at(r, 1)
		summary := at(r, 2)
		ver := at(r, 3)
		branch := at(r, 4)
		origin := at(r, 5)
		if appID == "" {
			continue
		}
		if name == "" {
			name = appID
		}
		var vInstalled *string
		if ver != "" {
			vv := ver
			vInstalled = &vv
		}
		md := map[string]any{}
		if branch != "" {
			md["branch"] = branch
		}
		if origin != "" {
			md["remote"] = origin
		}
		items = append(items, model.Package{
			ID:               appID,
			Source:           "flatpak",
			Name:             name,
			Ref:              appID,
			Summary:          summary,
			Description:      "",
			VersionInstalled: vInstalled,
			Installed:        true,
			Metadata:         md,
		})
	}
	return items, nil
}

func (p *Provider) ListAll(ctx context.Context, opts providers.ListOptions) (model.Page, error) {
	ctx, cancel := context.WithTimeout(ctx, p.timeoutCatalog)
	defer cancel()

	remote := strings.TrimSpace(opts.Remote)
	configured, err := p.listRemotes(ctx)
	if err != nil {
		return model.Page{}, err
	}
	if len(configured) == 0 {
		return model.Page{}, fmt.Errorf("no flatpak remotes configured")
	}

	var remotes []string
	switch remote {
	case "":
		// default: prefer flathub if present
		chosen := configured[0]
		for _, r := range configured {
			if r == "flathub" {
				chosen = r
				break
			}
		}
		remotes = []string{chosen}
	case "all":
		remotes = configured
	default:
		found := false
		for _, r := range configured {
			if r == remote {
				found = true
				break
			}
		}
		if !found {
			return model.Page{}, fmt.Errorf("flatpak remote %q not found", remote)
		}
		remotes = []string{remote}
	}

	items := make([]model.Package, 0, 2048)
	for _, r := range remotes {
		args := []string{"remote-ls", r, "--app", "--columns=application,name,description,version,branch,ref"}
		out, err := exec.CommandContext(ctx, p.bin, args...).CombinedOutput()
		if err != nil {
			if remote != "all" {
				return model.Page{}, fmt.Errorf("flatpak remote-ls %s: %w: %s", r, err, strings.TrimSpace(string(out)))
			}
			// best-effort: skip remote for remote=all
			continue
		}
		rows := parseColumnsTSV(out)
		for _, row := range rows {
			appID := at(row, 0)
			name := at(row, 1)
			summary := at(row, 2)
			ver := at(row, 3)
			branch := at(row, 4)
			ref := at(row, 5)
			if appID == "" {
				continue
			}
			if name == "" {
				name = appID
			}
			var vAvailable *string
			if ver != "" {
				vv := ver
				vAvailable = &vv
			}
			md := map[string]any{"remote": r}
			if branch != "" {
				md["branch"] = branch
			}
			if ref != "" {
				md["ref"] = ref
			}
			items = append(items, model.Package{
				ID:               appID,
				Source:           "flatpak",
				Name:             name,
				Ref:              appID,
				Summary:          summary,
				Description:      "",
				VersionAvailable: vAvailable,
				Installed:        false,
				Metadata:         md,
			})
		}
	}

	// client-side filtering for q/prefix
	q := strings.ToLower(strings.TrimSpace(opts.Q))
	if q != "" {
		filtered := items[:0]
		for _, it := range items {
			hay := strings.ToLower(it.Name + " " + it.Summary + " " + it.Ref)
			if strings.Contains(hay, q) {
				filtered = append(filtered, it)
			}
		}
		items = filtered
	}

	total := len(items)
	slice := applyLimitOffset(items, opts.Limit, opts.Offset)
	t := total
	return model.Page{Items: slice, TotalApprox: &t}, nil
}

func (p *Provider) listRemotes(ctx context.Context) ([]string, error) {
	out, err := exec.CommandContext(ctx, p.bin, "remotes", "--columns=name").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("flatpak remotes: %w: %s", err, strings.TrimSpace(string(out)))
	}
	rows := parseColumnsTSV(out)
	res := make([]string, 0, len(rows))
	for _, r := range rows {
		name := strings.TrimSpace(at(r, 0))
		if name != "" {
			res = append(res, name)
		}
	}
	return res, nil
}

func pkgFromInfo(appID string, kv map[string]string) model.Package {
	name := kv["Name"]
	if name == "" {
		name = appID
	}
	version := kv["Version"]
	branch := kv["Branch"]
	origin := kv["Origin"]
	comment := kv["Comment"]
	description := kv["Description"]
	homepage := kv["Homepage"]
	license := kv["License"]

	var vAvailable *string
	if version != "" {
		vv := version
		vAvailable = &vv
	}
	var hp *string
	if homepage != "" {
		v := homepage
		hp = &v
	}
	var lic *string
	if license != "" {
		v := license
		lic = &v
	}

	if description == "" {
		description = comment
	}

	md := map[string]any{}
	if branch != "" {
		md["branch"] = branch
	}
	if origin != "" {
		md["remote"] = origin
	}

	return model.Package{
		ID:               appID,
		Source:           "flatpak",
		Name:             name,
		Ref:              appID,
		Summary:          comment,
		Description:      description,
		VersionAvailable: vAvailable,
		Installed:        false,
		Homepage:         hp,
		License:          lic,
		Metadata:         md,
	}
}

func at(cols []string, i int) string {
	if i < 0 || i >= len(cols) {
		return ""
	}
	return strings.TrimSpace(cols[i])
}

func applyLimitOffset[T any](items []T, limit, offset int) []T {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return []T{}
	}
	if limit <= 0 {
		limit = 50
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end]
}
