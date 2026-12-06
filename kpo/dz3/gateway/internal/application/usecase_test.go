package application_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"dz3/gateway/internal/application"
	"dz3/platform/httpx"
)

var discardLog = slog.New(slog.NewTextHandler(io.Discard, nil))

// spyStorage — тестовая реализация ArtifactStorage, которая запоминает вызовы.
type spyStorage struct {
	uploadErr error
	deleteErr error
	pingErr   error
	uploaded  []string
	deleted   []string
}

func (s *spyStorage) Upload(_ context.Context, name string, content io.Reader) (application.ArtifactDTO, error) {
	if s.uploadErr != nil {
		return application.ArtifactDTO{}, s.uploadErr
	}
	_, _ = io.ReadAll(content)
	s.uploaded = append(s.uploaded, name)
	return application.ArtifactDTO{ID: "art_1", Name: name}, nil
}

func (s *spyStorage) Download(_ context.Context, id string) (application.FileDTO, error) {
	if id != "art_1" {
		return application.FileDTO{}, httpx.NewError(404, "artifact_not_found", "нет файла", "")
	}
	return application.FileDTO{Name: id, Size: 4, Content: io.NopCloser(strings.NewReader("data"))}, nil
}

func (s *spyStorage) Delete(_ context.Context, id string) error {
	s.deleted = append(s.deleted, id)
	return s.deleteErr
}

func (s *spyStorage) Ping(context.Context) error { return s.pingErr }

// stubBuilds — тестовая реализация BuildService.
type stubBuilds struct {
	submitErr error
	pingErr   error
	submitted []application.SubmitRequest
}

func (b *stubBuilds) Submit(_ context.Context, req application.SubmitRequest) (application.SubmissionDTO, error) {
	if b.submitErr != nil {
		return application.SubmissionDTO{}, b.submitErr
	}
	b.submitted = append(b.submitted, req)
	return application.SubmissionDTO{ID: "sub_1", StudentID: req.StudentID, AssignmentID: req.AssignmentID,
		Artifact: application.ArtifactRefDTO{ID: req.ArtifactID, Name: "dz.zip"}}, nil
}

func (b *stubBuilds) GetSubmission(_ context.Context, id string) (application.SubmissionDTO, error) {
	if id == "sub_lost" {
		return application.SubmissionDTO{ID: id, Artifact: application.ArtifactRefDTO{ID: "art_gone"}}, nil
	}
	if id != "sub_1" {
		return application.SubmissionDTO{}, httpx.NewError(404, "submission_not_found", "нет сдачи", "")
	}
	return application.SubmissionDTO{ID: id, Artifact: application.ArtifactRefDTO{ID: "art_1", Name: "ДЗ.zip"}}, nil
}

func (b *stubBuilds) GetAssignmentReports(_ context.Context, id string) (application.AssignmentSummaryDTO, error) {
	return application.AssignmentSummaryDTO{AssignmentID: id, Total: 3}, nil
}

func (b *stubBuilds) Ping(context.Context) error { return b.pingErr }

func form(student, assignment string) application.SubmitForm {
	return application.SubmitForm{StudentID: student, AssignmentID: assignment, FileName: "dz.zip", Content: strings.NewReader("PK")}
}

func TestSubmitHappyPath(t *testing.T) {
	storage, builds := &spyStorage{}, &stubBuilds{}
	useCase := application.NewSubmissionUseCase(storage, builds, discardLog)
	submission, err := useCase.Submit(context.Background(), form("aaivanova", "dz-3"))
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if submission.ID != "sub_1" || len(builds.submitted) != 1 || builds.submitted[0].ArtifactID != "art_1" {
		t.Errorf("сдача %+v, запросы к analysis %+v: ожидалась проверка файла art_1", submission, builds.submitted)
	}
	if len(storage.deleted) != 0 {
		t.Errorf("при успешной сдаче файл удалён: %v", storage.deleted)
	}
}

func TestSubmitMissingFields(t *testing.T) {
	for _, f := range []application.SubmitForm{form(" ", "dz-3"), form("aaivanova", "")} {
		storage := &spyStorage{}
		_, err := application.NewSubmissionUseCase(storage, &stubBuilds{}, discardLog).Submit(context.Background(), f)
		if !errors.Is(err, application.ErrMissingField) {
			t.Errorf("ошибка %v, ожидалась ErrMissingField", err)
		}
		if len(storage.uploaded) != 0 {
			t.Error("при незаполненной форме файл не должен уходить в хранилище")
		}
	}
}

func TestSubmitStorageDown(t *testing.T) {
	storage := &spyStorage{uploadErr: httpx.NewError(503, "storage_unavailable", "Сервис хранения файлов недоступен", "")}
	builds := &stubBuilds{}
	_, err := application.NewSubmissionUseCase(storage, builds, discardLog).Submit(context.Background(), form("aaivanova", "dz-3"))
	var apiErr *httpx.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "storage_unavailable" {
		t.Errorf("ошибка %v, ожидалась storage_unavailable", err)
	}
	if len(builds.submitted) != 0 {
		t.Error("без сохранённого файла analysis вызываться не должен")
	}
}

func TestSubmitCompensation(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantDeleted bool
	}{
		{name: "analysis недоступен — удалить", err: httpx.NewError(503, "analysis_unavailable", "Сервис проверки недоступен", ""), wantDeleted: true},
		{name: "неверный логин — удалить", err: httpx.NewError(400, "invalid_student_id", "неверный логин", ""), wantDeleted: true},
		{name: "гонка попыток — удалить", err: httpx.NewError(409, "attempt_conflict", "занято", ""), wantDeleted: true},
		{name: "таймаут — исход неизвестен, оставить", err: httpx.NewError(504, "analysis_timeout", "не ответил", ""), wantDeleted: false},
		{name: "500 — исход неизвестен, оставить", err: httpx.NewError(500, "internal", "ошибка", ""), wantDeleted: false},
		{name: "не APIError — оставить", err: errors.New("непонятно что"), wantDeleted: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			storage := &spyStorage{}
			useCase := application.NewSubmissionUseCase(storage, &stubBuilds{submitErr: tc.err}, discardLog)
			if _, err := useCase.Submit(context.Background(), form("aaivanova", "dz-3")); !errors.Is(err, tc.err) {
				t.Errorf("клиент должен получить исходную ошибку, получено %v", err)
			}
			if deleted := len(storage.deleted) == 1; deleted != tc.wantDeleted {
				t.Errorf("файл удалён: %v, ожидалось %v", deleted, tc.wantDeleted)
			}
		})
	}
}

func TestSubmitCompensationFailureKeepsOriginalError(t *testing.T) {
	cause := httpx.NewError(503, "analysis_unavailable", "Сервис проверки недоступен", "")
	storage := &spyStorage{deleteErr: errors.New("storage тоже упал")}
	_, err := application.NewSubmissionUseCase(storage, &stubBuilds{submitErr: cause}, discardLog).Submit(context.Background(), form("aaivanova", "dz-3"))
	if !errors.Is(err, cause) {
		t.Errorf("ошибка %v, ожидалась исходная analysis_unavailable", err)
	}
}

func TestDownloadFile(t *testing.T) {
	useCase := application.NewSubmissionUseCase(&spyStorage{}, &stubBuilds{}, discardLog)
	file, err := useCase.DownloadFile(context.Background(), "sub_1")
	if err != nil {
		t.Fatalf("DownloadFile: %v", err)
	}
	defer file.Content.Close()
	if file.Name != "ДЗ.zip" {
		t.Errorf("имя %q: ожидалось исходное имя из сдачи «ДЗ.zip»", file.Name)
	}
	if _, err := useCase.DownloadFile(context.Background(), "sub_404"); err == nil {
		t.Error("для неизвестной сдачи ожидалась ошибка")
	}
	if _, err := useCase.DownloadFile(context.Background(), "sub_lost"); err == nil {
		t.Error("если файла нет в хранилище, ожидалась ошибка")
	}
	if got, err := useCase.Get(context.Background(), "sub_1"); err != nil || got.ID != "sub_1" {
		t.Errorf("Get вернул %+v, %v", got, err)
	}
}

func TestReportsAndHealth(t *testing.T) {
	builds := &stubBuilds{}
	summary, err := application.NewReportUseCase(builds).GetAssignmentReports(context.Background(), "dz-3")
	if err != nil || summary.Total != 3 {
		t.Errorf("сводка %+v, %v", summary, err)
	}

	healthy := application.NewHealthUseCase(&spyStorage{}, builds, time.Second).Check(context.Background())
	if healthy.Status != "ok" || healthy.Services["storage"] != "ok" || healthy.Services["analysis"] != "ok" {
		t.Errorf("состояние %+v, ожидалось ok у всех", healthy)
	}
	storageDown := &spyStorage{pingErr: errors.New("Сервис хранения файлов недоступен")}
	degraded := application.NewHealthUseCase(storageDown, builds, time.Second).Check(context.Background())
	if degraded.Status != "degraded" || degraded.Services["storage"] != "Сервис хранения файлов недоступен" || degraded.Services["gateway"] != "ok" {
		t.Errorf("состояние %+v, ожидалось degraded с причиной у storage", degraded)
	}
}
