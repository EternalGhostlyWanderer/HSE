package di_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"dz3/storage/di"
)

func TestBuildMemory(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	app, err := di.Build(context.Background(), di.Config{DB: "memory", DataDir: t.TempDir(), MaxUploadBytes: 1 << 20}, log)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	defer app.Close()

	recorder := httptest.NewRecorder()
	app.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recorder.Code != http.StatusOK {
		t.Errorf("GET /health: статус %d, ожидался 200", recorder.Code)
	}
}

func TestBuildFails(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	tests := []struct {
		name string
		cfg  di.Config
	}{
		{name: "неизвестное хранилище", cfg: di.Config{DB: "mongo", DataDir: t.TempDir()}},
		{name: "база недоступна", cfg: di.Config{DB: "postgres", DatabaseURL: "postgres://x:x@127.0.0.1:1/x?sslmode=disable", DataDir: t.TempDir()}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := di.Build(ctx, tc.cfg, log); err == nil {
				t.Error("ожидалась ошибка сборки")
			}
		})
	}
}
