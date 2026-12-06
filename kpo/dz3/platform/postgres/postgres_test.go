package postgres_test

import (
	"context"
	"testing"

	"dz3/platform/postgres"
)

func TestOpenFailsWhenDatabaseIsDown(t *testing.T) {
	// Порт 1 никто не слушает: подключение должно сдаться после заданного числа попыток.
	_, err := postgres.Open(context.Background(), "postgres://x:x@127.0.0.1:1/x?sslmode=disable&connect_timeout=1", 1)
	if err == nil {
		t.Error("ожидалась ошибка подключения")
	}
}

func TestOpenStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := postgres.Open(ctx, "postgres://x:x@127.0.0.1:1/x?sslmode=disable", 5); err == nil {
		t.Error("ожидалась ошибка: контекст отменён")
	}
}
