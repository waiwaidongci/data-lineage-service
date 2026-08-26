package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpadapter "github.com/example/data-lineage-service/internal/adapter/http"
	"github.com/example/data-lineage-service/internal/application"
	"github.com/example/data-lineage-service/internal/infrastructure/clock"
	"github.com/example/data-lineage-service/internal/infrastructure/config"
	"github.com/example/data-lineage-service/internal/infrastructure/logging"
	"github.com/example/data-lineage-service/internal/infrastructure/memory"
	"github.com/example/data-lineage-service/internal/infrastructure/metrics"
	"github.com/example/data-lineage-service/internal/infrastructure/queue"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "configuration file")
	flag.Parse()
	cfg, err := config.Load(*configPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			slog.Error("configuration failed", "error", err)
			os.Exit(1)
		}
		cfg = config.Default()
	}
	log := logging.New(cfg.LogLevel)
	ids := &clock.IDs{}
	repo := memory.NewRepository()
	reg := &metrics.Registry{}
	service := application.NewService(repo, clock.Real{}, ids, cfg.QueueSize)
	worker := queue.NewWorker(service, log, reg)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go worker.Run(ctx)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: httpadapter.NewHandler(service, reg, log).Router(func() string { return ids.NewID("req") }, time.Duration(cfg.ReadTimeout)*time.Second), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: time.Duration(cfg.ReadTimeout) * time.Second, WriteTimeout: time.Duration(cfg.WriteTimeout) * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		log.Info("lineage api listening", "addr", cfg.HTTPAddr)
		if e := server.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
			log.Error("http server stopped", "error", e)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if e := server.Shutdown(shutdownCtx); e != nil {
		log.Error("graceful shutdown failed", "error", e)
	}
	log.Info("lineage api stopped")
}
