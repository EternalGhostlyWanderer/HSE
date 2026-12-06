// Package application — сценарии сервиса проверки и его порты.
package application

import (
	"context"

	"dz3/analysis/internal/domain"
)

// DownloadedArtifact — файл, полученный из сервиса хранения.
type DownloadedArtifact struct {
	Name    string
	Content []byte
}

// ArtifactSource — выходной порт: забрать файл сдачи по id из сервиса хранения.
// Ошибка «хранилище недоступно» приходит от адаптера уже в едином формате и уходит наружу как есть.
type ArtifactSource interface {
	Download(ctx context.Context, id string) (DownloadedArtifact, error)
}

// Unpacker — выходной порт: превратить файл в дерево исходников. Ошибка распаковки —
// не сбой сервиса, а красный билд, поэтому её разбирает BuildChecker.
type Unpacker interface {
	Unpack(name string, content []byte) (domain.SourceTree, error)
}

// SubmissionService — входной порт для студента: сдать работу и посмотреть результат.
type SubmissionService interface {
	Submit(ctx context.Context, cmd SubmitCommand) (SubmissionDTO, error)
	Get(ctx context.Context, id string) (SubmissionDTO, error)
}

// ReportService — входной порт для преподавателя: сводка по заданию.
type ReportService interface {
	SummarizeAssignment(ctx context.Context, assignmentID string) (AssignmentSummaryDTO, error)
}
