// API Gateway — единая точка входа «ВышBuild»: маршрутизация и сценарий «сохранить → проверить».
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dz3/gateway/di"
	"dz3/platform/httpx"
	"dz3/platform/system"
)

func main() {
	var cfg di.Config
	addr := flag.String("addr", system.Getenv("ADDR", ":8080"), "адрес HTTP-сервера")
	flag.StringVar(&cfg.StorageURL, "storage-url", system.Getenv("STORAGE_URL", "http://localhost:8081"), "адрес сервиса хранения")
	flag.StringVar(&cfg.AnalysisURL, "analysis-url", system.Getenv("ANALYSIS_URL", "http://localhost:8082"), "адрес сервиса проверки")
	flag.DurationVar(&cfg.StorageTimeout, "storage-timeout", system.GetenvDuration("STORAGE_TIMEOUT", 10*time.Second), "сколько ждать сервис хранения")
	flag.DurationVar(&cfg.AnalysisTimeout, "analysis-timeout", system.GetenvDuration("ANALYSIS_TIMEOUT", 30*time.Second), "сколько ждать сервис проверки")
	maxUploadMB := flag.Int("max-upload-mb", system.GetenvInt("MAX_UPLOAD_MB", 20), "максимальный размер файла, МБ")
	flag.Parse()
	cfg.MaxUploadBytes = int64(*maxUploadMB) << 20

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "gateway")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	handler, err := di.Build(cfg, log)
	if err == nil {
		err = httpx.Serve(ctx, *addr, handler, log)
	}
	if err != nil {
		log.Error("сервис остановлен с ошибкой", "error", err)
		os.Exit(1)
	}
}
