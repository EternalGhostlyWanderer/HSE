package application

import (
	"dz2/internal/domain"
	"fmt"
)

type StudentsUseCase struct {
	students  domain.StudentRepository
	statement domain.StatementRepository
	ids       IDGenerator
}

func NewStudentsUseCase(s domain.StudentRepository, g domain.StatementRepository, ids IDGenerator) *StudentsUseCase {
	return &StudentsUseCase{students: s, statement: g, ids: ids}
}

func (u *StudentsUseCase) Add(name string) (StudentDTO, error) {
	n, err := domain.NewFullName(name)
	if err != nil {
		return StudentDTO{}, err
	}
	s := domain.NewStudent(domain.StudentID(u.ids.Next("S")), n)
	if err := u.students.Add(s); err != nil {
		return StudentDTO{}, err
	}
	return toStudentDTO(s), nil
}

func (u *StudentsUseCase) Rename(id, name string) (StudentDTO, error) {
	n, err := domain.NewFullName(name)
	if err != nil {
		return StudentDTO{}, err
	}
	s, err := u.students.FindByID(domain.StudentID(id))
	if err != nil {
		return StudentDTO{}, err
	}
	s.Rename(n)
	if err := u.students.Save(s); err != nil {
		return StudentDTO{}, err
	}
	return toStudentDTO(s), nil
}

// Remove удаляет студента вместе с его оценками.
func (u *StudentsUseCase) Remove(id string) error {
	sid := domain.StudentID(id)
	if err := u.students.Delete(sid); err != nil {
		return err
	}
	g, err := u.statement.Get()
	if err != nil {
		return err
	}
	g.RemoveAllOf(sid)
	return u.statement.Save(g)
}

func (u *StudentsUseCase) List() ([]StudentDTO, error) {
	all, err := u.students.FindAll()
	if err != nil {
		return nil, err
	}
	out := make([]StudentDTO, 0, len(all))
	for _, s := range all {
		out = append(out, toStudentDTO(s))
	}
	return out, nil
}

type RubricUseCase struct {
	rubric    domain.RubricRepository
	statement domain.StatementRepository
	ids       IDGenerator
}

func NewRubricUseCase(r domain.RubricRepository, g domain.StatementRepository, ids IDGenerator) *RubricUseCase {
	return &RubricUseCase{rubric: r, statement: g, ids: ids}
}

func (u *RubricUseCase) AddCriterion(name string, maxScore, weight float64) (CriterionDTO, error) {
	max, err := domain.NewMaxScore(maxScore)
	if err != nil {
		return CriterionDTO{}, err
	}
	w, err := domain.NewWeight(weight)
	if err != nil {
		return CriterionDTO{}, err
	}
	r, err := u.rubric.Get()
	if err != nil {
		return CriterionDTO{}, err
	}
	c, err := r.AddCriterion(domain.CriterionID(u.ids.Next("C")), name, max, w)
	if err != nil {
		return CriterionDTO{}, err
	}
	if err := u.rubric.Save(r); err != nil {
		return CriterionDTO{}, err
	}
	return toCriterionDTO(c), nil
}

// RemoveCriterion запрещает удалять критерий, по которому уже есть оценки
func (u *RubricUseCase) RemoveCriterion(id string) error {
	cid := domain.CriterionID(id)
	g, err := u.statement.Get()
	if err != nil {
		return err
	}
	if g.HasEvaluationsFor(cid) {
		return fmt.Errorf("%w: %s", domain.ErrCriterionInUse, id)
	}
	r, err := u.rubric.Get()
	if err != nil {
		return err
	}
	if err := r.RemoveCriterion(cid); err != nil {
		return err
	}
	return u.rubric.Save(r)
}

func (u *RubricUseCase) List() ([]CriterionDTO, error) {
	r, err := u.rubric.Get()
	if err != nil {
		return nil, err
	}
	var out []CriterionDTO
	for _, c := range r.GetCriteria() {
		out = append(out, toCriterionDTO(c))
	}
	return out, nil
}

type GradingUseCase struct {
	students  domain.StudentRepository
	rubric    domain.RubricRepository
	statement domain.StatementRepository
	clock     Clock
	ids       IDGenerator
}

func NewGradingUseCase(
	s domain.StudentRepository,
	r domain.RubricRepository,
	g domain.StatementRepository,
	clock Clock,
	ids IDGenerator,
) *GradingUseCase {
	return &GradingUseCase{students: s, rubric: r, statement: g, clock: clock, ids: ids}
}

func (u *GradingUseCase) Set(studentID, criterionID string, score float64, comment string) (EvaluationDTO, error) {
	// существование студента проверяем здесь
	if _, err := u.students.FindByID(domain.StudentID(studentID)); err != nil {
		return EvaluationDTO{}, err
	}
	sc, err := domain.NewScore(score)
	if err != nil {
		return EvaluationDTO{}, err
	}
	cm, err := domain.NewComment(comment)
	if err != nil {
		return EvaluationDTO{}, err
	}
	r, err := u.rubric.Get()
	if err != nil {
		return EvaluationDTO{}, err
	}
	g, err := u.statement.Get()
	if err != nil {
		return EvaluationDTO{}, err
	}
	ev, err := g.Grade(
		r,
		domain.EvaluationID(u.ids.Next("E")),
		domain.StudentID(studentID),
		domain.CriterionID(criterionID),
		sc, cm, u.clock.Now(),
	)
	if err != nil {
		return EvaluationDTO{}, err
	}
	if err := u.statement.Save(g); err != nil {
		return EvaluationDTO{}, err
	}
	return toEvaluationDTO(ev, criterionName(r, ev.GetCriterionID())), nil
}

func (u *GradingUseCase) Correct(evaluationID string, score float64, comment string) (EvaluationDTO, error) {
	sc, err := domain.NewScore(score)
	if err != nil {
		return EvaluationDTO{}, err
	}
	cm, err := domain.NewComment(comment)
	if err != nil {
		return EvaluationDTO{}, err
	}
	r, err := u.rubric.Get()
	if err != nil {
		return EvaluationDTO{}, err
	}
	g, err := u.statement.Get()
	if err != nil {
		return EvaluationDTO{}, err
	}
	ev, err := g.Correct(r, domain.EvaluationID(evaluationID), sc, cm, u.clock.Now())
	if err != nil {
		return EvaluationDTO{}, err
	}
	if err := u.statement.Save(g); err != nil {
		return EvaluationDTO{}, err
	}
	return toEvaluationDTO(ev, criterionName(r, ev.GetCriterionID())), nil
}

func (u *GradingUseCase) Cancel(evaluationID string) error {
	g, err := u.statement.Get()
	if err != nil {
		return err
	}
	if err := g.Cancel(domain.EvaluationID(evaluationID)); err != nil {
		return err
	}
	return u.statement.Save(g)
}

func (u *GradingUseCase) List(studentID string) ([]EvaluationDTO, error) {
	if _, err := u.students.FindByID(domain.StudentID(studentID)); err != nil {
		return nil, err
	}
	r, err := u.rubric.Get()
	if err != nil {
		return nil, err
	}
	g, err := u.statement.Get()
	if err != nil {
		return nil, err
	}
	var out []EvaluationDTO
	for _, e := range g.EvaluationsOf(domain.StudentID(studentID)) {
		out = append(out, toEvaluationDTO(e, criterionName(r, e.GetCriterionID())))
	}
	return out, nil
}

type FinalGradeUseCase struct {
	students   domain.StudentRepository
	rubric     domain.RubricRepository
	statement  domain.StatementRepository
	calculator *domain.FinalGradeCalculator
	exporters  map[string]FinalGradeExporter
}

func NewFinalGradeUseCase(
	s domain.StudentRepository,
	r domain.RubricRepository,
	g domain.StatementRepository,
	calc *domain.FinalGradeCalculator,
	exporters []FinalGradeExporter,
) *FinalGradeUseCase {
	m := make(map[string]FinalGradeExporter, len(exporters))
	for _, e := range exporters {
		m[e.GetFormat()] = e
	}
	return &FinalGradeUseCase{students: s, rubric: r, statement: g, calculator: calc, exporters: m}
}

func (u *FinalGradeUseCase) GetStrategyName() string { return u.calculator.GetName() }

func (u *FinalGradeUseCase) Calculate(studentID string) (FinalGradeDTO, error) {
	s, err := u.students.FindByID(domain.StudentID(studentID))
	if err != nil {
		return FinalGradeDTO{}, err
	}
	return u.calculateFor(s)
}

func (u *FinalGradeUseCase) CalculateAll() ([]FinalGradeDTO, error) {
	all, err := u.students.FindAll()
	if err != nil {
		return nil, err
	}
	out := make([]FinalGradeDTO, 0, len(all))
	for _, s := range all {
		dto, err := u.calculateFor(s)
		if err != nil {
			return nil, err
		}
		out = append(out, dto)
	}
	return out, nil
}

func (u *FinalGradeUseCase) Export(format, path string) (int, error) {
	exp, ok := u.exporters[format]
	if !ok {
		return 0, fmt.Errorf("неизвестный формат экспорта %q", format)
	}
	grades, err := u.CalculateAll()
	if err != nil {
		return 0, err
	}
	if err := exp.Export(grades, path); err != nil {
		return 0, err
	}
	return len(grades), nil
}

func (u *FinalGradeUseCase) calculateFor(s *domain.Student) (FinalGradeDTO, error) {
	r, err := u.rubric.Get()
	if err != nil {
		return FinalGradeDTO{}, err
	}
	g, err := u.statement.Get()
	if err != nil {
		return FinalGradeDTO{}, err
	}
	f, err := u.calculator.Calculate(s.GetID(), r, g.EvaluationsOf(s.GetID()))
	if err != nil {
		return FinalGradeDTO{}, err
	}
	return toFinalGradeDTO(s.GetName().GetValue(), f), nil
}
