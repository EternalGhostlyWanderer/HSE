package memory

import (
	"fmt"

	"dz2/internal/domain"
)

// StudentRepository хранит студентов в порядке добавления
type StudentRepository struct {
	byID  map[domain.StudentID]*domain.Student
	order []domain.StudentID
}

func NewStudentRepository() *StudentRepository {
	return &StudentRepository{byID: make(map[domain.StudentID]*domain.Student)}
}

func (r *StudentRepository) Add(s *domain.Student) error {
	if _, ok := r.byID[s.GetID()]; ok {
		return fmt.Errorf("%w: %s", domain.ErrStudentExists, s.GetID())
	}
	r.byID[s.GetID()] = s
	r.order = append(r.order, s.GetID())
	return nil
}

func (r *StudentRepository) Save(s *domain.Student) error {
	if _, ok := r.byID[s.GetID()]; !ok {
		return fmt.Errorf("%w: %s", domain.ErrStudentNotFound, s.GetID())
	}
	r.byID[s.GetID()] = s
	return nil
}

func (r *StudentRepository) Delete(id domain.StudentID) error {
	if _, ok := r.byID[id]; !ok {
		return fmt.Errorf("%w: %s", domain.ErrStudentNotFound, id)
	}
	delete(r.byID, id)
	for i, x := range r.order {
		if x == id {
			r.order = append(r.order[:i], r.order[i+1:]...)
			break
		}
	}
	return nil
}

func (r *StudentRepository) FindByID(id domain.StudentID) (*domain.Student, error) {
	s, ok := r.byID[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", domain.ErrStudentNotFound, id)
	}
	return s, nil
}

func (r *StudentRepository) FindAll() ([]*domain.Student, error) {
	out := make([]*domain.Student, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.byID[id])
	}
	return out, nil
}

type RubricRepository struct{ rubric *domain.Rubric }

func NewRubricRepository(r *domain.Rubric) *RubricRepository { return &RubricRepository{rubric: r} }

func (r *RubricRepository) Get() (*domain.Rubric, error) { return r.rubric, nil }
func (r *RubricRepository) Save(x *domain.Rubric) error  { r.rubric = x; return nil }

// StatementRepository хранит единственную ведомость
type StatementRepository struct{ statement *domain.Statement }

func NewStatementRepository(g *domain.Statement) *StatementRepository {
	return &StatementRepository{statement: g}
}

func (r *StatementRepository) Get() (*domain.Statement, error) { return r.statement, nil }
func (r *StatementRepository) Save(g *domain.Statement) error  { r.statement = g; return nil }
