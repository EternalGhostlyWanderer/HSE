package domain

import (
	"context"
	"time"
)

// SubmissionRepository — порт хранилища сдач. Add сохраняет сдачу вместе с отчётом за одну операцию;
// если номер попытки уже занят параллельной сдачей — ErrAttemptTaken.
type SubmissionRepository interface {
	Add(ctx context.Context, submission Submission) error
	FindByID(ctx context.Context, id SubmissionID) (Submission, error)
	FindByAssignment(ctx context.Context, assignment AssignmentID) ([]Submission, error)
	GetLastAttempt(ctx context.Context, student StudentID, assignment AssignmentID) (int, error)
}

// Clock — порт часов: в тестах время фиксированное.
type Clock interface {
	Now() time.Time
}

// IDGenerator — порт генератора идентификаторов.
type IDGenerator interface {
	NewID(prefix string) string
}
