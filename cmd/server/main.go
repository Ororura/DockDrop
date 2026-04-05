package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"share-qr/internal/config"
	deliveryhttp "share-qr/internal/delivery/http"
	"share-qr/internal/infrastructure/auth"
	"share-qr/internal/infrastructure/filesystem"
	"share-qr/internal/infrastructure/httpserver"
	"share-qr/internal/infrastructure/qr"
	shareinfra "share-qr/internal/infrastructure/share"
	"share-qr/internal/platform"
	"share-qr/internal/usecase"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	buildInfo := platform.CurrentBuildInfo()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	accessURLs, primaryURL, err := platform.DiscoverAccessURLs(cfg.Host, cfg.Port)
	if err != nil {
		logger.Error("discover access urls", slog.String("error", err.Error()))
		os.Exit(1)
	}

	fileStore := filesystem.NewStore(cfg.RootDir)
	shareStore := shareinfra.NewMemoryStore()
	service := usecase.NewService(fileStore, shareStore, shareinfra.TokenGenerator{}, usecase.SystemClock{})
	templates, err := deliveryhttp.NewTemplates()
	if err != nil {
		logger.Error("load templates", slog.String("error", err.Error()))
		os.Exit(1)
	}

	handler := deliveryhttp.NewHandler(
		service,
		templates,
		qr.NewService(),
		accessURLs,
		primaryURL,
		cfg.RootDir,
		buildInfo,
		cfg.ShareTTL,
		cfg.Password != "",
		cfg.Username,
		cfg.LocalOnly,
	)

	server := httpserver.New(
		platform.ListenAddress(cfg.Host, cfg.Port),
		logger,
		handler.Routes(),
		httpserver.Middleware(auth.LocalOnly(cfg.LocalOnly)),
		httpserver.Middleware(auth.BasicAuth(cfg.Username, cfg.Password)),
	)

	logger.Info("starting application",
		slog.String("app", platform.AppName),
		slog.String("tagline", platform.Tagline),
		slog.String("version", buildInfo.VersionLabel()),
		slog.String("commit", buildInfo.ShortCommit()),
		slog.String("built", buildInfo.BuildDate),
		slog.String("root", cfg.RootDir),
		slog.String("listen", server.Addr),
		slog.Bool("local_only", cfg.LocalOnly),
		slog.Bool("basic_auth", cfg.Password != ""),
		slog.Duration("share_ttl", cfg.ShareTTL),
	)
	for _, accessURL := range accessURLs {
		logger.Info("access url", slog.String("url", accessURL))
	}
	logger.Info("open the main URL in a browser and scan the QR code from the homepage for phone access")

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server_failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	logger.Info("stopping application", slog.String("app", platform.AppName))
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpserver.Shutdown(shutdownCtx, server); err != nil {
		logger.Error("shutdown_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger.Info("application stopped", slog.String("app", platform.AppName))
}
