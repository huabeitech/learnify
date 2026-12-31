package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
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

	"github.com/gin-gonic/gin"
)

func main() {
	if err := prepare(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}

	if err := httpServe(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func prepare() error {
	path := flag.String("config", "config/config.yaml", "configuration file")
	flag.Parse()

	if err := bootstrap.InitConfig(*path); err != nil {
		return err
	}
	printBanner()
	if _, _, err := storage.Default(); err != nil {
		return err
	}
	if err := bootstrap.InitDB(); err != nil {
		return err
	}
	if err := bootstrap.InitMigrations(); err != nil {
		return err
	}

	// 启动时跳过逐条路由输出，保留 Gin 的其他调试信息。
	gin.DebugPrintRouteFunc = func(string, string, string, int) {}

	return nil
}

func httpServe() error {
	cfg := config.Current()
	srv := &http.Server{
		Addr:              cfg.HTTPAddr(),
		Handler:           api.NewRouter(),
		ReadHeaderTimeout: cfg.ReadHeaderTimeout(),
	}
	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if db := sqls.DB(); db != nil {
		go scheduler.Run(ctx, db)
	}
	result := make(chan error, 1)
	go func() { result <- srv.Serve(listener) }()
	slog.Info("Learnify listening", "addr", listener.Addr().String())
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
