package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	log "github.com/neoff/glogi"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/neoff/link-storage-service/internal/cache"
	"github.com/neoff/link-storage-service/internal/config"
	"github.com/neoff/link-storage-service/internal/domain"
	"github.com/neoff/link-storage-service/internal/handler"
	pgRepo "github.com/neoff/link-storage-service/internal/repository/postgres"
	"github.com/neoff/link-storage-service/internal/usecase"
)

func main() {
	defer log.Recover()
	log.Init()

	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.DB.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	log.Info("connected to database", "host", cfg.DB.Host, "db", cfg.DB.DBName)

	if err := db.AutoMigrate(&domain.Link{}); err != nil {
		log.Fatalf("failed to run auto migration: %v", err)
	}
	log.Info("database migration completed")

	linkCache, err := cache.NewBigCacheLink(cfg.Cache.TTL, cfg.Cache.CleanupInterval, cfg.Cache.MaxEntrySize)
	if err != nil {
		log.Fatalf("failed to initialize cache: %v", err)
	}

	repo := pgRepo.NewLinkRepository(db)
	uc := usecase.NewLinkUseCase(repo, linkCache)
	h := handler.NewLinkHandler(uc)
	router := handler.NewRouter(h)

	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("server starting", "port", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}
	log.Info("server stopped")
}
