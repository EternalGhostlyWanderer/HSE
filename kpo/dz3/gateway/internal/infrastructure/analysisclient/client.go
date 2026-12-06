// Package analysisclient — адаптер порта BuildService: HTTP-клиент сервиса проверки.
package analysisclient

import (
	"context"
	"net/url"
	"time"

	"dz3/gateway/internal/application"
	"dz3/platform/httpx"
)

// Client — GoF Adapter: сценарий видит методы «сдать», «получить», «сводка», а не URL и JSON.
type Client struct {
	http *httpx.Client
}

// NewClient создаёт клиент; таймаут должен покрывать распаковку и проверку архива.
func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{http: httpx.NewClient("analysis", "Сервис проверки", baseURL, timeout)}
}

// Submit запускает проверку сохранённого файла.
func (c *Client) Submit(ctx context.Context, req application.SubmitRequest) (application.SubmissionDTO, error) {
	var submission application.SubmissionDTO
	err := c.http.PostJSON(ctx, "/submissions", req, &submission)
	return submission, err
}

// GetSubmission возвращает сдачу с отчётом.
func (c *Client) GetSubmission(ctx context.Context, id string) (application.SubmissionDTO, error) {
	var submission application.SubmissionDTO
	err := c.http.GetJSON(ctx, "/submissions/"+url.PathEscape(id), &submission)
	return submission, err
}

// GetAssignmentReports возвращает сводку по заданию.
func (c *Client) GetAssignmentReports(ctx context.Context, assignmentID string) (application.AssignmentSummaryDTO, error) {
	var summary application.AssignmentSummaryDTO
	err := c.http.GetJSON(ctx, "/assignments/"+url.PathEscape(assignmentID)+"/reports", &summary)
	return summary, err
}

// Ping проверяет, что сервис проверки жив.
func (c *Client) Ping(ctx context.Context) error {
	return c.http.Ping(ctx)
}
