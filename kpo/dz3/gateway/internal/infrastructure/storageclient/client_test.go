package storageclient_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dz3/gateway/internal/application"
	"dz3/gateway/internal/infrastructure/storageclient"
	"dz3/platform/httpx"
)

// fakeStorage повторяет контракт настоящего storage: multipart на входе, JSON и файлы на выходе.
func fakeStorage(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/artifacts":
			file, header, err := r.FormFile("file")
			if err != nil {
				httpx.WriteError(w, httpx.NewError(400, "file_missing", "нет файла", ""))
				return
			}
			data, _ := io.ReadAll(file)
			httpx.WriteJSON(w, 201, application.ArtifactDTO{ID: "art_1", Name: header.Filename, Size: int64(len(data))})
		case r.Method == http.MethodGet && r.URL.Path == "/artifacts/art_1/content":
			w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": "ДЗ.zip"}))
			_, _ = w.Write([]byte("PK-data"))
		case r.Method == http.MethodDelete && r.URL.Path == "/artifacts/art_1":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && r.URL.Path == "/artifacts/art_broken":
			httpx.WriteError(w, httpx.NewError(500, "internal", "диск сломан", ""))
		case r.URL.Path == "/health":
			w.WriteHeader(200)
		default:
			httpx.WriteError(w, httpx.NewError(404, "artifact_not_found", "нет файла", ""))
		}
	}))
	t.Cleanup(server.Close)
	return server
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("клиент оборвал загрузку")
}

func TestStorageClient(t *testing.T) {
	client := storageclient.NewClient(fakeStorage(t).URL, time.Second)
	ctx := context.Background()

	artifact, err := client.Upload(ctx, "ДЗ финал.zip", strings.NewReader("PK-data"))
	if err != nil || artifact.ID != "art_1" || artifact.Name != "ДЗ финал.zip" || artifact.Size != 7 {
		t.Errorf("Upload вернул %+v, %v", artifact, err)
	}
	file, err := client.Download(ctx, "art_1")
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	data, _ := io.ReadAll(file.Content)
	_ = file.Content.Close()
	if file.Name != "ДЗ.zip" || string(data) != "PK-data" {
		t.Errorf("скачано %q под именем %q", data, file.Name)
	}
	if _, err := client.Download(ctx, "art_404"); err == nil {
		t.Error("скачивание несуществующего файла должно вернуть ошибку")
	}
	if err := client.Delete(ctx, "art_1"); err != nil {
		t.Errorf("Delete: %v", err)
	}
	if err := client.Delete(ctx, "art_404"); err != nil {
		t.Errorf("удаление уже удалённого — не ошибка, получено %v", err)
	}
	if err := client.Delete(ctx, "art_broken"); err == nil {
		t.Error("ошибка storage при удалении должна дойти до вызывающего")
	}
	if err := client.Ping(ctx); err != nil {
		t.Errorf("Ping: %v", err)
	}
	if _, err := client.Upload(ctx, "dz.zip", failingReader{}); err == nil {
		t.Error("оборванная загрузка должна вернуть ошибку")
	}
}

func TestStorageClientDown(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	client := storageclient.NewClient(server.URL, time.Second)
	_, err := client.Upload(context.Background(), "dz.zip", strings.NewReader(strings.Repeat("x", 1<<20)))
	var apiErr *httpx.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "storage_unavailable" || apiErr.Status != 503 {
		t.Errorf("ошибка %v, ожидалась 503 storage_unavailable", err)
	}
}

func TestStorageClientBadJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(201)
		_, _ = w.Write([]byte("не JSON"))
	}))
	defer server.Close()
	var syntaxErr *json.SyntaxError
	_, err := storageclient.NewClient(server.URL, time.Second).Upload(context.Background(), "a.zip", strings.NewReader("x"))
	if !errors.As(err, &syntaxErr) {
		t.Errorf("ошибка %v, ожидалась ошибка разбора JSON", err)
	}
}
