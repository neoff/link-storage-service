package domain

import "context"

type LinkRepository interface {
	Create(ctx context.Context, link *Link) error
	GetByShortCode(ctx context.Context, shortCode string) (*Link, error)
	List(ctx context.Context, limit, offset int) ([]Link, error)
	Delete(ctx context.Context, shortCode string) error
	IncrementVisits(ctx context.Context, shortCode string) error
}
