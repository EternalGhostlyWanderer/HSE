package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// Client — HTTP-клиент к соседнему сервису. Сетевой сбой превращается в понятную APIError
// (503 — недоступен, 504 — не ответил вовремя), а ошибка соседа приходит вызывающему как есть.
type Client struct {
	service string
	title   string
	baseURL string
	http    *http.Client
}

// NewClient создаёт клиент; service — короткое имя для кода ошибки, title — название для человека.
func NewClient(service, title, baseURL string, timeout time.Duration) *Client {
	return &Client{
		service: service,
		title:   title,
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: timeout},
	}
}

// Do выполняет запрос и прокидывает X-Request-ID; при статусе 4xx или 5xx возвращает *APIError.
func (c *Client) Do(ctx context.Context, method, path string, body io.Reader, contentType string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("запрос к %s: %w", c.service, err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if id := RequestIDFrom(ctx); id != "" {
		req.Header.Set(RequestIDHeader, id)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, c.transportError(err)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		defer resp.Body.Close()
		return nil, c.remoteError(resp)
	}
	return resp, nil
}

// GetJSON выполняет GET и разбирает JSON-ответ в out.
func (c *Client) GetJSON(ctx context.Context, path string, out any) error {
	resp, err := c.Do(ctx, http.MethodGet, path, nil, "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return c.decode(resp, out)
}

// PostJSON отправляет in как JSON и разбирает ответ в out.
func (c *Client) PostJSON(ctx context.Context, path string, in, out any) error {
	data, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("кодирование запроса к %s: %w", c.service, err)
	}
	resp, err := c.Do(ctx, http.MethodPost, path, bytes.NewReader(data), "application/json")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return c.decode(resp, out)
}

// Ping проверяет, что сосед жив: GET /health.
func (c *Client) Ping(ctx context.Context) error {
	resp, err := c.Do(ctx, http.MethodGet, "/health", nil, "")
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// GetService возвращает короткое имя сервиса, к которому ходит клиент.
func (c *Client) GetService() string {
	return c.service
}

func (c *Client) transportError(err error) *APIError {
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return &APIError{
			Status:  http.StatusGatewayTimeout,
			Code:    c.service + "_timeout",
			Message: fmt.Sprintf("%s не ответил за %d с", c.title, int(c.http.Timeout.Seconds())),
			Hint:    "Повторите попытку позже",
			Service: c.service,
		}
	}
	return &APIError{
		Status:  http.StatusServiceUnavailable,
		Code:    c.service + "_unavailable",
		Message: c.title + " недоступен",
		Hint:    "Повторите попытку через минуту; если ошибка не проходит, сервис упал — сообщите ассистенту",
		Service: c.service,
	}
}

func (c *Client) remoteError(resp *http.Response) *APIError {
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	var body errorBody
	if err := json.Unmarshal(data, &body); err != nil || body.Error == nil || body.Error.Message == "" {
		return c.badResponse(fmt.Sprintf("%s ответил кодом %d без описания ошибки", c.title, resp.StatusCode))
	}
	body.Error.Status = resp.StatusCode
	if body.Error.Service == "" {
		body.Error.Service = c.service
	}
	return body.Error
}

func (c *Client) decode(resp *http.Response, out any) error {
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return c.badResponse(c.title + " вернул некорректный JSON")
	}
	return nil
}

func (c *Client) badResponse(message string) *APIError {
	return &APIError{
		Status:  http.StatusBadGateway,
		Code:    c.service + "_bad_response",
		Message: message,
		Hint:    "Это ошибка в самом сервисе; подробности — в его логах",
		Service: c.service,
	}
}
