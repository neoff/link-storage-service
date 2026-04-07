package mock

import (
	"context"

	"github.com/neoff/link-storage-service/internal/domain"
)

type LinkRepository struct {
	CreateFn          func(ctx context.Context, link *domain.Link) error
	GetByShortCodeFn  func(ctx context.Context, shortCode string) (*domain.Link, error)
	ListFn            func(ctx context.Context, limit, offset int) ([]domain.Link, error)
	DeleteFn          func(ctx context.Context, shortCode string) error
	IncrementVisitsFn func(ctx context.Context, shortCode string) error
}

func (m *LinkRepository) Create(ctx context.Context, link *domain.Link) error {
	return m.CreateFn(ctx, link)
}

func (m *LinkRepository) GetByShortCode(ctx context.Context, shortCode string) (*domain.Link, error) {
	return m.GetByShortCodeFn(ctx, shortCode)
}

func (m *LinkRepository) List(ctx context.Context, limit, offset int) ([]domain.Link, error) {
	return m.ListFn(ctx, limit, offset)
}

func (m *LinkRepository) Delete(ctx context.Context, shortCode string) error {
	return m.DeleteFn(ctx, shortCode)
}

func (m *LinkRepository) IncrementVisits(ctx context.Context, shortCode string) error {
	return m.IncrementVisitsFn(ctx, shortCode)
}
