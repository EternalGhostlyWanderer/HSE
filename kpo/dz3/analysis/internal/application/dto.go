package application

import (
	"time"

	"dz3/analysis/internal/domain"
)

// SubmitCommand — запрос на проверку: кто сдаёт, какое задание, id файла в хранилище.
type SubmitCommand struct {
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

// ReportDTO — отчёт о проверке: статус, флаг успеха и детали.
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

// StudentSummaryDTO — итог студента по заданию: засчитывается последняя попытка.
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

func toSubmissionDTO(s domain.Submission) SubmissionDTO {
	report := s.GetReport()
	checks := make([]CheckDTO, 0, len(report.GetChecks()))
	for _, c := range report.GetChecks() {
		checks = append(checks, CheckDTO{Rule: c.GetRule(), Verdict: string(c.GetVerdict()), Message: c.GetMessage()})
	}
	artifact := s.GetArtifact()
	return SubmissionDTO{
		ID:           string(s.GetID()),
		StudentID:    s.GetStudent().GetValue(),
		AssignmentID: s.GetAssignment().GetValue(),
		Attempt:      s.GetAttempt(),
		SubmittedAt:  s.GetSubmittedAt(),
		Artifact: ArtifactRefDTO{
			ID:     string(artifact.GetID()),
			Name:   artifact.GetName(),
			Size:   artifact.GetSize(),
			SHA256: artifact.GetChecksum(),
		},
		Report: ReportDTO{
			Status:   string(report.GetStatus()),
			Success:  report.IsSuccess(),
			Language: report.GetLanguage(),
			Checks:   checks,
		},
	}
}
