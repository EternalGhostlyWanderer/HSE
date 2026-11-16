package domain

// CriterionResult — Value Object: состояние одного критерия для расчета итога
// Если оценки нет, graded == false
type CriterionResult struct {
	criterionID CriterionID
	name        string
	score       Score
	graded      bool
	maxScore    MaxScore
	weight      Weight
}

func (r CriterionResult) GetCriterionID() CriterionID { return r.criterionID }
func (r CriterionResult) GetName() string             { return r.name }
func (r CriterionResult) GetScore() Score             { return r.score }
func (r CriterionResult) IsGraded() bool              { return r.graded }
func (r CriterionResult) GetMaxScore() MaxScore       { return r.maxScore }
func (r CriterionResult) GetWeight() Weight           { return r.weight }

// FinalGrade — Value Object: итог студента. Нигде не хранится, всегда вычисляется из текущих оценок
type FinalGrade struct {
	studentID     StudentID
	percent       Percent
	breakdown     []CriterionResult
	gradedCount   int
	totalCriteria int
}

func (f FinalGrade) GetStudentID() StudentID { return f.studentID }
func (f FinalGrade) GetPercent() Percent     { return f.percent }
func (f FinalGrade) GetGradedCount() int     { return f.gradedCount }
func (f FinalGrade) GetTotalCriteria() int   { return f.totalCriteria }

func (f FinalGrade) GetBreakdown() []CriterionResult {
	out := make([]CriterionResult, len(f.breakdown))
	copy(out, f.breakdown)
	return out
}
