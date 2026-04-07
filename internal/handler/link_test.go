package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neoff/link-storage-service/internal/domain"
	"github.com/neoff/link-storage-service/internal/mock"
	"github.com/neoff/link-storage-service/internal/usecase"
)

func setupRouter(repo *mock.LinkRepository, cache *mock.LinkCache) *http.ServeMux {
	uc := usecase.NewLinkUseCase(repo, cache)
	h := NewLinkHandler(uc)
	return NewRouter(h)
}

func TestHandler_Create_Success(t *testing.T) {
	repo := &mock.LinkRepository{
		CreateFn: func(_ context.Context, _ *domain.Link) error {
			return nil
		},
	}
	cache := &mock.LinkCache{
		SetFn: func(_ context.Context, _ *domain.Link) error {
			return nil
		},
	}

	router := setupRouter(repo, cache)
	body := `{"url": "https://example.com/long"}`

	req := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var resp createResponse
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Len(t, resp.ShortCode, 6)
}

func TestHandler_Create_EmptyURL(t *testing.T) {
	router := setupRouter(&mock.LinkRepository{}, &mock.LinkCache{})

	body := `{"url": ""}`
	req := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_Create_InvalidJSON(t *testing.T) {
	router := setupRouter(&mock.LinkRepository{}, &mock.LinkCache{})

	req := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandler_Get_Success(t *testing.T) {
	link := &domain.Link{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com/long",
		Visits:      5,
	}

	repo := &mock.LinkRepository{
		IncrementVisitsFn: func(_ context.Context, _ string) error {
			return nil
		},
		GetByShortCodeFn: func(_ context.Context, _ string) (*domain.Link, error) {
			return link, nil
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

	router := setupRouter(repo, cache)
	req := httptest.NewRequest(http.MethodGet, "/links/abc123", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp getResponse
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/long", resp.URL)
	assert.Equal(t, int64(5), resp.Visits)
}

func TestHandler_Get_NotFound(t *testing.T) {
	repo := &mock.LinkRepository{
		IncrementVisitsFn: func(_ context.Context, _ string) error {
			return domain.ErrLinkNotFound
		},
	}
	cache := &mock.LinkCache{
		GetFn: func(_ context.Context, _ string) (*domain.Link, error) {
			return nil, errors.New("miss")
		},
	}

	router := setupRouter(repo, cache)
	req := httptest.NewRequest(http.MethodGet, "/links/notexist", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestHandler_List_Success(t *testing.T) {
	links := []domain.Link{
		{ShortCode: "aaa", OriginalURL: "https://1.com"},
		{ShortCode: "bbb", OriginalURL: "https://2.com"},
	}

	repo := &mock.LinkRepository{
		ListFn: func(_ context.Context, _, _ int) ([]domain.Link, error) {
			return links, nil
		},
	}
	cache := &mock.LinkCache{}

	router := setupRouter(repo, cache)
	req := httptest.NewRequest(http.MethodGet, "/links?limit=10&offset=0", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp []domain.Link
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Len(t, resp, 2)
}

func TestHandler_List_DefaultPagination(t *testing.T) {
	repo := &mock.LinkRepository{
		ListFn: func(_ context.Context, limit, offset int) ([]domain.Link, error) {
			assert.Equal(t, 20, limit)
			assert.Equal(t, 0, offset)
			return []domain.Link{}, nil
		},
	}
	cache := &mock.LinkCache{}

	router := setupRouter(repo, cache)
	req := httptest.NewRequest(http.MethodGet, "/links", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestHandler_Delete_Success(t *testing.T) {
	repo := &mock.LinkRepository{
		DeleteFn: func(_ context.Context, _ string) error {
			return nil
		},
	}
	cache := &mock.LinkCache{
		DeleteFn: func(_ context.Context, _ string) error {
			return nil
		},
	}

	router := setupRouter(repo, cache)
	req := httptest.NewRequest(http.MethodDelete, "/links/abc123", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestHandler_Delete_NotFound(t *testing.T) {
	repo := &mock.LinkRepository{
		DeleteFn: func(_ context.Context, _ string) error {
			return domain.ErrLinkNotFound
		},
	}
	cache := &mock.LinkCache{}

	router := setupRouter(repo, cache)
	req := httptest.NewRequest(http.MethodDelete, "/links/notexist", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestHandler_Stats_Success(t *testing.T) {
	now := time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC)
	link := &domain.Link{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		Visits:      15,
		CreatedAt:   now,
	}

	repo := &mock.LinkRepository{
		GetByShortCodeFn: func(_ context.Context, _ string) (*domain.Link, error) {
			return link, nil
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

	router := setupRouter(repo, cache)
	req := httptest.NewRequest(http.MethodGet, "/links/abc123/stats", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp statsResponse
	err := json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	assert.Equal(t, "abc123", resp.ShortCode)
	assert.Equal(t, "https://example.com", resp.URL)
	assert.Equal(t, int64(15), resp.Visits)
	assert.Equal(t, "2025-01-15T10:30:00Z", resp.CreatedAt)
}

func TestHandler_Stats_NotFound(t *testing.T) {
	repo := &mock.LinkRepository{
		GetByShortCodeFn: func(_ context.Context, _ string) (*domain.Link, error) {
			return nil, domain.ErrLinkNotFound
		},
	}
	cache := &mock.LinkCache{
		GetFn: func(_ context.Context, _ string) (*domain.Link, error) {
			return nil, errors.New("miss")
		},
	}

	router := setupRouter(repo, cache)
	req := httptest.NewRequest(http.MethodGet, "/links/notexist/stats", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}
