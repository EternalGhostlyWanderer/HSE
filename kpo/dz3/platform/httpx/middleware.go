package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

// RequestIDHeader — заголовок, по которому один запрос прослеживается через gateway, analysis и storage.
const RequestIDHeader = "X-Request-ID"

type requestIDKey struct{}

// Middleware — GoF Decorator: оборачивает http.Handler, добавляет поведение и сохраняет интерфейс,
// поэтому сквозная логика (id запроса, лог, защита от паники) не размазана по обработчикам.
type Middleware func(http.Handler) http.Handler

// Chain применяет декораторы так, что первый в списке срабатывает первым.
func Chain(handler http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

// RequestID берёт X-Request-ID от вызывающего или создаёт новый и кладёт его в контекст и в ответ.
func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(RequestIDHeader)
			if id == "" || len(id) > 64 {
				id = newRequestID()
			}
			w.Header().Set(RequestIDHeader, id)
			ctx := context.WithValue(r.Context(), requestIDKey{}, id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequestIDFrom возвращает id текущего запроса; клиенты передают его соседним сервисам.
func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// Logging пишет в лог каждый запрос: метод, путь, статус, длительность и id запроса.
func Logging(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(recorder, r)
			log.Info("запрос",
				"method", r.Method,
				"path", r.URL.Path,
				"status", recorder.status,
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", RequestIDFrom(r.Context()))
		})
	}
}

// Recover превращает панику в обработчике в ответ 500: один сломанный запрос не роняет весь сервис.
func Recover(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					log.Error("паника в обработчике", "panic", v, "request_id", RequestIDFrom(r.Context()))
					WriteError(w, nil)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// Standard — набор декораторов, одинаковый для всех трёх сервисов.
func Standard(handler http.Handler, log *slog.Logger) http.Handler {
	return Chain(handler, RequestID(), Logging(log), Recover(log))
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	s.status = status
	s.ResponseWriter.WriteHeader(status)
}

func newRequestID() string {
	buf := make([]byte, 8)
	// Ошибка возможна только при сломанном источнике случайности ОС; тогда id будет из нулей, а не паника.
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
