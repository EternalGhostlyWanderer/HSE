package application

import "dz2/internal/domain"

func toStudentDTO(s *domain.Student) StudentDTO {
	return StudentDTO{ID: string(s.GetID()), Name: s.GetName().GetValue()}
}

func toCriterionDTO(c domain.Criterion) CriterionDTO {
	return CriterionDTO{
		ID:       string(c.GetID()),
		Name:     c.GetName(),
		MaxScore: c.GetMaxScore().GetValue(),
		Weight:   c.GetWeight().GetValue(),
	}
}

func criterionName(r *domain.Rubric, id domain.CriterionID) string {
	if c, err := r.RequireCriterion(id); err == nil {
		return c.GetName()
	}
	return string(id)
}

func toEvaluationDTO(e domain.Evaluation, criterion string) EvaluationDTO {
	return EvaluationDTO{
		ID:            string(e.GetID()),
		StudentID:     string(e.GetStudentID()),
		CriterionID:   string(e.GetCriterionID()),
		CriterionName: criterion,
		Score:         e.GetScore().GetValue(),
		Comment:       e.GetComment().GetValue(),
		GradedAt:      e.GetGradedAt(),
	}
}

func toFinalGradeDTO(name string, f domain.FinalGrade) FinalGradeDTO {
	dto := FinalGradeDTO{
		StudentID:   string(f.GetStudentID()),
		StudentName: name,
		Percent:     f.GetPercent().GetValue(),
		OutOfTen:    f.GetPercent().OutOfTen(),
		Graded:      f.GetGradedCount(),
		Total:       f.GetTotalCriteria(),
	}
	for _, r := range f.GetBreakdown() {
		dto.Breakdown = append(dto.Breakdown, BreakdownDTO{
			CriterionID:   string(r.GetCriterionID()),
			CriterionName: r.GetName(),
			Graded:        r.IsGraded(),
			Score:         r.GetScore().GetValue(),
			MaxScore:      r.GetMaxScore().GetValue(),
			Weight:        r.GetWeight().GetValue(),
		})
	}
	return dto
}
