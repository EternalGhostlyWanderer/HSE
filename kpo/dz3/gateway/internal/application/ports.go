package application

import (
	"context"
	"errors"
	"io"
)

// ErrMissingField — в форме сдачи не заполнено обязательное поле. Шлюз проверяет только наличие:
// правила формата знает сервис проверки, и дублировать их здесь значит разъехаться при первой правке.
var ErrMissingField = errors.New("не заполнено обязательное поле")

// ArtifactStorage — выходной порт к сервису хранения.
type ArtifactStorage interface {
	Upload(ctx context.Context, name string, content io.Reader) (ArtifactDTO, error)
	Download(ctx context.Context, id string) (FileDTO, error)
	Delete(ctx context.Context, id string) error
	Ping(ctx context.Context) error
}

// BuildService — выходной порт к сервису проверки.
type BuildService interface {
	Submit(ctx context.Context, req SubmitRequest) (SubmissionDTO, error)
	GetSubmission(ctx context.Context, id string) (SubmissionDTO, error)
	GetAssignmentReports(ctx context.Context, assignmentID string) (AssignmentSummaryDTO, error)
	Ping(ctx context.Context) error
}

// SubmissionService — входной порт для студента.
type SubmissionService interface {
	Submit(ctx context.Context, form SubmitForm) (SubmissionDTO, error)
	Get(ctx context.Context, id string) (SubmissionDTO, error)
	DownloadFile(ctx context.Context, submissionID string) (FileDTO, error)
}

// ReportService — входной порт для преподавателя.
type ReportService interface {
	GetAssignmentReports(ctx context.Context, assignmentID string) (AssignmentSummaryDTO, error)
}

// HealthService — входной порт мониторинга.
type HealthService interface {
	Check(ctx context.Context) HealthDTO
}
