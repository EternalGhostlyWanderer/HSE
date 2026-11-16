package domain

import "time"

type Evaluation struct {
	id          EvaluationID
	studentID   StudentID
	criterionID CriterionID
	score       Score
	comment     Comment
	gradedAt    time.Time
}

func (e Evaluation) GetID() EvaluationID         { return e.id }
func (e Evaluation) GetStudentID() StudentID     { return e.studentID }
func (e Evaluation) GetCriterionID() CriterionID { return e.criterionID }
func (e Evaluation) GetScore() Score             { return e.score }
func (e Evaluation) GetComment() Comment         { return e.comment }
func (e Evaluation) GetGradedAt() time.Time      { return e.gradedAt }

// EvaluationFactory Единая точка создания оценки: проверяет, что критерий есть в допустимых и что балл соответствует инварианту
type EvaluationFactory struct{}

func (EvaluationFactory) Create(
	rubric *Rubric,
	id EvaluationID,
	studentID StudentID,
	criterionID CriterionID,
	score Score,
	comment Comment,
	at time.Time,
) (Evaluation, error) {
	criterion, err := rubric.RequireCriterion(criterionID)
	if err != nil {
		return Evaluation{}, err
	}
	if err := criterion.CheckScore(score); err != nil {
		return Evaluation{}, err
	}
	return Evaluation{
		id:          id,
		studentID:   studentID,
		criterionID: criterionID,
		score:       score,
		comment:     comment,
		gradedAt:    at,
	}, nil
}
