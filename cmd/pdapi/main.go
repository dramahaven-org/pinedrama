package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"pinedrama/internal/pinedrama"
	"shared/httpauth"
	"shared/httpguard"
	"shared/publiccatalog"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	dbPath := strings.TrimSpace(os.Getenv("PINEDRAMA_DB"))
	if dbPath == "" {
		dbPath = "pinedrama.db"
	}
	store, err := publiccatalog.Open(dbPath)
	if err != nil {
		log.Error("open catalog", "error", err)
		os.Exit(1)
	}
	defer store.Close()
	client := &pinedrama.Client{}
	if !strings.EqualFold(strings.TrimSpace(os.Getenv("PINEDRAMA_DISCOVERY_ENABLED")), "false") {
		go func() {
			for {
				ctx, cancel := context.WithTimeout(context.Background(), 12*time.Hour)
				err := pinedrama.Sync(ctx, store, client, 900*time.Millisecond, log)
				cancel()
				pause := 12 * time.Hour
				if err != nil {
					log.Error("catalog refresh incomplete", "error", err)
					pause = 15 * time.Minute
				}
				time.Sleep(pause)
			}
		}()
	}
	handler := httpauth.RequireConfigured(os.Getenv("CONNECTOR_TOKEN"), httpguard.NewPolicy(10000).MiddlewareWithKey(httpguard.EdgeClientKey, publiccatalog.Handler(store)))
	addr := strings.TrimSpace(os.Getenv("ADDR"))
	if addr == "" {
		addr = "0.0.0.0:8095"
	}
	srv := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 60 * time.Second}
	log.Info("pinedrama metadata connector listening", "addr", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Error("serve", "error", err)
		os.Exit(1)
	}
}
