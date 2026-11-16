package domain_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"dz2/internal/domain"
)

var now = time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func mustScore(t *testing.T, v float64) domain.Score {
	t.Helper()
	s, err := domain.NewScore(v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func noComment() domain.Comment { c, _ := domain.NewComment(""); return c }

// rubric: C1 (max 10, вес 3), C2 (max 10, вес 2), C3 (max 20, вес 5)
func newRubric(t *testing.T) *domain.Rubric {
	t.Helper()
	r := domain.NewRubric("test")
	add := func(id, name string, max, w float64) {
		m, err := domain.NewMaxScore(max)
		if err != nil {
			t.Fatal(err)
		}
		wt, err := domain.NewWeight(w)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.AddCriterion(domain.CriterionID(id), name, m, wt); err != nil {
			t.Fatal(err)
		}
	}
	add("C1", "ДЗ", 10, 3)
	add("C2", "Семинары", 10, 2)
	add("C3", "Контрольная", 20, 5)
	return r
}

func TestValueObjectsRejectInvalid(t *testing.T) {
	if _, err := domain.NewScore(-1); !errors.Is(err, domain.ErrInvalidScore) {
		t.Errorf("score -1: %v", err)
	}
	if _, err := domain.NewScore(math.NaN()); !errors.Is(err, domain.ErrInvalidScore) {
		t.Errorf("score NaN: %v", err)
	}
	if _, err := domain.NewMaxScore(0); !errors.Is(err, domain.ErrInvalidMaxScore) {
		t.Errorf("max 0: %v", err)
	}
	if _, err := domain.NewWeight(0); !errors.Is(err, domain.ErrInvalidWeight) {
		t.Errorf("weight 0: %v", err)
	}
	if _, err := domain.NewPercent(101); !errors.Is(err, domain.ErrInvalidPercent) {
		t.Errorf("percent 101: %v", err)
	}
	if _, err := domain.NewFullName("   "); !errors.Is(err, domain.ErrInvalidName) {
		t.Errorf("empty name: %v", err)
	}
}

func TestRubricInvariants(t *testing.T) {
	r := newRubric(t)
	m, _ := domain.NewMaxScore(5)
	w, _ := domain.NewWeight(1)
	if _, err := r.AddCriterion("C9", "дз", m, w); !errors.Is(err, domain.ErrDuplicateCriterion) {
		t.Errorf("дубликат названия (без учета регистра): %v", err)
	}
	if _, err := r.RequireCriterion("NOPE"); !errors.Is(err, domain.ErrCriterionNotFound) {
		t.Errorf("неизвестный критерий: %v", err)
	}
}

func TestFactoryRejectsInvalidEvaluations(t *testing.T) {
	r := newRubric(t)
	f := domain.EvaluationFactory{}

	_, err := f.Create(r, "E1", "S1", "C1", mustScore(t, 10.5), noComment(), now)
	if !errors.Is(err, domain.ErrScoreOutOfRange) {
		t.Errorf("балл выше максимума: %v", err)
	} else if !strings.Contains(err.Error(), "10.5") || !strings.Contains(err.Error(), "10") || !strings.Contains(err.Error(), "ДЗ") {
		t.Errorf("в ошибке должны быть балл, максимум и критерий: %v", err)
	}
	if _, err := f.Create(r, "E1", "S1", "C9", mustScore(t, 5), noComment(), now); !errors.Is(err, domain.ErrCriterionNotFound) {
		t.Errorf("критерия нет: %v", err)
	}
	// граничные значения допустимы
	for _, v := range []float64{0, 10} {
		if _, err := f.Create(r, "E1", "S1", "C1", mustScore(t, v), noComment(), now); err != nil {
			t.Errorf("балл %v должен быть допустим: %v", v, err)
		}
	}
}

func TestStatementInvariants(t *testing.T) {
	r := newRubric(t)
	g := domain.NewStatement()

	if _, err := g.Grade(r, "E1", "S1", "C1", mustScore(t, 8), noComment(), now); err != nil {
		t.Fatal(err)
	}
	_, err := g.Grade(r, "E2", "S1", "C1", mustScore(t, 9), noComment(), now)
	if !errors.Is(err, domain.ErrDuplicateEvaluation) {
		t.Errorf("повторная оценка: %v", err)
	} else if !strings.Contains(err.Error(), "E1") {
		t.Errorf("в ошибке должен быть id существующей оценки: %v", err)
	}
	if _, err := g.Correct(r, "E1", mustScore(t, 11), noComment(), now); !errors.Is(err, domain.ErrScoreOutOfRange) {
		t.Errorf("исправление за пределы: %v", err)
	}
	ev, err := g.Correct(r, "E1", mustScore(t, 9), noComment(), now)
	if err != nil || ev.GetScore().GetValue() != 9 {
		t.Errorf("исправление: %v %v", ev, err)
	}
	if err := g.Cancel("E1"); err != nil {
		t.Errorf("отмена: %v", err)
	}
	if err := g.Cancel("E1"); !errors.Is(err, domain.ErrEvaluationNotFound) {
		t.Errorf("повторная отмена: %v", err)
	}
	// после отмены оценку можно выставить заново
	if _, err := g.Grade(r, "E3", "S1", "C1", mustScore(t, 7), noComment(), now); err != nil {
		t.Errorf("повторная оценка после отмены: %v", err)
	}
}

func calc(t *testing.T, s domain.ScoringStrategy) *domain.FinalGradeCalculator {
	t.Helper()
	c, err := domain.NewFinalGradeCalculator(s)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestFinalGradeStrategies(t *testing.T) {
	r := newRubric(t)
	g := domain.NewStatement()
	grade := func(id, sid, cid string, v float64) {
		if _, err := g.Grade(r, domain.EvaluationID(id), domain.StudentID(sid), domain.CriterionID(cid), mustScore(t, v), noComment(), now); err != nil {
			t.Fatal(err)
		}
	}
	// S1: полный набор → (3*0.8 + 2*0.9 + 5*0.75) / 10 = 79.5%
	grade("E1", "S1", "C1", 8)
	grade("E2", "S1", "C2", 9)
	grade("E3", "S1", "C3", 15)
	// S2: C1 = 10, C3 = 12, C2 не оценен
	grade("E4", "S2", "C1", 10)
	grade("E5", "S2", "C3", 12)

	all := calc(t, domain.WeightedAverageStrategy{})
	graded := calc(t, domain.GradedOnlyStrategy{})

	f, err := all.Calculate("S1", r, g.EvaluationsOf("S1"))
	if err != nil || !near(f.GetPercent().GetValue(), 79.5) || f.GetGradedCount() != 3 {
		t.Errorf("S1: %v %v", f.GetPercent(), err)
	}
	// пропуск = 0: (3*1 + 0 + 5*0.6) / 10 = 60%
	f, _ = all.Calculate("S2", r, g.EvaluationsOf("S2"))
	if !near(f.GetPercent().GetValue(), 60) || f.GetGradedCount() != 2 || f.GetTotalCriteria() != 3 {
		t.Errorf("S2 all: %v", f.GetPercent())
	}
	// только оцененные: 6 / 8 = 75%
	f, _ = graded.Calculate("S2", r, g.EvaluationsOf("S2"))
	if !near(f.GetPercent().GetValue(), 75) {
		t.Errorf("S2 graded: %v", f.GetPercent())
	}
	// оценки чужих студентов не влияют на итог
	f, _ = all.Calculate("S1", r, append(g.EvaluationsOf("S1"), g.EvaluationsOf("S2")...))
	if !near(f.GetPercent().GetValue(), 79.5) {
		t.Errorf("чужие оценки повлияли на итог: %v", f.GetPercent())
	}
	// студент без оценок
	f, _ = graded.Calculate("S3", r, nil)
	if f.GetPercent().GetValue() != 0 || f.GetGradedCount() != 0 {
		t.Errorf("S3: %v", f.GetPercent())
	}
}

func TestRoundingDecorator(t *testing.T) {
	r := domain.NewRubric("t")
	m, _ := domain.NewMaxScore(3)
	w, _ := domain.NewWeight(1)
	if _, err := r.AddCriterion("C1", "К", m, w); err != nil {
		t.Fatal(err)
	}
	g := domain.NewStatement()
	if _, err := g.Grade(r, "E1", "S1", "C1", mustScore(t, 2), noComment(), now); err != nil {
		t.Fatal(err)
	}

	rounded, err := domain.NewRoundingStrategy(domain.WeightedAverageStrategy{}, 2)
	if err != nil {
		t.Fatal(err)
	}
	f, _ := calc(t, rounded).Calculate("S1", r, g.EvaluationsOf("S1"))
	if f.GetPercent().GetValue() != 66.67 {
		t.Errorf("ожидали 66.67, получили %v", f.GetPercent().GetValue())
	}
}

func TestNilStrategyRejected(t *testing.T) {
	if _, err := domain.NewFinalGradeCalculator(nil); !errors.Is(err, domain.ErrNilStrategy) {
		t.Errorf("%v", err)
	}
	if _, err := domain.NewRoundingStrategy(nil, 2); !errors.Is(err, domain.ErrNilStrategy) {
		t.Errorf("%v", err)
	}
}

func TestFullNameValidation(t *testing.T) {
	valid := []string{"Иванов Иван", "Иванов Иван Иванович", "  Петрова   София  ", "Смит София-Мария", "О'Нил Шон", "Smith John"}
	for _, s := range valid {
		if _, err := domain.NewFullName(s); err != nil {
			t.Errorf("%q должно быть допустимо: %v", s, err)
		}
	}
	invalid := []string{"", "   ", "Иванов", "Иванов Иван Иванович Лишний", "Иванов Иван123", "Иванов Иван!", "-Иванов Иван", "Иванов Иван-", "Иванов_Иван Иван"}
	for _, s := range invalid {
		if _, err := domain.NewFullName(s); !errors.Is(err, domain.ErrInvalidName) {
			t.Errorf("%q должно быть отвергнуто, получили: %v", s, err)
		}
	}
	n, _ := domain.NewFullName("  Петрова   София ")
	if n.GetValue() != "Петрова София" || n.HasMiddleName() {
		t.Errorf("ФИО без отчества: %q", n.GetValue())
	}
	m, _ := domain.NewFullName("Иванов Иван Иванович")
	if m.GetLastName() != "Иванов" || m.GetFirstName() != "Иван" || m.GetMiddleName() != "Иванович" {
		t.Errorf("части ФИО разобраны неверно: %q %q %q", m.GetLastName(), m.GetFirstName(), m.GetMiddleName())
	}
}

func TestCriterionNameMayContainDigits(t *testing.T) {
	r := domain.NewRubric("t")
	m, _ := domain.NewMaxScore(10)
	w, _ := domain.NewWeight(1)
	if _, err := r.AddCriterion("C1", "Контрольная №1", m, w); err != nil {
		t.Errorf("название критерия с цифрами допустимо: %v", err)
	}
	if _, err := r.AddCriterion("C2", "   ", m, w); !errors.Is(err, domain.ErrInvalidCriterionName) {
		t.Errorf("пустое название критерия: %v", err)
	}
}
