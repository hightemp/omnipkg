package app

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"omnipkg/backend/internal/model"
	"omnipkg/backend/internal/providers"
)

type InstalledIndex struct {
	mu       sync.RWMutex
	bySource map[string]map[string]string
	expires  map[string]time.Time
	ttl      time.Duration
}

func NewInstalledIndex(ttl time.Duration) *InstalledIndex {
	if ttl <= 0 {
		ttl = 15 * time.Second
	}
	return &InstalledIndex{
		bySource: map[string]map[string]string{},
		expires:  map[string]time.Time{},
		ttl:      ttl,
	}
}

type App struct {
	Providers map[string]providers.Provider
	installed *InstalledIndex
}

func New(ps []providers.Provider) *App {
	m := map[string]providers.Provider{}
	for _, p := range ps {
		if p == nil {
			continue
		}
		m[p.Source()] = p
	}
	return &App{Providers: m, installed: NewInstalledIndex(15 * time.Second)}
}

func (a *App) provider(source string) (providers.Provider, bool) {
	p, ok := a.Providers[source]
	return p, ok
}

func (a *App) refreshInstalled(ctx context.Context, source string) (map[string]string, error) {
	now := time.Now()
	a.installed.mu.RLock()
	exp, okExp := a.installed.expires[source]
	idx, okIdx := a.installed.bySource[source]
	a.installed.mu.RUnlock()
	if okExp && okIdx && now.Before(exp) {
		return idx, nil
	}

	p, ok := a.provider(source)
	if !ok {
		return nil, errors.New("provider not found")
	}
	items, err := p.ListInstalled(ctx, providers.ListOptions{})
	if err != nil {
		return nil, err
	}
	newIdx := map[string]string{}
	for _, it := range items {
		if it.Ref == "" {
			continue
		}
		v := ""
		if it.VersionInstalled != nil {
			v = *it.VersionInstalled
		}
		newIdx[it.Ref] = v
	}
	a.installed.mu.Lock()
	a.installed.bySource[source] = newIdx
	a.installed.expires[source] = now.Add(a.installed.ttl)
	a.installed.mu.Unlock()
	return newIdx, nil
}

func (a *App) Search(ctx context.Context, q string, sources []string, opts providers.SearchOptions) (model.SearchResult, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return model.SearchResult{}, errors.New("empty q")
	}

	used := make([]string, 0, 3)
	items := make([]model.Package, 0, 64)

	if len(sources) == 0 {
		for src := range a.Providers {
			sources = append(sources, src)
		}
		sort.Strings(sources)
	}

	for _, src := range sources {
		p, ok := a.provider(src)
		if !ok {
			continue
		}
		used = append(used, src)

		res, err := p.Search(ctx, q, opts)
		if err != nil {
			continue
		}

		idx, _ := a.refreshInstalled(ctx, src)
		for i := range res {
			if v, ok := idx[res[i].Ref]; ok {
				res[i].Installed = true
				if v != "" {
					vv := v
					res[i].VersionInstalled = &vv
				}
			}
		}
		items = append(items, res...)
	}

	return model.SearchResult{Items: items, SourcesUsed: used}, nil
}

func (a *App) Get(ctx context.Context, source, ref string) (model.Package, error) {
	p, ok := a.provider(source)
	if !ok {
		return model.Package{}, errors.New("provider not found")
	}
	pkg, err := p.Get(ctx, ref)
	if err != nil {
		return model.Package{}, err
	}
	idx, _ := a.refreshInstalled(ctx, source)
	if v, ok := idx[pkg.Ref]; ok {
		pkg.Installed = true
		if v != "" {
			vv := v
			pkg.VersionInstalled = &vv
		}
	}
	return pkg, nil
}

func (a *App) Installed(ctx context.Context, sources []string, opts providers.ListOptions) (model.SearchResult, error) {
	used := make([]string, 0, 3)
	items := make([]model.Package, 0, 256)

	if len(sources) == 0 {
		for src := range a.Providers {
			sources = append(sources, src)
		}
		sort.Strings(sources)
	}

	q := strings.ToLower(strings.TrimSpace(opts.Q))

	for _, src := range sources {
		p, ok := a.provider(src)
		if !ok {
			continue
		}
		used = append(used, src)
		res, err := p.ListInstalled(ctx, opts)
		if err != nil {
			continue
		}
		for _, it := range res {
			if q != "" {
				hay := strings.ToLower(it.Name + " " + it.Summary)
				if !strings.Contains(hay, q) {
					continue
				}
			}
			it.Installed = true
			items = append(items, it)
		}
	}
	return model.SearchResult{Items: applyLimitOffset(items, opts.Limit, opts.Offset), SourcesUsed: used}, nil
}

func (a *App) Catalog(ctx context.Context, source string, opts providers.ListOptions) (model.Page, error) {
	p, ok := a.provider(source)
	if !ok {
		return model.Page{}, errors.New("provider not found")
	}
	page, err := p.ListAll(ctx, opts)
	if err != nil {
		return model.Page{}, err
	}
	idx, _ := a.refreshInstalled(ctx, source)
	for i := range page.Items {
		if v, ok := idx[page.Items[i].Ref]; ok {
			page.Items[i].Installed = true
			if v != "" {
				vv := v
				page.Items[i].VersionInstalled = &vv
			}
		}
	}
	return page, nil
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
