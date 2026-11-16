package application

// PosFacade — GoF Facade - единая точка входа для UI
type PosFacade struct {
	students *StudentsUseCase
	rubric   *RubricUseCase
	grading  *GradingUseCase
	final    *FinalGradeUseCase
}

func NewPosFacade(
	students *StudentsUseCase,
	rubric *RubricUseCase,
	grading *GradingUseCase,
	final *FinalGradeUseCase,
) *PosFacade {
	return &PosFacade{students: students, rubric: rubric, grading: grading, final: final}
}

func (f *PosFacade) AddStudent(name string) (StudentDTO, error) { return f.students.Add(name) }
func (f *PosFacade) RenameStudent(id, name string) (StudentDTO, error) {
	return f.students.Rename(id, name)
}
func (f *PosFacade) RemoveStudent(id string) error       { return f.students.Remove(id) }
func (f *PosFacade) ListStudents() ([]StudentDTO, error) { return f.students.List() }

func (f *PosFacade) AddCriterion(name string, maxScore, weight float64) (CriterionDTO, error) {
	return f.rubric.AddCriterion(name, maxScore, weight)
}
func (f *PosFacade) RemoveCriterion(id string) error       { return f.rubric.RemoveCriterion(id) }
func (f *PosFacade) ListCriteria() ([]CriterionDTO, error) { return f.rubric.List() }

func (f *PosFacade) SetGrade(studentID, criterionID string, score float64, comment string) (EvaluationDTO, error) {
	return f.grading.Set(studentID, criterionID, score, comment)
}
func (f *PosFacade) CorrectGrade(evaluationID string, score float64, comment string) (EvaluationDTO, error) {
	return f.grading.Correct(evaluationID, score, comment)
}
func (f *PosFacade) CancelGrade(evaluationID string) error { return f.grading.Cancel(evaluationID) }
func (f *PosFacade) ListGrades(studentID string) ([]EvaluationDTO, error) {
	return f.grading.List(studentID)
}

func (f *PosFacade) CalculateFinal(studentID string) (FinalGradeDTO, error) {
	return f.final.Calculate(studentID)
}
func (f *PosFacade) CalculateAllFinals() ([]FinalGradeDTO, error) { return f.final.CalculateAll() }
func (f *PosFacade) ExportFinals(format, path string) (int, error) {
	return f.final.Export(format, path)
}
func (f *PosFacade) GetStrategyName() string { return f.final.GetStrategyName() }

// Проверка на этапе компиляции: фасад реализует входной порт
var _ PosService = (*PosFacade)(nil)
