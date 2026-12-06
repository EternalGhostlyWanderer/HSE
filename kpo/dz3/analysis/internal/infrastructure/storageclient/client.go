// Package storageclient — адаптер порта ArtifactSource: забирает файл сдачи у сервиса хранения по HTTP.
package storageclient

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"time"

	"dz3/analysis/internal/application"
	"dz3/platform/httpx"
)

// Client — GoF Adapter: сценарий видит порт «дай файл по id», а не HTTP, заголовки и коды ответа.
type Client struct {
	http     *httpx.Client
	maxBytes int64
}

// NewClient создаёт клиент; maxBytes — сколько максимум читать (как лимит загрузки в storage).
func NewClient(baseURL string, timeout time.Duration, maxBytes int64) *Client {
	return &Client{
		http:     httpx.NewClient("storage", "Сервис хранения файлов", baseURL, timeout),
		maxBytes: maxBytes,
	}
}

// Download скачивает содержимое; имя файла берётся из Content-Disposition.
func (c *Client) Download(ctx context.Context, id string) (application.DownloadedArtifact, error) {
	resp, err := c.http.Do(ctx, http.MethodGet, "/artifacts/"+url.PathEscape(id)+"/content", nil, "")
	if err != nil {
		return application.DownloadedArtifact{}, err
	}
	defer resp.Body.Close()
	content, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBytes+1))
	if err != nil {
		return application.DownloadedArtifact{}, fmt.Errorf("чтение файла %s из хранилища: %w", id, err)
	}
	if int64(len(content)) > c.maxBytes {
		return application.DownloadedArtifact{}, fmt.Errorf("файл %s больше %d МБ", id, c.maxBytes>>20)
	}
	return application.DownloadedArtifact{Name: fileName(resp.Header, id), Content: content}, nil
}

func fileName(header http.Header, fallback string) string {
	_, params, err := mime.ParseMediaType(header.Get("Content-Disposition"))
	if err != nil || params["filename"] == "" {
		return fallback
	}
	return params["filename"]
}
