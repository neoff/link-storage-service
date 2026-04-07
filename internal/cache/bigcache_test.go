package cache

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neoff/link-storage-service/internal/domain"
)

func newTestCache(t *testing.T) *BigCacheLink {
	t.Helper()
	c, err := NewBigCacheLink(5*time.Minute, time.Minute, 500)
	require.NoError(t, err)
	return c
}

func TestBigCacheLink_SetAndGet(t *testing.T) {
	c := newTestCache(t)
	ctx := context.Background()

	link := &domain.Link{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		Visits:      5,
	}

	err := c.Set(ctx, link)
	require.NoError(t, err)

	got, err := c.Get(ctx, "abc123")
	require.NoError(t, err)
	assert.Equal(t, "abc123", got.ShortCode)
	assert.Equal(t, "https://example.com", got.OriginalURL)
	assert.Equal(t, int64(5), got.Visits)
}

func TestBigCacheLink_Get_NotFound(t *testing.T) {
	c := newTestCache(t)

	_, err := c.Get(context.Background(), "notexist")
	assert.Error(t, err)
}

func TestBigCacheLink_Delete(t *testing.T) {
	c := newTestCache(t)
	ctx := context.Background()

	link := &domain.Link{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
	}

	err := c.Set(ctx, link)
	require.NoError(t, err)

	err = c.Delete(ctx, "abc123")
	require.NoError(t, err)

	_, err = c.Get(ctx, "abc123")
	assert.Error(t, err)
}

func TestBigCacheLink_Overwrite(t *testing.T) {
	c := newTestCache(t)
	ctx := context.Background()

	link := &domain.Link{
		ShortCode:   "abc123",
		OriginalURL: "https://old.com",
		Visits:      1,
	}
	err := c.Set(ctx, link)
	require.NoError(t, err)

	link.OriginalURL = "https://new.com"
	link.Visits = 10
	err = c.Set(ctx, link)
	require.NoError(t, err)

	got, err := c.Get(ctx, "abc123")
	require.NoError(t, err)
	assert.Equal(t, "https://new.com", got.OriginalURL)
	assert.Equal(t, int64(10), got.Visits)
}
