package providers

import (
	"context"

	"omnipkg/backend/internal/model"
)

type SearchOptions struct {
	Limit  int
	Offset int
}

type ListOptions struct {
	Limit   int
	Offset  int
	Q       string
	Prefix  string
	Remote  string
	Section string
}

type Provider interface {
	Source() string

	Search(ctx context.Context, query string, opts SearchOptions) ([]model.Package, error)
	Get(ctx context.Context, ref string) (model.Package, error)
	ListInstalled(ctx context.Context, opts ListOptions) ([]model.Package, error)
	ListAll(ctx context.Context, opts ListOptions) (model.Page, error)
}
