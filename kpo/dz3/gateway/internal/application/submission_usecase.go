package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"dz3/platform/httpx"
)

// SubmissionUseCase — оркестрация сдачи: storage (сохранить) → analysis (проверить) → ответ клиенту.
// Если проверка не состоялась, файл удаляется — компенсирующее действие в духе паттерна Saga.
type SubmissionUseCase struct {
	storage ArtifactStorage
	builds  BuildService
	log     *slog.Logger
}

// NewSubmissionUseCase собирает сценарий.
func NewSubmissionUseCase(storage ArtifactStorage, builds BuildService, log *slog.Logger) *SubmissionUseCase {
	return &SubmissionUseCase{storage: storage, builds: builds, log: log}
}

// Submit сохраняет файл и синхронно запускает проверку.
func (u *SubmissionUseCase) Submit(ctx context.Context, form SubmitForm) (SubmissionDTO, error) {
	if strings.TrimSpace(form.StudentID) == "" {
		return SubmissionDTO{}, fmt.Errorf("%w: student_id", ErrMissingField)
	}
	if strings.TrimSpace(form.AssignmentID) == "" {
		return SubmissionDTO{}, fmt.Errorf("%w: assignment_id", ErrMissingField)
	}
	artifact, err := u.storage.Upload(ctx, form.FileName, form.Content)
	if err != nil {
		return SubmissionDTO{}, err
	}
	submission, err := u.builds.Submit(ctx, SubmitRequest{
		StudentID:    form.StudentID,
		AssignmentID: form.AssignmentID,
		ArtifactID:   artifact.ID,
	})
	if err != nil {
		u.compensate(ctx, artifact.ID, err)
		return SubmissionDTO{}, err
	}
	return submission, nil
}

// Get возвращает сдачу с отчётом.
func (u *SubmissionUseCase) Get(ctx context.Context, id string) (SubmissionDTO, error) {
	return u.builds.GetSubmission(ctx, id)
}

// DownloadFile отдаёт исходник сдачи: id файла знает analysis, содержимое — storage.
func (u *SubmissionUseCase) DownloadFile(ctx context.Context, submissionID string) (FileDTO, error) {
	submission, err := u.builds.GetSubmission(ctx, submissionID)
	if err != nil {
		return FileDTO{}, err
	}
	file, err := u.storage.Download(ctx, submission.Artifact.ID)
	if err != nil {
		return FileDTO{}, err
	}
	file.Name = submission.Artifact.Name
	return file, nil
}

// compensate удаляет файл несостоявшейся сдачи, но только если сдача точно не сохранилась:
// 4xx и 503 значат «analysis её не записал». При 504 и прочих 5xx исход неизвестен — analysis мог
// успеть сохранить сдачу, и удалить её файл было бы хуже, чем оставить лишний.
func (u *SubmissionUseCase) compensate(ctx context.Context, artifactID string, cause error) {
	requestID := httpx.RequestIDFrom(ctx)
	if !isDefinitelyNotSaved(cause) {
		u.log.Warn("исход проверки неизвестен, файл оставлен", "artifact_id", artifactID, "cause", cause, "request_id", requestID)
		return
	}
	// Контекст отвязан от запроса: убрать файл нужно, даже если клиент уже отключился.
	if err := u.storage.Delete(context.WithoutCancel(ctx), artifactID); err != nil {
		u.log.Warn("не удалось удалить файл несостоявшейся сдачи", "artifact_id", artifactID, "error", err, "request_id", requestID)
		return
	}
	u.log.Info("файл несостоявшейся сдачи удалён", "artifact_id", artifactID, "request_id", requestID)
}

func isDefinitelyNotSaved(err error) bool {
	var apiErr *httpx.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return apiErr.Status < http.StatusInternalServerError || apiErr.Status == http.StatusServiceUnavailable
}
