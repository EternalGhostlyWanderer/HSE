package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// Serve запускает сервер и мягко останавливает его, когда ctx отменён (Ctrl+C или docker stop):
// новые запросы не принимаются, начатые успевают завершиться.
func Serve(ctx context.Context, addr string, handler http.Handler, log *slog.Logger) error {
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       time.Minute,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       time.Minute,
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- server.ListenAndServe()
	}()
	log.Info("сервер запущен", "addr", addr)

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	log.Info("получен сигнал остановки, завершаю начатые запросы")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	log.Info("сервер остановлен")
	return nil
}

// Health — обработчик GET /health: 200, если проверка прошла, иначе 503 с причиной.
func Health(service string, check func(ctx context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if check != nil {
			if err := check(r.Context()); err != nil {
				WriteError(w, &APIError{
					Status:  http.StatusServiceUnavailable,
					Code:    "unhealthy",
					Message: "Сервис работает, но его зависимость недоступна: " + err.Error(),
					Service: service,
				})
				return
			}
		}
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": service})
	}
}
