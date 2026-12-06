package postgres_test

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"dz3/analysis/internal/domain"
	pgrepo "dz3/analysis/internal/infrastructure/postgres"
	"dz3/platform/postgres"
)

// Интеграционный тест: нужен живой PostgreSQL. Запуск — см. README, раздел «Тесты».
func TestSubmissionRepository(t *testing.T) {
	dsn := os.Getenv("TEST_ANALYSIS_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_ANALYSIS_DATABASE_URL не задан — интеграционный тест пропущен")
	}
	ctx := context.Background()
	db, err := postgres.Open(ctx, dsn, 3)
	if err != nil {
		t.Fatalf("подключение: %v", err)
	}
	defer db.Close()
	if err := postgres.Migrate(ctx, db, pgrepo.Schema); err != nil {
		t.Fatalf("схема: %v", err)
	}
	repo := pgrepo.NewSubmissionRepository(db)

	suffix := strconv.FormatInt(time.Now().UnixNano(), 10)
	student, _ := domain.NewStudentID("aatest_" + suffix)
	assignment, _ := domain.NewAssignmentID("it-" + suffix)
	artifact, _ := domain.NewArtifactRef("art_1", "ДЗ.zip", 10, strings.Repeat("b", 64))
	report, _ := domain.NewBuildReport("Go", []domain.CheckResult{
		domain.Pass(domain.RuleNotEmpty, "10 Б"),
		domain.Fail(domain.RuleEntryPoint, "нет \"main\""),
	})
	at := time.Now().UTC().Truncate(time.Microsecond)
	submission, _ := domain.RestoreSubmission(domain.SubmissionID("sub_"+suffix), student, assignment, artifact, 1, at, report)

	if last, err := repo.GetLastAttempt(ctx, student, assignment); err != nil || last != 0 {
		t.Fatalf("до сдач последняя попытка %d (%v), ожидался 0", last, err)
	}
	if err := repo.Add(ctx, submission); err != nil {
		t.Fatalf("Add: %v", err)
	}
	duplicate, _ := domain.RestoreSubmission(domain.SubmissionID("sub_dup_"+suffix), student, assignment, artifact, 1, at, report)
	if err := repo.Add(ctx, duplicate); !errors.Is(err, domain.ErrAttemptTaken) {
		t.Errorf("повтор попытки: ошибка %v, ожидалась ErrAttemptTaken", err)
	}

	got, err := repo.FindByID(ctx, submission.GetID())
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.GetStudent() != student || got.GetArtifact() != artifact || !got.GetSubmittedAt().Equal(at) ||
		got.GetReport().IsSuccess() || len(got.GetReport().GetChecks()) != 2 ||
		got.GetReport().GetChecks()[1].GetMessage() != "нет \"main\"" {
		t.Errorf("прочитано не то, что сохранено: %+v", got)
	}
	list, err := repo.FindByAssignment(ctx, assignment)
	if err != nil || len(list) != 1 {
		t.Errorf("по заданию найдено %d сдач (%v), ожидалась 1", len(list), err)
	}
	if last, _ := repo.GetLastAttempt(ctx, student, assignment); last != 1 {
		t.Errorf("последняя попытка %d, ожидалась 1", last)
	}
	if _, err := repo.FindByID(ctx, "sub_404"); !errors.Is(err, domain.ErrSubmissionNotFound) {
		t.Errorf("ошибка %v, ожидалась ErrSubmissionNotFound", err)
	}
}
