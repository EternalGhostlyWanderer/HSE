// Package storageclient — адаптер порта ArtifactStorage: HTTP-клиент сервиса хранения.
package storageclient

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"time"

	"dz3/gateway/internal/application"
	"dz3/platform/httpx"
)

// Client — GoF Adapter: сценарий работает с портом «сохранить, отдать, удалить», а не с multipart и кодами ответа.
type Client struct {
	http *httpx.Client
}

// NewClient создаёт клиент.
func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{http: httpx.NewClient("storage", "Сервис хранения файлов", baseURL, timeout)}
}

// Upload передаёт файл потоком через io.Pipe: шлюз не держит файл в памяти целиком.
func (c *Client) Upload(ctx context.Context, name string, content io.Reader) (application.ArtifactDTO, error) {
	reader, writer := io.Pipe()
	form := multipart.NewWriter(writer)
	go func() {
		part, err := form.CreateFormFile("file", name)
		if err == nil {
			_, err = io.Copy(part, content)
		}
		if err == nil {
			err = form.Close()
		}
		// Если запрос оборвался, http-клиент закроет reader, и запись здесь тоже прервётся.
		_ = writer.CloseWithError(err)
	}()
	resp, err := c.http.Do(ctx, http.MethodPost, "/artifacts", reader, form.FormDataContentType())
	if err != nil {
		return application.ArtifactDTO{}, err
	}
	defer resp.Body.Close()
	var artifact application.ArtifactDTO
	if err := json.NewDecoder(resp.Body).Decode(&artifact); err != nil {
		return application.ArtifactDTO{}, err
	}
	return artifact, nil
}

// Download открывает содержимое файла; закрыть Content должен вызывающий.
func (c *Client) Download(ctx context.Context, id string) (application.FileDTO, error) {
	resp, err := c.http.Do(ctx, http.MethodGet, "/artifacts/"+url.PathEscape(id)+"/content", nil, "")
	if err != nil {
		return application.FileDTO{}, err
	}
	name := id
	if _, params, err := mime.ParseMediaType(resp.Header.Get("Content-Disposition")); err == nil && params["filename"] != "" {
		name = params["filename"]
	}
	return application.FileDTO{Name: name, Size: resp.ContentLength, Content: resp.Body}, nil
}

// Delete удаляет файл; если его уже нет — задача выполнена, это не ошибка.
func (c *Client) Delete(ctx context.Context, id string) error {
	resp, err := c.http.Do(ctx, http.MethodDelete, "/artifacts/"+url.PathEscape(id), nil, "")
	var apiErr *httpx.APIError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// Ping проверяет, что сервис хранения жив.
func (c *Client) Ping(ctx context.Context) error {
	return c.http.Ping(ctx)
}
