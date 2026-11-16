package application

import "time"

type StudentDTO struct {
	ID   string
	Name string
}

type CriterionDTO struct {
	ID       string
	Name     string
	MaxScore float64
	Weight   float64
}

type EvaluationDTO struct {
	ID            string
	StudentID     string
	CriterionID   string
	CriterionName string
	Score         float64
	Comment       string
	GradedAt      time.Time
}

type BreakdownDTO struct {
	CriterionID   string
	CriterionName string
	Graded        bool
	Score         float64
	MaxScore      float64
	Weight        float64
}

type FinalGradeDTO struct {
	StudentID   string
	StudentName string
	Percent     float64
	OutOfTen    float64
	Graded      int
	Total       int
	Breakdown   []BreakdownDTO
}
