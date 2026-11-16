package di_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dz2/internal/application"
	"dz2/internal/di"
	"dz2/internal/domain"
)

func newFacade(t *testing.T, strategy string) *application.PosFacade {
	t.Helper()
	c, err := di.Build(di.Config{Strategy: strategy, Decimals: 2})
	if err != nil {
		t.Fatal(err)
	}
	return di.Resolve[*application.PosFacade](c)
}

func TestEndToEndScenario(t *testing.T) {
	f := newFacade(t, "all")

	s1, _ := f.AddStudent("Иванов Иван Иванович")
	s2, _ := f.AddStudent("Петрова Анна")
	c1, _ := f.AddCriterion("ДЗ", 10, 3)
	c2, _ := f.AddCriterion("Контрольная", 20, 5)

	if _, err := f.SetGrade(s1.ID, c1.ID, 8, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := f.SetGrade(s1.ID, c2.ID, 16, "ок"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.SetGrade(s2.ID, c1.ID, 10, ""); err != nil {
		t.Fatal(err)
	}

	// инварианты через весь стек
	if _, err := f.SetGrade(s2.ID, c2.ID, 21, ""); !errors.Is(err, domain.ErrScoreOutOfRange) {
		t.Errorf("балл выше максимума: %v", err)
	}
	if _, err := f.SetGrade(s2.ID, "C99", 5, ""); !errors.Is(err, domain.ErrCriterionNotFound) {
		t.Errorf("неизвестный критерий: %v", err)
	}
	if _, err := f.SetGrade("S99", c1.ID, 5, ""); !errors.Is(err, domain.ErrStudentNotFound) {
		t.Errorf("неизвестный студент: %v", err)
	}
	if err := f.RemoveCriterion(c1.ID); !errors.Is(err, domain.ErrCriterionInUse) {
		t.Errorf("удаление критерия с оценками: %v", err)
	}

	// итог S1: (3*0.8 + 5*0.8) / 8 = 80%
	g, err := f.CalculateFinal(s1.ID)
	if err != nil || g.Percent != 80 {
		t.Errorf("итог S1: %v %v", g.Percent, err)
	}

	// экспорт
	dir := t.TempDir()
	for _, format := range []string{"csv", "json"} {
		path := filepath.Join(dir, "final."+format)
		n, err := f.ExportFinals(format, path)
		if err != nil || n != 2 {
			t.Fatalf("%s: n=%d err=%v", format, n, err)
		}
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), "Иванов Иван") {
			t.Errorf("%s: неверное содержимое файла: %v", format, err)
		}
	}
	if _, err := f.ExportFinals("xml", filepath.Join(dir, "x")); err == nil {
		t.Error("неизвестный формат должен давать ошибку")
	}
	// атомарная запись: временных файлов после экспорта не остаётся
	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Errorf("в каталоге должно быть ровно 2 файла экспорта, найдено %d", len(entries))
	}

	// удаление студента убирает и его оценки
	if err := f.RemoveStudent(s1.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.RemoveCriterion(c2.ID); err != nil {
		t.Errorf("критерий без оценок должен удаляться: %v", err)
	}
}

func TestStrategyIsConfigurable(t *testing.T) {
	f := newFacade(t, "graded")
	s, _ := f.AddStudent("Иванов Иван")
	c1, _ := f.AddCriterion("ДЗ", 10, 1)
	_, _ = f.AddCriterion("Контрольная", 10, 1)
	_, _ = f.SetGrade(s.ID, c1.ID, 10, "")
	g, _ := f.CalculateFinal(s.ID)
	if g.Percent != 100 {
		t.Errorf("при стратегии graded ожидали 100, получили %v", g.Percent)
	}
}

func TestUnknownStrategyRejected(t *testing.T) {
	if _, err := di.Build(di.Config{Strategy: "magic"}); err == nil {
		t.Error("ожидали ошибку конфигурации")
	}
}

func TestContainerPanicsOnMissingProvider(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("ожидали панику")
		}
	}()
	di.Resolve[application.Clock](di.New())
}
