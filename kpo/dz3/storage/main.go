// File Storing Service — хранение и выдача файлов сдач. Про студентов и задания ничего не знает.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"dz3/platform/httpx"
	"dz3/platform/system"
	"dz3/storage/di"
)

func main() {
	var cfg di.Config
	addr := flag.String("addr", system.Getenv("ADDR", ":8081"), "адрес HTTP-сервера")
	flag.StringVar(&cfg.DB, "db", system.Getenv("DB", "memory"), "хранилище метаданных: memory или postgres")
	flag.StringVar(&cfg.DatabaseURL, "database-url", system.Getenv("DATABASE_URL", ""), "строка подключения к PostgreSQL")
	flag.StringVar(&cfg.DataDir, "data-dir", system.Getenv("DATA_DIR", "data/storage"), "папка для содержимого файлов")
	maxUploadMB := flag.Int("max-upload-mb", system.GetenvInt("MAX_UPLOAD_MB", 20), "максимальный размер файла, МБ")
	flag.Parse()
	cfg.MaxUploadBytes = int64(*maxUploadMB) << 20

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "storage")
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
