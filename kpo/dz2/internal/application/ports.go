package application

import "time"

// Порты приложения: реализации лежат в infrastructure

type FinalGradeExporter interface {
	GetFormat() string // "csv", "json"
	Export(grades []FinalGradeDTO, path string) error
}

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	Next(prefix string) string
}

// PosService — всё, что UI может попросить
type PosService interface {
	AddStudent(name string) (StudentDTO, error)
	RenameStudent(id, name string) (StudentDTO, error)
	RemoveStudent(id string) error
	ListStudents() ([]StudentDTO, error)

	AddCriterion(name string, maxScore, weight float64) (CriterionDTO, error)
	RemoveCriterion(id string) error
	ListCriteria() ([]CriterionDTO, error)

	SetGrade(studentID, criterionID string, score float64, comment string) (EvaluationDTO, error)
	CorrectGrade(evaluationID string, score float64, comment string) (EvaluationDTO, error)
	CancelGrade(evaluationID string) error
	ListGrades(studentID string) ([]EvaluationDTO, error)

	CalculateFinal(studentID string) (FinalGradeDTO, error)
	CalculateAllFinals() ([]FinalGradeDTO, error)
	ExportFinals(format, path string) (int, error)
	GetStrategyName() string
}
