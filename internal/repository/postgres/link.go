package postgres

import (
	"context"
	"errors"

	"github.com/neoff/link-storage-service/internal/domain"
	"gorm.io/gorm"
)

type LinkRepository struct {
	db *gorm.DB
}

func NewLinkRepository(db *gorm.DB) *LinkRepository {
	return &LinkRepository{db: db}
}

func (r *LinkRepository) Create(ctx context.Context, link *domain.Link) error {
	return r.db.WithContext(ctx).Create(link).Error
}

func (r *LinkRepository) GetByShortCode(ctx context.Context, shortCode string) (*domain.Link, error) {
	var link domain.Link
	err := r.db.WithContext(ctx).Where("short_code = ?", shortCode).First(&link).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrLinkNotFound
		}
		return nil, err
	}
	return &link, nil
}

func (r *LinkRepository) List(ctx context.Context, limit, offset int) ([]domain.Link, error) {
	var links []domain.Link
	err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&links).Error
	return links, err
}

func (r *LinkRepository) Delete(ctx context.Context, shortCode string) error {
	result := r.db.WithContext(ctx).Where("short_code = ?", shortCode).Delete(&domain.Link{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrLinkNotFound
	}
	return nil
}

func (r *LinkRepository) IncrementVisits(ctx context.Context, shortCode string) error {
	result := r.db.WithContext(ctx).
		Model(&domain.Link{}).
		Where("short_code = ?", shortCode).
		UpdateColumn("visits", gorm.Expr("visits + 1"))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrLinkNotFound
	}
	return nil
}
