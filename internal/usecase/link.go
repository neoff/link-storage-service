package usecase

import (
	"context"
	"crypto/rand"
	"math/big"

	log "github.com/neoff/glogi"

	"github.com/neoff/link-storage-service/internal/domain"
)

const (
	shortCodeLength = 6
	alphabet        = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

type LinkUseCase struct {
	repo  domain.LinkRepository
	cache domain.LinkCache
}

func NewLinkUseCase(repo domain.LinkRepository, cache domain.LinkCache) *LinkUseCase {
	return &LinkUseCase{repo: repo, cache: cache}
}

func (uc *LinkUseCase) Create(ctx context.Context, originalURL string) (string, error) {
	shortCode, err := generateShortCode()
	if err != nil {
		return "", err
	}

	link := &domain.Link{
		ShortCode:   shortCode,
		OriginalURL: originalURL,
	}

	if err := uc.repo.Create(ctx, link); err != nil {
		return "", err
	}

	if err := uc.cache.Set(ctx, link); err != nil {
		log.Warn("failed to cache link", "short_code", shortCode, "err", err)
	}

	log.Info("link created", "short_code", shortCode, "url", originalURL)
	return shortCode, nil
}

func (uc *LinkUseCase) GetByShortCode(ctx context.Context, shortCode string) (*domain.Link, error) {
	if link, err := uc.cache.Get(ctx, shortCode); err == nil {
		if err := uc.repo.IncrementVisits(ctx, shortCode); err != nil {
			log.Warn("failed to increment visits", "short_code", shortCode, "err", err)
		}
		link.Visits++

		_ = uc.cache.Set(ctx, link)
		return link, nil
	}

	if err := uc.repo.IncrementVisits(ctx, shortCode); err != nil {
		return nil, err
	}

	link, err := uc.repo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	if err := uc.cache.Set(ctx, link); err != nil {
		log.Warn("failed to cache link", "short_code", shortCode, "err", err)
	}

	return link, nil
}

func (uc *LinkUseCase) List(ctx context.Context, limit, offset int) ([]domain.Link, error) {
	return uc.repo.List(ctx, limit, offset)
}

func (uc *LinkUseCase) Delete(ctx context.Context, shortCode string) error {
	if err := uc.repo.Delete(ctx, shortCode); err != nil {
		return err
	}

	if err := uc.cache.Delete(ctx, shortCode); err != nil {
		log.Warn("failed to delete from cache", "short_code", shortCode, "err", err)
	}

	log.Info("link deleted", "short_code", shortCode)
	return nil
}

func (uc *LinkUseCase) GetStats(ctx context.Context, shortCode string) (*domain.Link, error) {
	if link, err := uc.cache.Get(ctx, shortCode); err == nil {
		return link, nil
	}

	link, err := uc.repo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	if err := uc.cache.Set(ctx, link); err != nil {
		log.Warn("failed to cache link", "short_code", shortCode, "err", err)
	}

	return link, nil
}

func generateShortCode() (string, error) {
	result := make([]byte, shortCodeLength)
	alphabetLen := big.NewInt(int64(len(alphabet)))

	for i := range result {
		n, err := rand.Int(rand.Reader, alphabetLen)
		if err != nil {
			return "", err
		}
		result[i] = alphabet[n.Int64()]
	}
	return string(result), nil
}
