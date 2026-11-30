package main

import (
	"embed"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"netatlas/internal/api"
	"netatlas/internal/storage"
)

//go:embed web/dist/*
var webAssets embed.FS

func main() {
	addr := env("NETATLAS_ADDR", "127.0.0.1:8080")
	web, err := fs.Sub(webAssets, "web/dist")
	if err != nil {
		slog.Error("load web assets", "error", err)
		os.Exit(1)
	}
	store, err := storage.Open(env("NETATLAS_DB", "netatlas.db"))
	if err != nil {
		slog.Error("open database", "error", err)
		os.Exit(1)
	}
	defer store.Close()
	allowed := strings.Split(env("NETATLAS_ALLOWED_CIDRS", "10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,127.0.0.0/8,169.254.0.0/16"), ",")
	scans, err := api.NewScanManager(store, allowed)
	if err != nil {
		slog.Error("invalid allowed ranges", "error", err)
		os.Exit(1)
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           api.New(web, store, scans),
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("NetAtlas listening", "address", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
