package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dz3/analysis/internal/application"
	"dz3/analysis/internal/domain"
	"dz3/analysis/internal/infrastructure/archive"
	"dz3/analysis/internal/infrastructure/httpapi"
	"dz3/analysis/internal/infrastructure/memory"
	"dz3/platform/httpx"
	"dz3/platform/system"
)

type fakeStorage struct{ err error }

func (s fakeStorage) Download(context.Context, string) (application.DownloadedArtifact, error) {
	if s.err != nil {
		return application.DownloadedArtifact{}, s.err
	}
	return application.DownloadedArtifact{Name: "main.py", Content: []byte("print(1)\n")}, nil
}

type brokenRepo struct {
	*memory.SubmissionRepository
	err error
}

func (r brokenRepo) Add(context.Context, domain.Submission) error { return r.err }

func newServer(t *testing.T, storage fakeStorage, repo domain.SubmissionRepository) *httptest.Server {
	t.Helper()
	factory := domain.NewSubmissionFactory(repo, system.Clock{}, system.IDGenerator{})
	submissions := application.NewSubmissionUseCase(repo, factory, domain.NewDefaultBuildChecker(), storage,
		archive.NewUnpacker(archive.DefaultLimits()))
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := httpapi.NewHandler(submissions, application.NewReportUseCase(repo), log)
	server := httptest.NewServer(handler.Routes(nil))
	t.Cleanup(server.Close)
	return server
}

type errorBody struct {
	Error httpx.APIError `json:"error"`
}

func post(t *testing.T, url, body string) (*http.Response, errorBody) {
	t.Helper()
	resp, err := http.Post(url+"/submissions", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var decoded errorBody
	data, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(data, &decoded)
	return resp, decoded
}

func TestSubmitAndRead(t *testing.T) {
	server := newServer(t, fakeStorage{}, memory.NewSubmissionRepository())
	resp, err := http.Post(server.URL+"/submissions", "application/json",
		strings.NewReader("{\"student_id\":\"aaivanova\",\"assignment_id\":\"dz-3\",\"artifact_id\":\"art_1\"}"))
	if err != nil {
		t.Fatal(err)
	}
	var created application.SubmissionDTO
	_ = json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || created.ID == "" || resp.Header.Get("Location") != "/submissions/"+created.ID {
		t.Fatalf("статус %d, сдача %+v", resp.StatusCode, created)
	}
	if !created.Report.Success || created.Report.Language != "Python" {
		t.Errorf("main.py — точка входа Python, ожидался зелёный билд; отчёт %+v", created.Report)
	}

	resp, _ = http.Get(server.URL + "/submissions/" + created.ID)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET сдачи: статус %d, ожидался 200", resp.StatusCode)
	}
	resp, _ = http.Get(server.URL + "/assignments/dz-3/reports")
	var summary application.AssignmentSummaryDTO
	_ = json.NewDecoder(resp.Body).Decode(&summary)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || summary.Total != 1 {
		t.Errorf("сводка: статус %d, сдач %d; ожидались 200 и 1", resp.StatusCode, summary.Total)
	}
}

func TestErrorsMapping(t *testing.T) {
	storageDown := httpx.NewError(503, "storage_unavailable", "Сервис хранения файлов недоступен", "")
	storageDown.Service = "storage"
	tests := []struct {
		name        string
		storage     fakeStorage
		repo        domain.SubmissionRepository
		body        string
		wantStatus  int
		wantCode    string
		wantService string
	}{
		{name: "не JSON", body: "student=aaivanova", wantStatus: 400, wantCode: "invalid_json", wantService: ""},
		{name: "неверный студент", body: "{\"student_id\":\"Анна\",\"assignment_id\":\"dz-3\",\"artifact_id\":\"a\"}", wantStatus: 400, wantCode: "invalid_student_id", wantService: "analysis"},
		{name: "неверное задание", body: "{\"student_id\":\"aaivanova\",\"assignment_id\":\"дз\",\"artifact_id\":\"a\"}", wantStatus: 400, wantCode: "invalid_assignment_id", wantService: "analysis"},
		{name: "нет artifact_id", body: "{\"student_id\":\"aaivanova\",\"assignment_id\":\"dz-3\"}", wantStatus: 400, wantCode: "invalid_artifact", wantService: "analysis"},
		{name: "хранилище упало", storage: fakeStorage{err: storageDown}, body: "{\"student_id\":\"aaivanova\",\"assignment_id\":\"dz-3\",\"artifact_id\":\"a\"}", wantStatus: 503, wantCode: "storage_unavailable", wantService: "storage"},
		{name: "гонка попыток", repo: brokenRepo{memory.NewSubmissionRepository(), domain.ErrAttemptTaken}, body: "{\"student_id\":\"aaivanova\",\"assignment_id\":\"dz-3\",\"artifact_id\":\"a\"}", wantStatus: 409, wantCode: "attempt_conflict", wantService: "analysis"},
		{name: "база сломалась", repo: brokenRepo{memory.NewSubmissionRepository(), errors.New("диск полон")}, body: "{\"student_id\":\"aaivanova\",\"assignment_id\":\"dz-3\",\"artifact_id\":\"a\"}", wantStatus: 500, wantCode: "internal", wantService: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := tc.repo
			if repo == nil {
				repo = memory.NewSubmissionRepository()
			}
			server := newServer(t, tc.storage, repo)
			resp, body := post(t, server.URL, tc.body)
			if resp.StatusCode != tc.wantStatus || body.Error.Code != tc.wantCode || body.Error.Service != tc.wantService {
				t.Errorf("статус %d, ошибка %+v; ожидались %d, %q от %q", resp.StatusCode, body.Error, tc.wantStatus, tc.wantCode, tc.wantService)
			}
		})
	}
}

func TestNotFoundAndBadAssignment(t *testing.T) {
	server := newServer(t, fakeStorage{}, memory.NewSubmissionRepository())
	for path, want := range map[string]int{
		"/submissions/sub_404":              404,
		"/assignments/%D0%B4%D0%B7/reports": 400,
		"/health":                           200,
	} {
		resp, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("GET %s: статус %d, ожидался %d", path, resp.StatusCode, want)
		}
	}
}
