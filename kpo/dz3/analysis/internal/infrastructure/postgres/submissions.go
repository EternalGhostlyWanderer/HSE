// Package postgres — адаптер SubmissionRepository на PostgreSQL (база analysis, доступ только у этого сервиса).
package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"dz3/analysis/internal/domain"
)

// Schema — таблицы сервиса проверки; применяется при старте.
//
//go:embed schema.sql
var Schema string

const selectColumns = "SELECT id, student_id, assignment_id, attempt, artifact_id, file_name, file_size, " +
	"file_sha256, submitted_at, language, checks FROM submissions "

// SubmissionRepository хранит сдачи вместе с отчётами в таблице submissions.
type SubmissionRepository struct {
	db *sql.DB
}

// NewSubmissionRepository создаёт репозиторий поверх открытого подключения.
func NewSubmissionRepository(db *sql.DB) *SubmissionRepository {
	return &SubmissionRepository{db: db}
}

type checkRow struct {
	Rule    string `json:"rule"`
	Verdict string `json:"verdict"`
	Message string `json:"message"`
}

// Add сохраняет сдачу одним INSERT — сдача и отчёт попадают в базу атомарно.
// Если ту же попытку уже записала параллельная сдача, UNIQUE не даст дубля, и вернётся ErrAttemptTaken.
func (r *SubmissionRepository) Add(ctx context.Context, s domain.Submission) error {
	report := s.GetReport()
	rows := make([]checkRow, 0, len(report.GetChecks()))
	for _, c := range report.GetChecks() {
		rows = append(rows, checkRow{Rule: c.GetRule(), Verdict: string(c.GetVerdict()), Message: c.GetMessage()})
	}
	checks, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("кодирование проверок: %w", err)
	}
	artifact := s.GetArtifact()
	result, err := r.db.ExecContext(ctx,
		"INSERT INTO submissions (id, student_id, assignment_id, attempt, artifact_id, file_name, file_size, "+
			"file_sha256, submitted_at, language, status, checks) "+
			"VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) "+
			"ON CONFLICT (student_id, assignment_id, attempt) DO NOTHING",
		string(s.GetID()), s.GetStudent().GetValue(), s.GetAssignment().GetValue(), s.GetAttempt(),
		string(artifact.GetID()), artifact.GetName(), artifact.GetSize(), artifact.GetChecksum(),
		s.GetSubmittedAt(), report.GetLanguage(), string(report.GetStatus()), string(checks))
	if err != nil {
		return fmt.Errorf("сохранение сдачи %s: %w", s.GetID(), err)
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return fmt.Errorf("%w: попытка %d студента %s", domain.ErrAttemptTaken, s.GetAttempt(), s.GetStudent().GetValue())
	}
	return nil
}

// FindByID ищет сдачу по id.
func (r *SubmissionRepository) FindByID(ctx context.Context, id domain.SubmissionID) (domain.Submission, error) {
	row := r.db.QueryRowContext(ctx, selectColumns+"WHERE id = $1", string(id))
	submission, err := scanSubmission(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Submission{}, fmt.Errorf("%w: %s", domain.ErrSubmissionNotFound, id)
	}
	return submission, err
}

// FindByAssignment возвращает сдачи по заданию от старых к новым.
func (r *SubmissionRepository) FindByAssignment(ctx context.Context, assignment domain.AssignmentID) ([]domain.Submission, error) {
	rows, err := r.db.QueryContext(ctx, selectColumns+"WHERE assignment_id = $1 ORDER BY submitted_at, attempt",
		assignment.GetValue())
	if err != nil {
		return nil, fmt.Errorf("чтение сдач по заданию %s: %w", assignment.GetValue(), err)
	}
	defer rows.Close()
	var submissions []domain.Submission
	for rows.Next() {
		submission, err := scanSubmission(rows)
		if err != nil {
			return nil, err
		}
		submissions = append(submissions, submission)
	}
	return submissions, rows.Err()
}

// GetLastAttempt возвращает номер последней попытки студента по заданию (0 — сдач ещё не было).
func (r *SubmissionRepository) GetLastAttempt(ctx context.Context, student domain.StudentID, assignment domain.AssignmentID) (int, error) {
	var last int
	err := r.db.QueryRowContext(ctx,
		"SELECT COALESCE(MAX(attempt), 0) FROM submissions WHERE student_id = $1 AND assignment_id = $2",
		student.GetValue(), assignment.GetValue()).Scan(&last)
	if err != nil {
		return 0, fmt.Errorf("номер последней попытки: %w", err)
	}
	return last, nil
}

type scanner interface {
	Scan(dest ...any) error
}

// scanSubmission собирает агрегат из строки через те же конструкторы, что проверяют правила при создании.
func scanSubmission(row scanner) (domain.Submission, error) {
	var (
		id, studentRaw, assignmentRaw, artifactID, fileName, checksum, language string
		attempt                                                                 int
		size                                                                    int64
		submittedAt                                                             time.Time
		checksJSON                                                              []byte
	)
	if err := row.Scan(&id, &studentRaw, &assignmentRaw, &attempt, &artifactID, &fileName, &size,
		&checksum, &submittedAt, &language, &checksJSON); err != nil {
		return domain.Submission{}, err
	}
	student, err := domain.NewStudentID(studentRaw)
	if err != nil {
		return domain.Submission{}, err
	}
	assignment, err := domain.NewAssignmentID(assignmentRaw)
	if err != nil {
		return domain.Submission{}, err
	}
	artifact, err := domain.NewArtifactRef(domain.ArtifactID(artifactID), fileName, size, checksum)
	if err != nil {
		return domain.Submission{}, err
	}
	var rows []checkRow
	if err := json.Unmarshal(checksJSON, &rows); err != nil {
		return domain.Submission{}, fmt.Errorf("разбор проверок сдачи %s: %w", id, err)
	}
	checks := make([]domain.CheckResult, 0, len(rows))
	for _, row := range rows {
		check, err := domain.NewCheckResult(row.Rule, domain.Verdict(row.Verdict), row.Message)
		if err != nil {
			return domain.Submission{}, err
		}
		checks = append(checks, check)
	}
	// Статус не читается из базы, а заново выводится из проверок — инвариант отчёта держит домен.
	report, err := domain.NewBuildReport(language, checks)
	if err != nil {
		return domain.Submission{}, err
	}
	return domain.RestoreSubmission(domain.SubmissionID(id), student, assignment, artifact, attempt,
		submittedAt.UTC(), report)
}
