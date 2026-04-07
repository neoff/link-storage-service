package mock

import (
	"context"

	"github.com/neoff/link-storage-service/internal/domain"
)

type LinkCache struct {
	GetFn    func(ctx context.Context, shortCode string) (*domain.Link, error)
	SetFn    func(ctx context.Context, link *domain.Link) error
	DeleteFn func(ctx context.Context, shortCode string) error
}

func (m *LinkCache) Get(ctx context.Context, shortCode string) (*domain.Link, error) {
	return m.GetFn(ctx, shortCode)
}

func (m *LinkCache) Set(ctx context.Context, link *domain.Link) error {
	return m.SetFn(ctx, link)
}

func (m *LinkCache) Delete(ctx context.Context, shortCode string) error {
	return m.DeleteFn(ctx, shortCode)
}
