package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gearforge/backend/internal/config"
	"gearforge/backend/internal/httpapi"
	"gearforge/backend/internal/store"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.Load()
	ctx := context.Background()

	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("connect database", "err", err)
		os.Exit(1)
	}
	defer st.Pool.Close()

	dir, err := store.FindMigrationsDir(cfg.MigrationsDir)
	if err != nil {
		log.Error("migrations dir", "err", err)
		os.Exit(1)
	}
	if err := st.Migrate(ctx, dir); err != nil {
		log.Error("migrate", "err", err)
		os.Exit(1)
	}
	log.Info("migrations applied", "dir", dir)

	if cfg.SeedDemo {
		if err := st.SeedDemo(ctx); err != nil {
			log.Error("seed demo", "err", err)
			os.Exit(1)
		}
		log.Info("demo seed ready (demo accounts, simulated payments)")
	}

	srv := &httpapi.Server{Store: st, Cfg: cfg, Log: log}
	httpServer := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      srv.Router(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	go func() {
		log.Info("gearforge backend listening", "port", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("serve", "err", err)
			os.Exit(1)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
}
