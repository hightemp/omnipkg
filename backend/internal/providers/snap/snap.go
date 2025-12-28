package snap

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"omnipkg/backend/internal/model"
	"omnipkg/backend/internal/providers"
	"omnipkg/backend/internal/snapd"
)

type Provider struct {
	c *snapd.Client
}

func New(c *snapd.Client) *Provider { return &Provider{c: c} }

func (p *Provider) Source() string { return "snap" }

func (p *Provider) Search(ctx context.Context, query string, opts providers.SearchOptions) ([]model.Package, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, errors.New("empty query")
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	res, err := p.c.Find(ctx, snapd.FindOptions{Q: q, Scope: "wide"})
	if err != nil {
		res, err = p.c.Find(ctx, snapd.FindOptions{Q: q})
		if err != nil {
			return nil, err
		}
	}
	items := make([]model.Package, 0, len(res))
	for _, it := range res {
		items = append(items, toPackage(it))
	}
	return applyLimitOffset(items, opts.Limit, opts.Offset), nil
}

func (p *Provider) Get(ctx context.Context, ref string) (model.Package, error) {
	name := strings.TrimSpace(ref)
	if name == "" {
		return model.Package{}, errors.New("empty ref")
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	res, err := p.c.Find(ctx, snapd.FindOptions{Name: name, Scope: "wide"})
	if err != nil {
		res, err = p.c.Find(ctx, snapd.FindOptions{Name: name})
	}
	if err == nil && len(res) == 0 {
		res, err = p.c.Find(ctx, snapd.FindOptions{Q: name, Scope: "wide"})
		if err != nil {
			res, err = p.c.Find(ctx, snapd.FindOptions{Q: name})
		}
	}
	if err != nil {
		return model.Package{}, err
	}
	if len(res) == 0 {
		return model.Package{}, fmt.Errorf("snap not found")
	}
	return toPackage(res[0]), nil
}

func (p *Provider) ListInstalled(ctx context.Context, _ providers.ListOptions) ([]model.Package, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	res, err := p.c.Installed(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]model.Package, 0, len(res))
	for _, it := range res {
		pkg := toPackage(it)
		pkg.Installed = true
		if it.Version != "" {
			v := it.Version
			pkg.VersionInstalled = &v
		}
		items = append(items, pkg)
	}
	return items, nil
}

func (p *Provider) ListAll(ctx context.Context, opts providers.ListOptions) (model.Page, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	prefix := strings.TrimSpace(opts.Prefix)
	section := strings.TrimSpace(opts.Section)
	q := strings.TrimSpace(opts.Q)

	fo := snapd.FindOptions{Scope: "wide"}
	if q != "" {
		fo.Q = q
	}
	if section != "" {
		fo.Section = section
	}
	if prefix != "" {
		fo.Name = strings.ToLower(prefix) + "*"
	}

	res, err := p.c.Find(ctx, fo)
	if err != nil {
		fo.Scope = ""
		res, err = p.c.Find(ctx, fo)
	}
	if err != nil && prefix != "" {
		fo.Name = ""
		if fo.Q == "" {
			fo.Q = prefix
		}
		res, err = p.c.Find(ctx, fo)
	}
	if err != nil {
		return model.Page{}, err
	}
	items := make([]model.Package, 0, len(res))
	for _, it := range res {
		items = append(items, toPackage(it))
	}
	if prefix != "" {
		prefixLower := strings.ToLower(prefix)
		filtered := items[:0]
		for _, it := range items {
			if strings.HasPrefix(strings.ToLower(it.Name), prefixLower) {
				filtered = append(filtered, it)
			}
		}
		items = filtered
	}
	// snapd doesn't provide deterministic paging for find; do client-side.
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	total := len(items)
	slice := applyLimitOffset(items, opts.Limit, opts.Offset)
	t := total
	return model.Page{Items: slice, TotalApprox: &t}, nil
}

func toPackage(it snapd.Snap) model.Package {
	name := it.Name
	if name == "" {
		name = it.Title
	}
	if name == "" {
		name = it.SnapID
	}

	id := it.SnapID
	if id == "" {
		id = it.Name
	}

	var vAvail *string
	if it.Version != "" {
		v := it.Version
		vAvail = &v
	}

	var homepage *string
	if it.Website != "" {
		v := it.Website
		homepage = &v
	}

	var publisher *string
	if it.Publisher.DisplayName != "" {
		v := it.Publisher.DisplayName
		publisher = &v
	} else if it.Publisher.Username != "" {
		v := it.Publisher.Username
		publisher = &v
	}

	var iconURL *string
	if it.Icon != "" {
		v := it.Icon
		iconURL = &v
	}

	md := map[string]any{}
	if it.Channel != "" {
		md["channel"] = it.Channel
	}
	if it.Confinement != "" {
		md["confinement"] = it.Confinement
	}
	if it.CommonIDs != nil && len(it.CommonIDs) > 0 {
		md["commonIds"] = it.CommonIDs
	}
	if it.Channels != nil {
		md["channels"] = it.Channels
	}

	return model.Package{
		ID:               id,
		Source:           "snap",
		Name:             it.Name,
		Ref:              it.Name,
		Summary:          it.Summary,
		Description:      it.Description,
		VersionAvailable: vAvail,
		Homepage:         homepage,
		Publisher:        publisher,
		Metadata:         md,
		IconURL:          iconURL,
	}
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
