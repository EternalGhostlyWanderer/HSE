package infrastructure

import (
	"context"
	a "dz4/internal/application"
	"dz4/internal/di"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func Run(role string) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	s, e := Init(ctx, os.Getenv("DATABASE_URL"), role)
	if e != nil {
		return e
	}
	defer s.db.Close()
	m := http.NewServeMux()
	c := di.Container{}
	if role == "orders" {
		di.Bind[a.Orders](c, s)
		orderRoutes(m, di.Get[a.Orders](c))
	} else {
		di.Bind[a.Accounts](c, s)
		accountRoutes(m, di.Get[a.Accounts](c))
	}
	s.workers(ctx, role, os.Getenv("KAFKA_BROKER"))
	srv := http.Server{Addr: ":8080", Handler: m, ReadHeaderTimeout: 5 * time.Second}
	go func() { <-ctx.Done(); srv.Close() }()
	e = srv.ListenAndServe()
	if errors.Is(e, http.ErrServerClosed) {
		return nil
	}
	return e
}
