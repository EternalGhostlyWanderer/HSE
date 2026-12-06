package storageclient_test

import (
	"context"
	"errors"
	"mime"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"dz3/analysis/internal/infrastructure/storageclient"
	"dz3/platform/httpx"
)

func TestDownload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/artifacts/art_1/content":
			w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": "ДЗ 3.zip"}))
			_, _ = w.Write([]byte("PK-data"))
		case "/artifacts/art_noname/content":
			_, _ = w.Write([]byte("data"))
		case "/artifacts/art_big/content":
			_, _ = w.Write(make([]byte, 100))
		default:
			httpx.WriteError(w, httpx.NewError(404, "artifact_not_found", "Файл не найден", ""))
		}
	}))
	defer server.Close()
	client := storageclient.NewClient(server.URL, time.Second, 50)
	ctx := context.Background()

	file, err := client.Download(ctx, "art_1")
	if err != nil || file.Name != "ДЗ 3.zip" || string(file.Content) != "PK-data" {
		t.Errorf("получено %+v, %v; ожидался «ДЗ 3.zip» с PK-data", file, err)
	}
	if file, _ := client.Download(ctx, "art_noname"); file.Name != "art_noname" {
		t.Errorf("без Content-Disposition имя %q, ожидался id артефакта", file.Name)
	}
	if _, err := client.Download(ctx, "art_big"); err == nil {
		t.Error("ожидалась ошибка: файл больше лимита")
	}
	_, err = client.Download(ctx, "art_missing")
	var apiErr *httpx.APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 404 || apiErr.Service != "storage" {
		t.Errorf("ошибка %v, ожидалась 404 от storage", err)
	}
}

func TestDownloadStorageDown(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	_, err := storageclient.NewClient(server.URL, time.Second, 50).Download(context.Background(), "art_1")
	var apiErr *httpx.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "storage_unavailable" {
		t.Errorf("ошибка %v, ожидалась storage_unavailable", err)
	}
}
