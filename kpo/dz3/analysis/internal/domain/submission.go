package domain

import (
	"context"
	"fmt"
	"time"
)

// SubmissionID — идентификатор сдачи; правил нет, нужна только типобезопасность.
type SubmissionID string

// ArtifactID — id файла в сервисе хранения.
type ArtifactID string

// ArtifactRef — ссылка на проверенный файл: id в хранилище, имя, размер и SHA-256.
// Контрольная сумма фиксирует, что именно проверяли, даже если файл потом перезальют.
type ArtifactRef struct {
	id       ArtifactID
	name     string
	size     int64
	checksum string
}

// NewArtifactRef проверяет, что ссылка полная.
func NewArtifactRef(id ArtifactID, name string, size int64, checksum string) (ArtifactRef, error) {
	if id == "" || name == "" || size < 0 || len(checksum) != 64 {
		return ArtifactRef{}, fmt.Errorf("%w: id=%q, имя=%q, размер=%d", ErrInvalidArtifactRef, id, name, size)
	}
	return ArtifactRef{id: id, name: name, size: size, checksum: checksum}, nil
}

// GetID возвращает id файла в хранилище.
func (a ArtifactRef) GetID() ArtifactID {
	return a.id
}

// GetName возвращает имя файла.
func (a ArtifactRef) GetName() string {
	return a.name
}

// GetSize возвращает размер в байтах.
func (a ArtifactRef) GetSize() int64 {
	return a.size
}

// GetChecksum возвращает SHA-256 содержимого.
func (a ArtifactRef) GetChecksum() string {
	return a.checksum
}

// Submission — агрегат «сдача»: кто, по какому заданию, какой файл, какая попытка, когда и чем кончилась проверка.
// Отчёт — часть агрегата: он появляется вместе со сдачей и сохраняется в той же транзакции.
type Submission struct {
	id          SubmissionID
	student     StudentID
	assignment  AssignmentID
	artifact    ArtifactRef
	attempt     int
	submittedAt time.Time
	report      BuildReport
}

func newSubmission(id SubmissionID, student StudentID, assignment AssignmentID, artifact ArtifactRef,
	attempt int, submittedAt time.Time, report BuildReport) (Submission, error) {
	if id == "" || attempt < 1 {
		return Submission{}, fmt.Errorf("%w: id=%q, попытка %d", ErrInvalidSubmission, id, attempt)
	}
	return Submission{id: id, student: student, assignment: assignment, artifact: artifact,
		attempt: attempt, submittedAt: submittedAt, report: report}, nil
}

// RestoreSubmission — только для репозиториев: восстановить сохранённую сдачу.
// Новые сдачи создаёт SubmissionFactory — только она знает, какой номер у следующей попытки.
func RestoreSubmission(id SubmissionID, student StudentID, assignment AssignmentID, artifact ArtifactRef,
	attempt int, submittedAt time.Time, report BuildReport) (Submission, error) {
	return newSubmission(id, student, assignment, artifact, attempt, submittedAt, report)
}

// GetID возвращает id сдачи.
func (s Submission) GetID() SubmissionID {
	return s.id
}

// GetStudent возвращает студента.
func (s Submission) GetStudent() StudentID {
	return s.student
}

// GetAssignment возвращает задание.
func (s Submission) GetAssignment() AssignmentID {
	return s.assignment
}

// GetArtifact возвращает ссылку на проверенный файл.
func (s Submission) GetArtifact() ArtifactRef {
	return s.artifact
}

// GetAttempt возвращает номер попытки (с 1).
func (s Submission) GetAttempt() int {
	return s.attempt
}

// GetSubmittedAt возвращает время сдачи.
func (s Submission) GetSubmittedAt() time.Time {
	return s.submittedAt
}

// GetReport возвращает отчёт о проверке.
func (s Submission) GetReport() BuildReport {
	return s.report
}

// SubmissionFactory — GoF Factory: собирает сдачу целиком — id, время, номер попытки и отчёт.
// Номер попытки зависит от прошлых сдач, поэтому конструктор сдачи неэкспортируемый и в обход фабрики её не создать.
type SubmissionFactory struct {
	submissions SubmissionRepository
	clock       Clock
	ids         IDGenerator
}

// NewSubmissionFactory создаёт фабрику.
func NewSubmissionFactory(submissions SubmissionRepository, clock Clock, ids IDGenerator) *SubmissionFactory {
	return &SubmissionFactory{submissions: submissions, clock: clock, ids: ids}
}

// Create создаёт очередную попытку студента по заданию.
func (f *SubmissionFactory) Create(ctx context.Context, student StudentID, assignment AssignmentID,
	artifact ArtifactRef, report BuildReport) (Submission, error) {
	last, err := f.submissions.GetLastAttempt(ctx, student, assignment)
	if err != nil {
		return Submission{}, err
	}
	return newSubmission(SubmissionID(f.ids.NewID("sub")), student, assignment, artifact,
		last+1, f.clock.Now(), report)
}
