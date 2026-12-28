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

	"learnify/server/internal/bootstrap"
	"learnify/server/internal/config"
	api "learnify/server/internal/http"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/scheduler"
	"learnify/server/internal/storage"
)

func main() {
	path := flag.String("config", "config/config.yaml", "configuration file")
	flag.Parse()
	if err := run(*path); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(path string) error {
	if err := bootstrap.InitConfig(path); err != nil {
		return err
	}
	if _, _, err := storage.Default(); err != nil {
		return err
	}
	if err := bootstrap.InitDB(); err != nil {
		return err
	}
	if err := bootstrap.InitMigrations(); err != nil {
		return err
	}
	cfg := config.Current()
	srv := &http.Server{
		Addr:              cfg.HTTPAddr(),
		Handler:           api.NewRouter(),
		ReadHeaderTimeout: cfg.ReadHeaderTimeout(),
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if db := sqls.DB(); db != nil {
		go scheduler.RunImports(ctx, db)
		go scheduler.RunMail(ctx, db)
		go scheduler.RunAgentCleanup(ctx, db)
		go scheduler.RunExams(ctx, db)
		if cfg.Scorm.PlayerOrigin != "" {
			for range cfg.Scorm.Workers {
				go scheduler.RunScorm(ctx, db)
			}
		}
	}
	result := make(chan error, 1)
	go func() { result <- srv.ListenAndServe() }()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		deadline, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(deadline); err != nil {
			return err
		}
		if err := <-result; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
