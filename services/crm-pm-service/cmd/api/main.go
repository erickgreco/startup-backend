package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/cmd/config"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/cmd/server"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/db"
	"github.com/erickgreco/startup-backend/shared/logger"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("server_failed: %v", err)
	}
}

func run() error {
	cfg := config.Load()

	logger.Init(cfg.LogLevel)

	// * Ctrl+C (SIGINT) o docker/k8s stop (SIGTERM) cancelan ctx
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbcfg := db.Config{
		MaxConns:              cfg.DBMaxConns,
		MinConns:              cfg.DBMinConns,
		MaxConnLifeTime:       cfg.DBMaxConnLifeTime,
		MaxConnIdleTime:       cfg.DBMaxConnIdleTime,
		HealthCheckPeriod:     cfg.DBHealthCheckPeriod,
		MaxConnLifeTimeJitter: cfg.DBMaxConnLifeTimeJitter,
	}

	dbpool, err := db.Connect(ctx, cfg.DBURL, dbcfg)
	if err != nil {
		return fmt.Errorf("main: %w", err)
	}
	defer dbpool.Close() // * se ejecuta despues de Shutdown: ya no hay peticiones usando el pool
	logger.Info("database_connection_established")

	srv := server.New(dbpool, cfg)
	if err := srv.Run(ctx); err != nil {
		return fmt.Errorf("main: %w", err)
	}

	return nil
}
