package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dz3/gateway/internal/application"
	"dz3/gateway/internal/infrastructure/httpapi"
	"dz3/gateway/internal/infrastructure/web"
	"dz3/platform/httpx"
)

var passedSubmission = application.SubmissionDTO{
	ID: "sub_1", StudentID: "aaivanova", AssignmentID: "dz-3", Attempt: 2,
	SubmittedAt: time.Date(2026, 11, 20, 12, 30, 0, 0, time.UTC),
	Artifact:    application.ArtifactRefDTO{ID: "art_1", Name: "dz.zip", Size: 2048, SHA256: strings.Repeat("a", 64)},
	Report: application.ReportDTO{Status: "passed", Success: true, Language: "Go", Checks: []application.CheckDTO{
		{Rule: "syntax", Verdict: "passed", Message: "ок"},
		{Rule: "readme", Verdict: "warning", Message: "нет README"},
	}},
}

// fakeServices — тестовая реализация всех трёх входных портов шлюза.
type fakeServices struct {
	submitErr error
	lastForm  application.SubmitForm
}

func (f *fakeServices) Submit(_ context.Context, form application.SubmitForm) (application.SubmissionDTO, error) {
	f.lastForm = form
	if f.submitErr != nil {
		return application.SubmissionDTO{}, f.submitErr
	}
	return passedSubmission, nil
}

func (f *fakeServices) Get(_ context.Context, id string) (application.SubmissionDTO, error) {
	if id != "sub_1" {
		return application.SubmissionDTO{}, httpx.NewError(404, "submission_not_found", "Сдача не найдена", "Проверьте id")
	}
	return passedSubmission, nil
}

func (f *fakeServices) DownloadFile(_ context.Context, id string) (application.FileDTO, error) {
	if id != "sub_1" {
		return application.FileDTO{}, httpx.NewError(404, "submission_not_found", "Сдача не найдена", "")
	}
	return application.FileDTO{Name: "ДЗ.zip", Size: 2, Content: io.NopCloser(strings.NewReader("PK"))}, nil
}

func (f *fakeServices) GetAssignmentReports(_ context.Context, id string) (application.AssignmentSummaryDTO, error) {
	if id == "down" {
		return application.AssignmentSummaryDTO{}, httpx.NewError(503, "analysis_unavailable", "Сервис проверки недоступен", "")
	}
	summary := application.AssignmentSummaryDTO{AssignmentID: id, Students: []application.StudentSummaryDTO{}}
	if id == "dz-3" {
		summary.Total, summary.Passed, summary.StudentsPassed = 1, 1, 1
		summary.Students = []application.StudentSummaryDTO{{StudentID: "aaivanova", Attempts: 2, EverPassed: true, Latest: passedSubmission}}
	}
	return summary, nil
}

func (f *fakeServices) Check(context.Context) application.HealthDTO {
	return application.HealthDTO{Status: "ok", Services: map[string]string{"gateway": "ok"}}
}

func newServer(t *testing.T, services *fakeServices) *httptest.Server {
	t.Helper()
	pages, err := web.NewRenderer()
	if err != nil {
		t.Fatalf("шаблоны: %v", err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := httpapi.NewHandler(services, services, services, pages, []byte("openapi: 3.0.3"), 1<<10, log)
	server := httptest.NewServer(handler.Routes())
	t.Cleanup(server.Close)
	return server
}

func submissionForm(t *testing.T, withFile bool, fileSize int) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if withFile {
		part, _ := writer.CreateFormFile("file", "dz.zip")
		_, _ = part.Write(bytes.Repeat([]byte("x"), fileSize))
	}
	_ = writer.WriteField("student_id", "aaivanova")
	_ = writer.WriteField("assignment_id", "dz-3")
	_ = writer.Close()
	return &buf, writer.FormDataContentType()
}

func get(t *testing.T, url string) (*http.Response, string) {
	t.Helper()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp, string(body)
}

func TestSubmitThroughGateway(t *testing.T) {
	services := &fakeServices{}
	server := newServer(t, services)
	body, contentType := submissionForm(t, true, 10)
	resp, err := http.Post(server.URL+"/submissions", contentType, body)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var view struct {
		ID    string            `json:"id"`
		Links map[string]string `json:"links"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&view)
	if resp.StatusCode != http.StatusCreated || view.ID != "sub_1" || view.Links["card"] != "/submissions/sub_1/card" {
		t.Errorf("статус %d, ответ %+v", resp.StatusCode, view)
	}
	if services.lastForm.StudentID != "aaivanova" || services.lastForm.AssignmentID != "dz-3" || services.lastForm.FileName != "dz.zip" {
		t.Errorf("в сценарий ушла форма %+v", services.lastForm)
	}
}

func TestSubmitErrors(t *testing.T) {
	noFile, noFileType := submissionForm(t, false, 0)
	tooLarge, tooLargeType := submissionForm(t, true, 3<<20)
	ok, okType := submissionForm(t, true, 10)
	ok2, ok2Type := submissionForm(t, true, 10)
	ok3, ok3Type := submissionForm(t, true, 10)
	tests := []struct {
		name        string
		submitErr   error
		body        io.Reader
		contentType string
		wantStatus  int
		wantCode    string
	}{
		{name: "не multipart", body: strings.NewReader("{}"), contentType: "application/json", wantStatus: 400, wantCode: "file_missing"},
		{name: "нет файла", body: noFile, contentType: noFileType, wantStatus: 400, wantCode: "file_missing"},
		{name: "слишком большой", body: tooLarge, contentType: tooLargeType, wantStatus: 413, wantCode: "file_too_large"},
		{name: "пустое поле", submitErr: application.ErrMissingField, body: ok, contentType: okType, wantStatus: 400, wantCode: "missing_field"},
		{name: "analysis упал", submitErr: httpx.NewError(503, "analysis_unavailable", "Сервис проверки недоступен", ""), body: ok2, contentType: ok2Type, wantStatus: 503, wantCode: "analysis_unavailable"},
		{name: "неизвестная ошибка", submitErr: errors.New("что-то сломалось"), body: ok3, contentType: ok3Type, wantStatus: 500, wantCode: "internal"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := newServer(t, &fakeServices{submitErr: tc.submitErr})
			resp, err := http.Post(server.URL+"/submissions", tc.contentType, tc.body)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			var body struct {
				Error httpx.APIError `json:"error"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&body)
			if resp.StatusCode != tc.wantStatus || body.Error.Code != tc.wantCode {
				t.Errorf("статус %d, код %q; ожидались %d и %q", resp.StatusCode, body.Error.Code, tc.wantStatus, tc.wantCode)
			}
		})
	}
}

func TestReadEndpoints(t *testing.T) {
	server := newServer(t, &fakeServices{})
	tests := []struct {
		path            string
		wantStatus      int
		wantContentType string
		wantContains    []string
	}{
		{path: "/", wantStatus: 302},
		{path: "/submissions/sub_1", wantStatus: 200, wantContentType: "application/json", wantContains: []string{"\"links\"", "\"board\": \"/assignments/dz-3/board\""}},
		{path: "/submissions/sub_404", wantStatus: 404, wantContentType: "application/json", wantContains: []string{"submission_not_found"}},
		{path: "/submissions/sub_1/card", wantStatus: 200, wantContentType: "text/html", wantContains: []string{"Собирается", "Если зелёное — можно спать", "aaivanova", "2.00 КБ", "aaaaaaaaaaaa…", "⚠", "20.11.2026 12:30 UTC"}},
		{path: "/submissions/sub_404/card", wantStatus: 404, wantContentType: "text/html", wantContains: []string{"Сдача не найдена", "Подсказка: Проверьте id"}},
		{path: "/submissions/sub_1/badge.svg", wantStatus: 200, wantContentType: "image/svg+xml", wantContains: []string{"<svg", "passed", "#2ea44f"}},
		{path: "/submissions/sub_404/badge.svg", wantStatus: 404, wantContentType: "application/json"},
		{path: "/submissions/sub_1/file", wantStatus: 200, wantContentType: "application/octet-stream", wantContains: []string{"PK"}},
		{path: "/submissions/sub_404/file", wantStatus: 404},
		{path: "/assignments/dz-3/reports", wantStatus: 200, wantContentType: "application/json", wantContains: []string{"\"total\": 1"}},
		{path: "/assignments/down/reports", wantStatus: 503, wantContains: []string{"analysis_unavailable"}},
		{path: "/assignments/dz-3/board", wantStatus: 200, wantContentType: "text/html", wantContains: []string{"Задание dz-3", "✔ passed", "/submissions/sub_1/card"}},
		{path: "/assignments/dz-9/board", wantStatus: 200, wantContains: []string{"ещё никто не сдавал"}},
		{path: "/assignments/down/board", wantStatus: 503, wantContentType: "text/html", wantContains: []string{"Сервис проверки недоступен"}},
		{path: "/health", wantStatus: 200, wantContains: []string{"\"status\": \"ok\""}},
		{path: "/docs", wantStatus: 200, wantContentType: "text/html", wantContains: []string{"swagger-ui", "/openapi.yaml"}},
		{path: "/openapi.yaml", wantStatus: 200, wantContentType: "application/yaml", wantContains: []string{"openapi: 3.0.3"}},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			resp, body := get(t, server.URL+tc.path)
			if resp.StatusCode != tc.wantStatus {
				t.Errorf("статус %d, ожидался %d; тело: %s", resp.StatusCode, tc.wantStatus, body)
			}
			if !strings.HasPrefix(resp.Header.Get("Content-Type"), tc.wantContentType) {
				t.Errorf("Content-Type %q, ожидался %q", resp.Header.Get("Content-Type"), tc.wantContentType)
			}
			for _, want := range tc.wantContains {
				if !strings.Contains(body, want) {
					t.Errorf("в ответе нет %q", want)
				}
			}
		})
	}
}
