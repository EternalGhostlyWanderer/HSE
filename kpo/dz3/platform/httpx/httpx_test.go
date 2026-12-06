package httpx_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dz3/platform/httpx"
)

var discardLog = slog.New(slog.NewTextHandler(io.Discard, nil))

type errorBody struct {
	Error httpx.APIError `json:"error"`
}

func decodeError(t *testing.T, r io.Reader) httpx.APIError {
	t.Helper()
	var body errorBody
	if err := json.NewDecoder(r).Decode(&body); err != nil {
		t.Fatalf("тело не JSON-ошибка: %v", err)
	}
	return body.Error
}

func TestRouter(t *testing.T) {
	router := httpx.NewRouter("test")
	router.Handle("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "item "+httpx.Param(r, "id"))
	})
	router.Handle("GET /items/{id}/files", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "files "+httpx.Param(r, "id"))
	})
	router.Handle("POST /items", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
		wantCode   string
	}{
		{name: "параметр", method: "GET", path: "/items/42", wantStatus: 200, wantBody: "item 42"},
		{name: "слеш в конце", method: "GET", path: "/items/42/", wantStatus: 200, wantBody: "item 42"},
		{name: "вложенный путь", method: "GET", path: "/items/7/files", wantStatus: 200, wantBody: "files 7"},
		{name: "другой метод", method: "POST", path: "/items", wantStatus: 201},
		{name: "метод не тот", method: "DELETE", path: "/items/42", wantStatus: 405, wantCode: "method_not_allowed"},
		{name: "нет пути", method: "GET", path: "/nothing", wantStatus: 404, wantCode: "route_not_found"},
		{name: "корень", method: "GET", path: "/", wantStatus: 404, wantCode: "route_not_found"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(tc.method, tc.path, nil))
			if recorder.Code != tc.wantStatus {
				t.Fatalf("статус %d, ожидался %d", recorder.Code, tc.wantStatus)
			}
			if tc.wantCode != "" {
				got := decodeError(t, recorder.Body)
				if got.Code != tc.wantCode || got.Service != "test" {
					t.Errorf("ошибка %+v, ожидался код %q от сервиса test", got, tc.wantCode)
				}
				return
			}
			if recorder.Body.String() != tc.wantBody {
				t.Errorf("тело %q, ожидалось %q", recorder.Body.String(), tc.wantBody)
			}
		})
	}
	if allow := func() string {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest("PUT", "/items/1", nil))
		return recorder.Header().Get("Allow")
	}(); allow != "GET" {
		t.Errorf("заголовок Allow = %q, ожидался GET", allow)
	}
}

func TestRouterRejectsBadPattern(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("шаблон без метода должен вызывать панику при сборке")
		}
	}()
	httpx.NewRouter("test").Handle("/items", func(http.ResponseWriter, *http.Request) {})
}

func TestWriteErrorHidesInternalErrors(t *testing.T) {
	recorder := httptest.NewRecorder()
	httpx.WriteError(recorder, errors.New("пароль от базы: qwerty"))
	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("статус %d, ожидался 500", recorder.Code)
	}
	if strings.Contains(recorder.Body.String(), "qwerty") {
		t.Error("внутренняя ошибка не должна попадать наружу")
	}
}

func TestDecodeJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "верный", body: "{\"name\":\"x\"}"},
		{name: "лишнее поле", body: "{\"name\":\"x\",\"age\":1}", wantErr: true},
		{name: "не JSON", body: "name=x", wantErr: true},
		{name: "мусор после", body: "{\"name\":\"x\"} {}", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var p payload
			err := httpx.DecodeJSON(httptest.NewRequest("POST", "/", strings.NewReader(tc.body)), &p)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ошибка %v, ожидалась ошибка: %v", err, tc.wantErr)
			}
			var apiErr *httpx.APIError
			if err != nil && (!errors.As(err, &apiErr) || apiErr.Status != http.StatusBadRequest) {
				t.Errorf("ожидалась APIError со статусом 400, получено %v", err)
			}
		})
	}
}

func TestMiddleware(t *testing.T) {
	var seenID string
	handler := httpx.Standard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenID = httpx.RequestIDFrom(r.Context())
		if r.URL.Path == "/panic" {
			panic("что-то пошло не так")
		}
		w.WriteHeader(http.StatusTeapot)
	}), discardLog)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set(httpx.RequestIDHeader, "req-123")
	handler.ServeHTTP(recorder, req)
	if seenID != "req-123" || recorder.Header().Get(httpx.RequestIDHeader) != "req-123" {
		t.Errorf("id запроса %q, в ответе %q; ожидался req-123", seenID, recorder.Header().Get(httpx.RequestIDHeader))
	}
	if recorder.Code != http.StatusTeapot {
		t.Errorf("статус %d, ожидался 418", recorder.Code)
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest("GET", "/panic", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("после паники статус %d, ожидался 500", recorder.Code)
	}
	if len(seenID) != 16 {
		t.Errorf("сгенерированный id %q, ожидалось 16 hex-символов", seenID)
	}
}

func TestClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			httpx.WriteJSON(w, 200, map[string]string{"request_id": r.Header.Get(httpx.RequestIDHeader)})
		case "/echo":
			var in map[string]string
			_ = json.NewDecoder(r.Body).Decode(&in)
			httpx.WriteJSON(w, 201, in)
		case "/fail":
			httpx.WriteError(w, httpx.NewError(400, "bad", "Плохой запрос", ""))
		case "/garbage":
			w.WriteHeader(500)
			_, _ = io.WriteString(w, "<html>")
		case "/notjson":
			_, _ = io.WriteString(w, "not json")
		case "/slow":
			time.Sleep(300 * time.Millisecond)
		case "/health":
			w.WriteHeader(200)
		}
	}))
	defer server.Close()
	client := httpx.NewClient("neighbor", "Соседний сервис", server.URL+"/", 100*time.Millisecond)
	ctx := context.Background()

	var out map[string]string
	if err := client.GetJSON(ctx, "/ok", &out); err != nil {
		t.Fatalf("GetJSON: %v", err)
	}
	if err := client.PostJSON(ctx, "/echo", map[string]string{"a": "б"}, &out); err != nil || out["a"] != "б" {
		t.Errorf("PostJSON вернул %v, %v", out, err)
	}
	if err := client.Ping(ctx); err != nil {
		t.Errorf("Ping: %v", err)
	}
	if client.GetService() != "neighbor" {
		t.Errorf("GetService() = %q", client.GetService())
	}

	tests := []struct {
		path       string
		wantStatus int
		wantCode   string
	}{
		{path: "/fail", wantStatus: 400, wantCode: "bad"},
		{path: "/garbage", wantStatus: 502, wantCode: "neighbor_bad_response"},
		{path: "/notjson", wantStatus: 502, wantCode: "neighbor_bad_response"},
		{path: "/slow", wantStatus: 504, wantCode: "neighbor_timeout"},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			err := client.GetJSON(ctx, tc.path, &out)
			var apiErr *httpx.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("ожидалась APIError, получено %v", err)
			}
			if apiErr.Status != tc.wantStatus || apiErr.Code != tc.wantCode || apiErr.Service != "neighbor" {
				t.Errorf("ошибка %+v, ожидались статус %d и код %q", apiErr, tc.wantStatus, tc.wantCode)
			}
		})
	}
}

func TestClientUnavailable(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	_ = listener.Close()

	client := httpx.NewClient("storage", "Сервис хранения файлов", "http://"+addr, time.Second)
	err = client.Ping(context.Background())
	var apiErr *httpx.APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 503 || apiErr.Code != "storage_unavailable" {
		t.Fatalf("ожидалась 503 storage_unavailable, получено %v", err)
	}
	if apiErr.Message != "Сервис хранения файлов недоступен" {
		t.Errorf("сообщение %q", apiErr.Message)
	}
}

func TestServeStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- httpx.Serve(ctx, "127.0.0.1:0", http.NotFoundHandler(), discardLog)
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("мягкая остановка вернула ошибку %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("сервер не остановился за 5 секунд")
	}
}

func TestServeFailsOnBusyPort(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if err := httpx.Serve(context.Background(), listener.Addr().String(), http.NotFoundHandler(), discardLog); err == nil {
		t.Error("ожидалась ошибка: порт занят")
	}
}

func TestHealth(t *testing.T) {
	recorder := httptest.NewRecorder()
	httpx.Health("svc", nil)(recorder, httptest.NewRequest("GET", "/health", nil))
	if recorder.Code != 200 {
		t.Errorf("статус %d, ожидался 200", recorder.Code)
	}
	recorder = httptest.NewRecorder()
	httpx.Health("svc", func(context.Context) error { return errors.New("нет базы") })(recorder, httptest.NewRequest("GET", "/health", nil))
	if recorder.Code != 503 {
		t.Errorf("статус %d, ожидался 503", recorder.Code)
	}
}
