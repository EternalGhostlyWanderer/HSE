package domain

import (
	"fmt"
	"strings"
)

type Criterion struct {
	id       CriterionID
	name     string
	maxScore MaxScore
	weight   Weight
}

func (c Criterion) GetID() CriterionID    { return c.id }
func (c Criterion) GetName() string       { return c.name }
func (c Criterion) GetMaxScore() MaxScore { return c.maxScore }
func (c Criterion) GetWeight() Weight     { return c.weight }

func (c Criterion) CheckScore(score Score) error {
	if score.GetValue() > c.maxScore.GetValue() {
		return fmt.Errorf("%w: %s при максимуме %s (критерий «%s»)",
			ErrScoreOutOfRange, formatNumber(score.GetValue()), formatNumber(c.maxScore.GetValue()), c.name)
	}
	return nil
}

// Rubric Инварианты: названия критериев уникальны, max > 0 и weight > 0
type Rubric struct {
	title    string
	criteria []Criterion
}

func NewRubric(title string) *Rubric {
	return &Rubric{title: title}
}

func (r *Rubric) GetTitle() string { return r.title }

func (r *Rubric) AddCriterion(id CriterionID, name string, max MaxScore, weight Weight) (Criterion, error) {
	title := strings.Join(strings.Fields(name), " ") // убирает крайние и повторные пробелы
	if title == "" {
		return Criterion{}, ErrInvalidCriterionName
	}
	for _, c := range r.criteria {
		if strings.EqualFold(c.name, title) {
			return Criterion{}, fmt.Errorf("%w: «%s»", ErrDuplicateCriterion, title)
		}
	}
	c := Criterion{id: id, name: title, maxScore: max, weight: weight}
	r.criteria = append(r.criteria, c)
	return c, nil
}

func (r *Rubric) RemoveCriterion(id CriterionID) error {
	for i, c := range r.criteria {
		if c.id == id {
			r.criteria = append(r.criteria[:i], r.criteria[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("%w: %s", ErrCriterionNotFound, id)
}

// RequireCriterion — инвариант оценка только по критерию из допустимых
func (r *Rubric) RequireCriterion(id CriterionID) (Criterion, error) {
	for _, c := range r.criteria {
		if c.id == id {
			return c, nil
		}
	}
	return Criterion{}, fmt.Errorf("%w: %s", ErrCriterionNotFound, id)
}

func (r *Rubric) GetCriteria() []Criterion {
	out := make([]Criterion, len(r.criteria))
	copy(out, r.criteria)
	return out
}
