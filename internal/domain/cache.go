package domain

import "context"

type LinkCache interface {
	Get(ctx context.Context, shortCode string) (*Link, error)
	Set(ctx context.Context, link *Link) error
	Delete(ctx context.Context, shortCode string) error
}
