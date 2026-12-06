// Package application — сценарии API Gateway. Своей предметной логики у шлюза нет, поэтому нет и слоя domain:
// шлюз только ведёт сценарий «сохранить → проверить» и переводит сбои соседей в понятные ответы.
package application

import (
	"io"
	"time"
)

// Структуры ниже — контракт соседних сервисов со стороны потребителя. Импортировать их из analysis
// нельзя (internal), и это правильно: сервисы связаны только форматом JSON, а не общим кодом.

// ArtifactDTO — метаданные файла в сервисе хранения.
type ArtifactDTO struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	SHA256   string    `json:"sha256"`
	StoredAt time.Time `json:"stored_at"`
}

// FileDTO — содержимое файла для скачивания; Content закрывает вызывающий.
type FileDTO struct {
	Name    string
	Size    int64
	Content io.ReadCloser
}

// SubmitForm — что прислал студент.
type SubmitForm struct {
	StudentID    string
	AssignmentID string
	FileName     string
	Content      io.Reader
}

// SubmitRequest — запрос к сервису проверки.
type SubmitRequest struct {
	StudentID    string `json:"student_id"`
	AssignmentID string `json:"assignment_id"`
	ArtifactID   string `json:"artifact_id"`
}

// ArtifactRefDTO — какой файл проверяли.
type ArtifactRefDTO struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// CheckDTO — одна проверка в отчёте.
type CheckDTO struct {
	Rule    string `json:"rule"`
	Verdict string `json:"verdict"`
	Message string `json:"message"`
}

// ReportDTO — отчёт о проверке.
type ReportDTO struct {
	Status   string     `json:"status"`
	Success  bool       `json:"success"`
	Language string     `json:"language"`
	Checks   []CheckDTO `json:"checks"`
}

// SubmissionDTO — сдача вместе с отчётом.
type SubmissionDTO struct {
	ID           string         `json:"id"`
	StudentID    string         `json:"student_id"`
	AssignmentID string         `json:"assignment_id"`
	Attempt      int            `json:"attempt"`
	SubmittedAt  time.Time      `json:"submitted_at"`
	Artifact     ArtifactRefDTO `json:"artifact"`
	Report       ReportDTO      `json:"report"`
}

// StudentSummaryDTO — итог студента по заданию.
type StudentSummaryDTO struct {
	StudentID  string        `json:"student_id"`
	Attempts   int           `json:"attempts"`
	EverPassed bool          `json:"ever_passed"`
	Latest     SubmissionDTO `json:"latest"`
}

// AssignmentSummaryDTO — сводка по заданию для преподавателя.
type AssignmentSummaryDTO struct {
	AssignmentID   string              `json:"assignment_id"`
	Total          int                 `json:"total"`
	Passed         int                 `json:"passed"`
	Failed         int                 `json:"failed"`
	StudentsPassed int                 `json:"students_passed"`
	Students       []StudentSummaryDTO `json:"students"`
	Submissions    []SubmissionDTO     `json:"submissions"`
}

// HealthDTO — состояние шлюза и соседей.
type HealthDTO struct {
	Status   string            `json:"status"`
	Services map[string]string `json:"services"`
}
