package snapd

import (
	"context"
	"fmt"
	"net/url"
)

func (c *Client) Find(ctx context.Context, opt FindOptions) ([]Snap, error) {
	q := url.Values{}
	if opt.Q != "" {
		q.Set("q", opt.Q)
	}
	if opt.Name != "" {
		q.Set("name", opt.Name)
	}
	if opt.Section != "" {
		q.Set("section", opt.Section)
	}
	if opt.Scope != "" {
		q.Set("scope", opt.Scope)
	}

	path := "/v2/find"
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}

	var out []Snap
	if err := c.doJSON(ctx, "GET", path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) Sections(ctx context.Context) ([]string, error) {
	var out []string
	if err := c.doJSON(ctx, "GET", "/v2/sections", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) Installed(ctx context.Context) ([]Snap, error) {
	var out []Snap
	if err := c.doJSON(ctx, "GET", "/v2/snaps", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

type apiEnvelope struct {
	Type   string `json:"type"`
	Status int    `json:"status-code"`
	Result any    `json:"result"`
	Error  *struct {
		Message string `json:"message"`
		Kind    string `json:"kind"`
		Value   any    `json:"value"`
	} `json:"error"`
}

func (e apiEnvelope) err() error {
	if e.Status >= 200 && e.Status < 300 {
		return nil
	}
	if e.Error != nil {
		return fmt.Errorf("snapd error: %s (%s)", e.Error.Message, e.Error.Kind)
	}
	return fmt.Errorf("snapd status %d", e.Status)
}
