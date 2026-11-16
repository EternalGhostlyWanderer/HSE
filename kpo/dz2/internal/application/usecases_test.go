// Тесты сценариев приложения. Use case'ы собираются вручную из хранилищ в памяти,
// с фиксированными часами и тестовым экспортёром — без консоли и файлов.
package application_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"dz2/internal/application"
	"dz2/internal/domain"
	"dz2/internal/infrastructure/memory"
	"dz2/internal/infrastructure/system"
)

// fixedClock — часы, которые всегда показывают одно и то же время.
type fixedClock struct{ t time.Time }

func (c *fixedClock) Now() time.Time { return c.t }

// spyExporter запоминает, что ему передали, вместо записи в файл.
type spyExporter struct {
	got  []application.FinalGradeDTO
	path string
}

func (e *spyExporter) GetFormat() string { return "spy" }
func (e *spyExporter) Export(grades []application.FinalGradeDTO, path string) error {
	e.got, e.path = grades, path
	return nil
}

type app struct {
	students *application.StudentsUseCase
	rubric   *application.RubricUseCase
	grading  *application.GradingUseCase
	final    *application.FinalGradeUseCase
	clock    *fixedClock
	exporter *spyExporter
}

func newApp(t *testing.T) *app {
	t.Helper()
	students := memory.NewStudentRepository()
	rubric := memory.NewRubricRepository(domain.NewRubric("test"))
	statement := memory.NewStatementRepository(domain.NewStatement())
	ids := system.NewSequentialIDGenerator()
	clock := &fixedClock{t: time.Date(2026, 11, 16, 10, 0, 0, 0, time.UTC)}
	exporter := &spyExporter{}
	calc, err := domain.NewFinalGradeCalculator(domain.WeightedAverageStrategy{})
	if err != nil {
		t.Fatal(err)
	}
	return &app{
		students: application.NewStudentsUseCase(students, statement, ids),
		rubric:   application.NewRubricUseCase(rubric, statement, ids),
		grading:  application.NewGradingUseCase(students, rubric, statement, clock, ids),
		final:    application.NewFinalGradeUseCase(students, rubric, statement, calc, []application.FinalGradeExporter{exporter}),
		clock:    clock,
		exporter: exporter,
	}
}

// must возвращает значение или останавливает тест: в шагах подготовки ошибки быть не должно.
// Паника внутри теста не роняет остальные тесты — Go помечает этот тест как проваленный.
func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestStudents(t *testing.T) {
	a := newApp(t)

	s1 := must(a.students.Add("Иванов Иван Иванович"))
	s2 := must(a.students.Add("Петрова Анна"))
	if s1.ID != "S1" || s1.Name != "Иванов Иван Иванович" || s2.ID != "S2" {
		t.Errorf("добавление: %+v %+v", s1, s2)
	}
	if _, err := a.students.Add("Иванов"); !errors.Is(err, domain.ErrInvalidName) {
		t.Errorf("ФИО из одного слова: %v", err)
	}

	renamed := must(a.students.Rename("S1", "Сидоров Пётр"))
	if renamed.Name != "Сидоров Пётр" {
		t.Errorf("переименование: %+v", renamed)
	}
	if _, err := a.students.Rename("S9", "Сидоров Пётр"); !errors.Is(err, domain.ErrStudentNotFound) {
		t.Errorf("переименование неизвестного: %v", err)
	}
	if _, err := a.students.Rename("S1", "123"); !errors.Is(err, domain.ErrInvalidName) {
		t.Errorf("переименование в неверное ФИО: %v", err)
	}

	list := must(a.students.List())
	if len(list) != 2 || list[0].ID != "S1" || list[1].ID != "S2" {
		t.Errorf("список в порядке добавления: %+v", list)
	}
}

func TestRemoveStudentRemovesHisGrades(t *testing.T) {
	a := newApp(t)
	must(a.students.Add("Иванов Иван"))
	must(a.rubric.AddCriterion("ДЗ", 10, 1))
	must(a.grading.Set("S1", "C1", 8, ""))

	if err := a.students.Remove("S1"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.grading.List("S1"); !errors.Is(err, domain.ErrStudentNotFound) {
		t.Errorf("студент должен исчезнуть: %v", err)
	}
	// оценок по критерию больше нет — значит, его можно удалить
	if err := a.rubric.RemoveCriterion("C1"); err != nil {
		t.Errorf("оценки удалённого студента должны исчезнуть: %v", err)
	}
	if err := a.students.Remove("S1"); !errors.Is(err, domain.ErrStudentNotFound) {
		t.Errorf("повторное удаление: %v", err)
	}
}

func TestRubric(t *testing.T) {
	a := newApp(t)

	c := must(a.rubric.AddCriterion("Контрольная №1", 20, 5))
	if c.ID != "C1" || c.MaxScore != 20 || c.Weight != 5 {
		t.Errorf("добавление критерия: %+v", c)
	}
	invalid := []struct {
		name        string
		max, weight float64
		want        error
	}{
		{"Нулевой максимум", 0, 1, domain.ErrInvalidMaxScore},
		{"Нулевой вес", 10, 0, domain.ErrInvalidWeight},
		{"   ", 10, 1, domain.ErrInvalidCriterionName},
		{"контрольная №1", 10, 1, domain.ErrDuplicateCriterion},
	}
	for _, tc := range invalid {
		if _, err := a.rubric.AddCriterion(tc.name, tc.max, tc.weight); !errors.Is(err, tc.want) {
			t.Errorf("%q (max %v, вес %v): ожидали %v, получили %v", tc.name, tc.max, tc.weight, tc.want, err)
		}
	}
	if err := a.rubric.RemoveCriterion("C9"); !errors.Is(err, domain.ErrCriterionNotFound) {
		t.Errorf("удаление неизвестного критерия: %v", err)
	}
	if list := must(a.rubric.List()); len(list) != 1 {
		t.Errorf("в рубрикаторе должен остаться один критерий: %+v", list)
	}
}

func TestCannotRemoveCriterionWithGrades(t *testing.T) {
	a := newApp(t)
	must(a.students.Add("Иванов Иван"))
	must(a.rubric.AddCriterion("ДЗ", 10, 1))
	ev := must(a.grading.Set("S1", "C1", 8, ""))

	if err := a.rubric.RemoveCriterion("C1"); !errors.Is(err, domain.ErrCriterionInUse) {
		t.Errorf("критерий с оценками удалять нельзя: %v", err)
	}
	if err := a.grading.Cancel(ev.ID); err != nil {
		t.Fatal(err)
	}
	if err := a.rubric.RemoveCriterion("C1"); err != nil {
		t.Errorf("после отмены оценок критерий удаляется: %v", err)
	}
}

func TestGrading(t *testing.T) {
	a := newApp(t)
	must(a.students.Add("Иванов Иван"))
	must(a.rubric.AddCriterion("ДЗ", 10, 1))

	ev := must(a.grading.Set("S1", "C1", 8, "  хорошо  "))
	if ev.ID != "E1" || ev.Score != 8 || ev.CriterionName != "ДЗ" || ev.Comment != "хорошо" || !ev.GradedAt.Equal(a.clock.t) {
		t.Errorf("выставление: %+v", ev)
	}

	errs := []struct {
		name               string
		student, criterion string
		score              float64
		comment            string
		want               error
	}{
		{"неизвестный студент", "S9", "C1", 5, "", domain.ErrStudentNotFound},
		{"неизвестный критерий", "S1", "C9", 5, "", domain.ErrCriterionNotFound},
		{"отрицательный балл", "S1", "C1", -1, "", domain.ErrInvalidScore},
		{"слишком длинный комментарий", "S1", "C1", 5, strings.Repeat("а", 501), domain.ErrCommentTooLong},
		{"повторная оценка", "S1", "C1", 9, "", domain.ErrDuplicateEvaluation},
	}
	for _, tc := range errs {
		if _, err := a.grading.Set(tc.student, tc.criterion, tc.score, tc.comment); !errors.Is(err, tc.want) {
			t.Errorf("%s: ожидали %v, получили %v", tc.name, tc.want, err)
		}
	}

	a.clock.t = a.clock.t.Add(time.Hour)
	fixed := must(a.grading.Correct("E1", 10, "апелляция"))
	if fixed.Score != 10 || fixed.Comment != "апелляция" || !fixed.GradedAt.Equal(a.clock.t) {
		t.Errorf("исправление: %+v", fixed)
	}
	if _, err := a.grading.Correct("E1", 11, ""); !errors.Is(err, domain.ErrScoreOutOfRange) {
		t.Errorf("исправление выше максимума: %v", err)
	}
	if _, err := a.grading.Correct("E9", 5, ""); !errors.Is(err, domain.ErrEvaluationNotFound) {
		t.Errorf("исправление неизвестной оценки: %v", err)
	}

	list := must(a.grading.List("S1"))
	if len(list) != 1 || list[0].Score != 10 {
		t.Errorf("список оценок: %+v", list)
	}
	if _, err := a.grading.List("S9"); !errors.Is(err, domain.ErrStudentNotFound) {
		t.Errorf("оценки неизвестного студента: %v", err)
	}

	if err := a.grading.Cancel("E1"); err != nil {
		t.Fatal(err)
	}
	if err := a.grading.Cancel("E1"); !errors.Is(err, domain.ErrEvaluationNotFound) {
		t.Errorf("повторная отмена: %v", err)
	}
	if list := must(a.grading.List("S1")); len(list) != 0 {
		t.Errorf("после отмены оценок нет: %+v", list)
	}
}

func TestFinalGradeAndExport(t *testing.T) {
	a := newApp(t)
	must(a.students.Add("Иванов Иван"))
	must(a.students.Add("Петрова Анна"))
	must(a.rubric.AddCriterion("ДЗ", 10, 3))
	must(a.rubric.AddCriterion("Контрольная", 20, 5))
	must(a.grading.Set("S1", "C1", 8, ""))
	must(a.grading.Set("S1", "C2", 16, ""))
	must(a.grading.Set("S2", "C1", 10, ""))

	// S1: (3·0,8 + 5·0,8) / 8 = 80%
	g := must(a.final.Calculate("S1"))
	if g.StudentName != "Иванов Иван" || g.Percent != 80 || g.OutOfTen != 8 || g.Graded != 2 || g.Total != 2 || len(g.Breakdown) != 2 {
		t.Errorf("итог S1: %+v", g)
	}
	// S2: контрольная не оценена и считается нулём: (3·1 + 5·0) / 8 = 37,5%
	g2 := must(a.final.Calculate("S2"))
	if g2.Percent != 37.5 || g2.Graded != 1 || g2.Breakdown[1].Graded {
		t.Errorf("итог S2: %+v", g2)
	}
	if _, err := a.final.Calculate("S9"); !errors.Is(err, domain.ErrStudentNotFound) {
		t.Errorf("итог неизвестного студента: %v", err)
	}
	if all := must(a.final.CalculateAll()); len(all) != 2 {
		t.Errorf("итоги всех: %+v", all)
	}

	n := must(a.final.Export("spy", "out/x"))
	if n != 2 || len(a.exporter.got) != 2 || a.exporter.path != "out/x" {
		t.Errorf("экспорт: n=%d, передано %d, путь %q", n, len(a.exporter.got), a.exporter.path)
	}
	if _, err := a.final.Export("xml", "out/x"); err == nil {
		t.Error("неизвестный формат экспорта должен давать ошибку")
	}
	if name := a.final.GetStrategyName(); name == "" {
		t.Error("у правила итога должно быть название")
	}
}
