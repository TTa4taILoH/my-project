package main

import (
	"context"
	"github.com/TTa4taILoH/my-project/backend/internal/config"
	"github.com/TTa4taILoH/my-project/backend/internal/db"
	"github.com/TTa4taILoH/my-project/backend/internal/db/sqlcgen"
	"github.com/TTa4taILoH/my-project/backend/internal/handler"
	"github.com/TTa4taILoH/my-project/backend/internal/storage"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection: %v", err)
	}
	defer pool.Close()
	files, err := storage.New(cfg.MinioEndpoint, cfg.MinioPublicEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioBucket, cfg.MinioUseSSL)
	if err != nil {
		log.Fatalf("minio connection: %v", err)
	}
	h := &handler.Handler{
		DB:        pool,
		Queries:   sqlcgen.New(pool),
		JWTSecret: cfg.JWTSecret,
		Files:     files,
		MaxUpload: cfg.MaxUploadMB * 1024 * 1024,
	}
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: h.Router(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		log.Printf("API listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdown, c := context.WithTimeout(context.Background(), 10*time.Second)
	defer c()
	if err := srv.Shutdown(shutdown); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
