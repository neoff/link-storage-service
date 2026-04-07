package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neoff/link-storage-service/internal/domain"
	"github.com/neoff/link-storage-service/internal/mock"
)

func newTestUseCase(repo *mock.LinkRepository, cache *mock.LinkCache) *LinkUseCase {
	return NewLinkUseCase(repo, cache)
}

func TestCreate_Success(t *testing.T) {
	var savedLink *domain.Link

	repo := &mock.LinkRepository{
		CreateFn: func(_ context.Context, link *domain.Link) error {
			savedLink = link
			return nil
		},
	}
	cache := &mock.LinkCache{
		SetFn: func(_ context.Context, link *domain.Link) error {
			return nil
		},
	}

	uc := newTestUseCase(repo, cache)
	shortCode, err := uc.Create(context.Background(), "https://example.com")

	require.NoError(t, err)
	assert.Len(t, shortCode, shortCodeLength)
	assert.Equal(t, "https://example.com", savedLink.OriginalURL)
	assert.Equal(t, shortCode, savedLink.ShortCode)
}

func TestCreate_RepoError(t *testing.T) {
	repo := &mock.LinkRepository{
		CreateFn: func(_ context.Context, _ *domain.Link) error {
			return errors.New("db error")
		},
	}
	cache := &mock.LinkCache{}

	uc := newTestUseCase(repo, cache)
	_, err := uc.Create(context.Background(), "https://example.com")

	assert.EqualError(t, err, "db error")
}

func TestCreate_CacheErrorDoesNotFail(t *testing.T) {
	repo := &mock.LinkRepository{
		CreateFn: func(_ context.Context, _ *domain.Link) error {
			return nil
		},
	}
	cache := &mock.LinkCache{
		SetFn: func(_ context.Context, _ *domain.Link) error {
			return errors.New("cache error")
		},
	}

	uc := newTestUseCase(repo, cache)
	shortCode, err := uc.Create(context.Background(), "https://example.com")

	require.NoError(t, err)
	assert.Len(t, shortCode, shortCodeLength)
}

func TestGetByShortCode_CacheHit(t *testing.T) {
	cachedLink := &domain.Link{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		Visits:      5,
	}

	repo := &mock.LinkRepository{
		IncrementVisitsFn: func(_ context.Context, _ string) error {
			return nil
		},
	}
	cache := &mock.LinkCache{
		GetFn: func(_ context.Context, shortCode string) (*domain.Link, error) {
			return cachedLink, nil
		},
		SetFn: func(_ context.Context, _ *domain.Link) error {
			return nil
		},
	}

	uc := newTestUseCase(repo, cache)
	link, err := uc.GetByShortCode(context.Background(), "abc123")

	require.NoError(t, err)
	assert.Equal(t, "https://example.com", link.OriginalURL)
	assert.Equal(t, int64(6), link.Visits)
}

func TestGetByShortCode_CacheMiss(t *testing.T) {
	dbLink := &domain.Link{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		Visits:      10,
	}

	repo := &mock.LinkRepository{
		IncrementVisitsFn: func(_ context.Context, _ string) error {
			return nil
		},
		GetByShortCodeFn: func(_ context.Context, _ string) (*domain.Link, error) {
			return dbLink, nil
		},
	}
	cache := &mock.LinkCache{
		GetFn: func(_ context.Context, _ string) (*domain.Link, error) {
			return nil, errors.New("not found")
		},
		SetFn: func(_ context.Context, _ *domain.Link) error {
			return nil
		},
	}

	uc := newTestUseCase(repo, cache)
	link, err := uc.GetByShortCode(context.Background(), "abc123")

	require.NoError(t, err)
	assert.Equal(t, "https://example.com", link.OriginalURL)
	assert.Equal(t, int64(10), link.Visits)
}

func TestGetByShortCode_NotFound(t *testing.T) {
	repo := &mock.LinkRepository{
		IncrementVisitsFn: func(_ context.Context, _ string) error {
			return domain.ErrLinkNotFound
		},
	}
	cache := &mock.LinkCache{
		GetFn: func(_ context.Context, _ string) (*domain.Link, error) {
			return nil, errors.New("not found")
		},
	}

	uc := newTestUseCase(repo, cache)
	_, err := uc.GetByShortCode(context.Background(), "notexist")

	assert.ErrorIs(t, err, domain.ErrLinkNotFound)
}

func TestList_Success(t *testing.T) {
	links := []domain.Link{
		{ShortCode: "aaa", OriginalURL: "https://1.com"},
		{ShortCode: "bbb", OriginalURL: "https://2.com"},
	}

	repo := &mock.LinkRepository{
		ListFn: func(_ context.Context, limit, offset int) ([]domain.Link, error) {
			assert.Equal(t, 10, limit)
			assert.Equal(t, 0, offset)
			return links, nil
		},
	}
	cache := &mock.LinkCache{}

	uc := newTestUseCase(repo, cache)
	result, err := uc.List(context.Background(), 10, 0)

	require.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestDelete_Success(t *testing.T) {
	repo := &mock.LinkRepository{
		DeleteFn: func(_ context.Context, shortCode string) error {
			assert.Equal(t, "abc123", shortCode)
			return nil
		},
	}
	cache := &mock.LinkCache{
		DeleteFn: func(_ context.Context, shortCode string) error {
			return nil
		},
	}

	uc := newTestUseCase(repo, cache)
	err := uc.Delete(context.Background(), "abc123")

	assert.NoError(t, err)
}

func TestDelete_NotFound(t *testing.T) {
	repo := &mock.LinkRepository{
		DeleteFn: func(_ context.Context, _ string) error {
			return domain.ErrLinkNotFound
		},
	}
	cache := &mock.LinkCache{}

	uc := newTestUseCase(repo, cache)
	err := uc.Delete(context.Background(), "notexist")

	assert.ErrorIs(t, err, domain.ErrLinkNotFound)
}

func TestGetStats_CacheHit(t *testing.T) {
	cachedLink := &domain.Link{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		Visits:      42,
		CreatedAt:   time.Now(),
	}

	repo := &mock.LinkRepository{}
	cache := &mock.LinkCache{
		GetFn: func(_ context.Context, _ string) (*domain.Link, error) {
			return cachedLink, nil
		},
	}

	uc := newTestUseCase(repo, cache)
	link, err := uc.GetStats(context.Background(), "abc123")

	require.NoError(t, err)
	assert.Equal(t, int64(42), link.Visits)
}

func TestGetStats_CacheMiss(t *testing.T) {
	dbLink := &domain.Link{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		Visits:      42,
	}

	repo := &mock.LinkRepository{
		GetByShortCodeFn: func(_ context.Context, _ string) (*domain.Link, error) {
			return dbLink, nil
		},
	}
	cache := &mock.LinkCache{
		GetFn: func(_ context.Context, _ string) (*domain.Link, error) {
			return nil, errors.New("miss")
		},
		SetFn: func(_ context.Context, _ *domain.Link) error {
			return nil
		},
	}

	uc := newTestUseCase(repo, cache)
	link, err := uc.GetStats(context.Background(), "abc123")

	require.NoError(t, err)
	assert.Equal(t, int64(42), link.Visits)
}

func TestGenerateShortCode(t *testing.T) {
	codes := make(map[string]bool)
	for i := 0; i < 100; i++ {
		code, err := generateShortCode()
		require.NoError(t, err)
		assert.Len(t, code, shortCodeLength)
		assert.False(t, codes[code], "duplicate short code generated: %s", code)
		codes[code] = true

		for _, c := range code {
			assert.Contains(t, alphabet, string(c))
		}
	}
}
