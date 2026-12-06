package di_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"dz3/analysis/di"
)

var discardLog = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestBuildMemory(t *testing.T) {
	app, err := di.Build(context.Background(), di.Config{
		DB: "memory", StorageURL: "http://127.0.0.1:1", StorageTimeout: time.Second, MaxArtifactBytes: 1 << 20,
	}, discardLog)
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
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, cfg := range []di.Config{
		{DB: "sqlite"},
		{DB: "postgres", DatabaseURL: "postgres://x:x@127.0.0.1:1/x?sslmode=disable"},
	} {
		if _, err := di.Build(ctx, cfg, discardLog); err == nil {
			t.Errorf("Build(%q): ожидалась ошибка", cfg.DB)
		}
	}
}
