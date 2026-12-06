// Package memory — SubmissionRepository в памяти: для запуска без PostgreSQL (-db=memory) и для тестов.
package memory

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"dz3/analysis/internal/domain"
)

type attemptKey struct {
	student    string
	assignment string
	attempt    int
}

// SubmissionRepository хранит сдачи в map и повторяет правило уникальности попытки из PostgreSQL.
type SubmissionRepository struct {
	mu          sync.RWMutex
	submissions map[domain.SubmissionID]domain.Submission
	attempts    map[attemptKey]bool
}

// NewSubmissionRepository создаёт пустой репозиторий.
func NewSubmissionRepository() *SubmissionRepository {
	return &SubmissionRepository{
		submissions: make(map[domain.SubmissionID]domain.Submission),
		attempts:    make(map[attemptKey]bool),
	}
}

// Add сохраняет сдачу; занятый номер попытки — ErrAttemptTaken.
func (r *SubmissionRepository) Add(_ context.Context, s domain.Submission) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := attemptKey{student: s.GetStudent().GetValue(), assignment: s.GetAssignment().GetValue(), attempt: s.GetAttempt()}
	if r.attempts[key] {
		return fmt.Errorf("%w: попытка %d студента %s", domain.ErrAttemptTaken, s.GetAttempt(), key.student)
	}
	r.attempts[key] = true
	r.submissions[s.GetID()] = s
	return nil
}

// FindByID ищет сдачу по id.
func (r *SubmissionRepository) FindByID(_ context.Context, id domain.SubmissionID) (domain.Submission, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.submissions[id]
	if !ok {
		return domain.Submission{}, fmt.Errorf("%w: %s", domain.ErrSubmissionNotFound, id)
	}
	return s, nil
}

// FindByAssignment возвращает сдачи по заданию от старых к новым.
func (r *SubmissionRepository) FindByAssignment(_ context.Context, assignment domain.AssignmentID) ([]domain.Submission, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var found []domain.Submission
	for _, s := range r.submissions {
		if s.GetAssignment() == assignment {
			found = append(found, s)
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if !found[i].GetSubmittedAt().Equal(found[j].GetSubmittedAt()) {
			return found[i].GetSubmittedAt().Before(found[j].GetSubmittedAt())
		}
		return found[i].GetAttempt() < found[j].GetAttempt()
	})
	return found, nil
}

// GetLastAttempt возвращает номер последней попытки (0 — сдач не было).
func (r *SubmissionRepository) GetLastAttempt(_ context.Context, student domain.StudentID, assignment domain.AssignmentID) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	last := 0
	for _, s := range r.submissions {
		if s.GetStudent() == student && s.GetAssignment() == assignment && s.GetAttempt() > last {
			last = s.GetAttempt()
		}
	}
	return last, nil
}
