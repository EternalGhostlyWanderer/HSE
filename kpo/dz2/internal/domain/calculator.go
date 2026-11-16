package domain

type FinalGradeCalculator struct {
	strategy ScoringStrategy
}

func NewFinalGradeCalculator(strategy ScoringStrategy) (*FinalGradeCalculator, error) {
	if strategy == nil {
		return nil, ErrNilStrategy
	}
	return &FinalGradeCalculator{strategy: strategy}, nil
}

func (c *FinalGradeCalculator) GetName() string { return c.strategy.GetName() }

func (c *FinalGradeCalculator) Calculate(studentID StudentID, rubric *Rubric, evals []Evaluation) (FinalGrade, error) {
	criteria := rubric.GetCriteria()
	results := make([]CriterionResult, 0, len(criteria))
	graded := 0

	for _, cr := range criteria {
		res := CriterionResult{
			criterionID: cr.id,
			name:        cr.name,
			maxScore:    cr.maxScore,
			weight:      cr.weight,
		}
		for _, e := range evals {
			if e.studentID == studentID && e.criterionID == cr.id {
				res.score = e.score
				res.graded = true
				graded++
				break
			}
		}
		results = append(results, res)
	}

	percent, err := c.strategy.Compute(results)
	if err != nil {
		return FinalGrade{}, err
	}
	return FinalGrade{
		studentID:     studentID,
		percent:       percent,
		breakdown:     results,
		gradedCount:   graded,
		totalCriteria: len(criteria),
	}, nil
}
