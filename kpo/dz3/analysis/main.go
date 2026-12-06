// File Analysis Service (Build Service) — сдачи, проверка «на сборку» и отчёты.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dz3/analysis/di"
	"dz3/platform/httpx"
	"dz3/platform/system"
)

func main() {
	var cfg di.Config
	addr := flag.String("addr", system.Getenv("ADDR", ":8082"), "адрес HTTP-сервера")
	flag.StringVar(&cfg.DB, "db", system.Getenv("DB", "memory"), "хранилище сдач: memory или postgres")
	flag.StringVar(&cfg.DatabaseURL, "database-url", system.Getenv("DATABASE_URL", ""), "строка подключения к PostgreSQL")
	flag.StringVar(&cfg.StorageURL, "storage-url", system.Getenv("STORAGE_URL", "http://localhost:8081"), "адрес сервиса хранения")
	flag.DurationVar(&cfg.StorageTimeout, "storage-timeout", system.GetenvDuration("STORAGE_TIMEOUT", 10*time.Second), "сколько ждать сервис хранения")
	maxArtifactMB := flag.Int("max-artifact-mb", system.GetenvInt("MAX_UPLOAD_MB", 20), "максимальный размер файла, МБ")
	flag.Parse()
	cfg.MaxArtifactBytes = int64(*maxArtifactMB) << 20

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "analysis")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *addr, cfg, log); err != nil {
		log.Error("сервис остановлен с ошибкой", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, addr string, cfg di.Config, log *slog.Logger) error {
	app, err := di.Build(ctx, cfg, log)
	if err != nil {
		return err
	}
	defer app.Close()
	return httpx.Serve(ctx, addr, app.Handler, log)
}
