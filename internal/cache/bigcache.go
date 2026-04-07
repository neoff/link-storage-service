package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/allegro/bigcache/v3"
	log "github.com/neoff/glogi"

	"github.com/neoff/link-storage-service/internal/domain"
)

type BigCacheLink struct {
	cache *bigcache.BigCache
}

func NewBigCacheLink(ttl time.Duration, cleanupInterval time.Duration, maxEntrySize int) (*BigCacheLink, error) {
	cfg := bigcache.DefaultConfig(ttl)
	cfg.CleanWindow = cleanupInterval
	cfg.MaxEntrySize = maxEntrySize
	cfg.Verbose = false

	c, err := bigcache.New(context.Background(), cfg)
	if err != nil {
		return nil, err
	}

	log.Info("cache initialized", "ttl", ttl, "cleanup", cleanupInterval)
	return &BigCacheLink{cache: c}, nil
}

func (c *BigCacheLink) Get(_ context.Context, shortCode string) (*domain.Link, error) {
	data, err := c.cache.Get(shortCode)
	if err != nil {
		return nil, err
	}

	var link domain.Link
	if err := json.Unmarshal(data, &link); err != nil {
		return nil, err
	}

	return &link, nil
}

func (c *BigCacheLink) Set(_ context.Context, link *domain.Link) error {
	data, err := json.Marshal(link)
	if err != nil {
		return err
	}
	return c.cache.Set(link.ShortCode, data)
}

func (c *BigCacheLink) Delete(_ context.Context, shortCode string) error {
	return c.cache.Delete(shortCode)
}
