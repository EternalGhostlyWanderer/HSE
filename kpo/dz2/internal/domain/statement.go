package domain

import (
	"fmt"
	"time"
)

// Statement — "ведомость"
// Инвариант: по паре (студент, критерий) может быть не более одной оценки
// Ссылки на студента и критерий — только по id
type Statement struct {
	evaluations []Evaluation
	factory     EvaluationFactory
}

func NewStatement() *Statement { return &Statement{} }

func (g *Statement) Grade(
	rubric *Rubric,
	id EvaluationID,
	studentID StudentID,
	criterionID CriterionID,
	score Score,
	comment Comment,
	at time.Time,
) (Evaluation, error) {
	if i := g.indexOf(studentID, criterionID); i >= 0 {
		return Evaluation{}, fmt.Errorf("%w: %s", ErrDuplicateEvaluation, g.evaluations[i].id)
	}
	ev, err := g.factory.Create(rubric, id, studentID, criterionID, score, comment, at)
	if err != nil {
		return Evaluation{}, err
	}
	g.evaluations = append(g.evaluations, ev)
	return ev, nil
}

// Correct заменяет балл и комментарий; диапазон проверяется заново.
func (g *Statement) Correct(
	rubric *Rubric,
	id EvaluationID,
	score Score,
	comment Comment,
	at time.Time,
) (Evaluation, error) {
	i := g.indexByID(id)
	if i < 0 {
		return Evaluation{}, fmt.Errorf("%w: %s", ErrEvaluationNotFound, id)
	}
	criterion, err := rubric.RequireCriterion(g.evaluations[i].criterionID)
	if err != nil {
		return Evaluation{}, err
	}
	if err := criterion.CheckScore(score); err != nil {
		return Evaluation{}, err
	}
	g.evaluations[i].score = score
	g.evaluations[i].comment = comment
	g.evaluations[i].gradedAt = at
	return g.evaluations[i], nil
}

func (g *Statement) Cancel(id EvaluationID) error {
	i := g.indexByID(id)
	if i < 0 {
		return fmt.Errorf("%w: %s", ErrEvaluationNotFound, id)
	}
	g.evaluations = append(g.evaluations[:i], g.evaluations[i+1:]...)
	return nil
}

// RemoveAllOf удаляет оценки студента (при его удалении из курса).
func (g *Statement) RemoveAllOf(studentID StudentID) {
	kept := g.evaluations[:0]
	for _, e := range g.evaluations {
		if e.studentID != studentID {
			kept = append(kept, e)
		}
	}
	g.evaluations = kept
}

func (g *Statement) HasEvaluationsFor(criterionID CriterionID) bool {
	for _, e := range g.evaluations {
		if e.criterionID == criterionID {
			return true
		}
	}
	return false
}

func (g *Statement) EvaluationsOf(studentID StudentID) []Evaluation {
	var out []Evaluation
	for _, e := range g.evaluations {
		if e.studentID == studentID {
			out = append(out, e)
		}
	}
	return out
}

func (g *Statement) indexOf(studentID StudentID, criterionID CriterionID) int {
	for i, e := range g.evaluations {
		if e.studentID == studentID && e.criterionID == criterionID {
			return i
		}
	}
	return -1
}

func (g *Statement) indexByID(id EvaluationID) int {
	for i, e := range g.evaluations {
		if e.id == id {
			return i
		}
	}
	return -1
}
