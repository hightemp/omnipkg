package apt

import (
	"bufio"
	"bytes"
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
	aptCache  string
	dpkgQuery string

	timeoutSearch time.Duration
	timeoutGet    time.Duration
	timeoutList   time.Duration
}

func New(aptCache, dpkgQuery string) *Provider {
	return &Provider{
		aptCache:      aptCache,
		dpkgQuery:     dpkgQuery,
		timeoutSearch: 8 * time.Second,
		timeoutGet:    15 * time.Second,
		timeoutList:   20 * time.Second,
	}
}

func (p *Provider) Source() string { return "apt" }

func (p *Provider) Search(ctx context.Context, query string, opts providers.SearchOptions) ([]model.Package, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, errors.New("empty query")
	}
	ctx, cancel := context.WithTimeout(ctx, p.timeoutSearch)
	defer cancel()

	out, err := exec.CommandContext(ctx, p.aptCache, "search", q).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("apt-cache search: %w: %s", err, strings.TrimSpace(string(out)))
	}

	pkgs := make([]model.Package, 0, 64)
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		name, summary := splitOnce(line, " - ")
		name = strings.TrimSpace(name)
		summary = strings.TrimSpace(summary)
		if name == "" {
			continue
		}
		pkgs = append(pkgs, model.Package{
			ID:          name,
			Source:      "apt",
			Name:        name,
			Ref:         name,
			Summary:     summary,
			Description: "",
			Metadata:    map[string]any{},
		})
	}
	return applyLimitOffset(pkgs, opts.Limit, opts.Offset), nil
}

func (p *Provider) Get(ctx context.Context, ref string) (model.Package, error) {
	pkg := strings.TrimSpace(ref)
	if pkg == "" {
		return model.Package{}, errors.New("empty ref")
	}
	ctx, cancel := context.WithTimeout(ctx, p.timeoutGet)
	defer cancel()

	out, err := exec.CommandContext(ctx, p.aptCache, "show", pkg).CombinedOutput()
	if err != nil {
		return model.Package{}, fmt.Errorf("apt-cache show: %w: %s", err, strings.TrimSpace(string(out)))
	}

	stanzas := parseDebControlStanzas(string(out))
	if len(stanzas) == 0 {
		return model.Package{ID: pkg, Source: "apt", Name: pkg, Ref: pkg, Summary: "", Description: "", Metadata: map[string]any{}}, nil
	}
	s := stanzas[0]

	desc := s["Description"]
	if desc.single == "" && desc.full == "" {
		desc = s["Description-en"]
	}
	summary := firstNonEmpty(desc, "")
	description := desc.full
	if description == "" {
		description = summary
	}

	var versionAvailable *string
	if v := strings.TrimSpace(s["Version"].single); v != "" {
		versionAvailable = &v
	}
	var homepage *string
	if v := strings.TrimSpace(s["Homepage"].single); v != "" {
		homepage = &v
	}
	var publisher *string
	if v := strings.TrimSpace(s["Maintainer"].single); v != "" {
		publisher = &v
	}

	name := pkg
	if v := strings.TrimSpace(s["Package"].single); v != "" {
		name = v
	}

	return model.Package{
		ID:               name,
		Source:           "apt",
		Name:             name,
		Ref:              pkg,
		Summary:          summary,
		Description:      description,
		VersionAvailable: versionAvailable,
		Installed:        false,
		Homepage:         homepage,
		Publisher:        publisher,
		Metadata:         map[string]any{},
	}, nil
}

func (p *Provider) ListInstalled(ctx context.Context, _ providers.ListOptions) ([]model.Package, error) {
	ctx, cancel := context.WithTimeout(ctx, p.timeoutList)
	defer cancel()

	out, err := exec.CommandContext(ctx, p.dpkgQuery, "-W", "--showformat=${Package}\t${Version}\n").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("dpkg-query: %w: %s", err, strings.TrimSpace(string(out)))
	}

	pkgs := make([]model.Package, 0, 256)
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		name := strings.TrimSpace(parts[0])
		if name == "" {
			continue
		}
		var vInstalled *string
		if len(parts) == 2 {
			v := strings.TrimSpace(parts[1])
			if v != "" {
				vInstalled = &v
			}
		}
		pkgs = append(pkgs, model.Package{
			ID:               name,
			Source:           "apt",
			Name:             name,
			Ref:              name,
			Summary:          "",
			Description:      "",
			VersionInstalled: vInstalled,
			Installed:        true,
			Metadata:         map[string]any{},
		})
	}
	return pkgs, nil
}

func (p *Provider) ListAll(ctx context.Context, opts providers.ListOptions) (model.Page, error) {
	// MVP naive implementation: `apt-cache pkgnames` + pagination.
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, p.aptCache, "pkgnames").CombinedOutput()
	if err != nil {
		return model.Page{}, fmt.Errorf("apt-cache pkgnames: %w: %s", err, strings.TrimSpace(string(out)))
	}

	prefix := strings.ToLower(strings.TrimSpace(opts.Prefix))
	q := strings.ToLower(strings.TrimSpace(opts.Q))

	names := make([]string, 0, 4096)
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		name := strings.TrimSpace(sc.Text())
		if name == "" {
			continue
		}
		ln := strings.ToLower(name)
		if prefix != "" && !strings.HasPrefix(ln, prefix) {
			continue
		}
		if q != "" && !strings.Contains(ln, q) {
			continue
		}
		names = append(names, name)
	}

	total := len(names)
	slice := applyLimitOffset(names, opts.Limit, opts.Offset)

	items := make([]model.Package, 0, len(slice))
	for _, name := range slice {
		items = append(items, model.Package{
			ID:          name,
			Source:      "apt",
			Name:        name,
			Ref:         name,
			Summary:     "",
			Description: "",
			Metadata:    map[string]any{},
		})
	}
	t := total
	return model.Page{Items: items, TotalApprox: &t}, nil
}

func splitOnce(s, sep string) (string, string) {
	i := strings.Index(s, sep)
	if i < 0 {
		return s, ""
	}
	return s[:i], s[i+len(sep):]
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
