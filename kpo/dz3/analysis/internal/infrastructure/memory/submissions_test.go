package memory_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"dz3/analysis/internal/domain"
	"dz3/analysis/internal/infrastructure/memory"
)

func newSubmission(t *testing.T, id, student string, attempt int, at time.Time) domain.Submission {
	t.Helper()
	studentID, _ := domain.NewStudentID(student)
	assignment, _ := domain.NewAssignmentID("dz-3")
	artifact, _ := domain.NewArtifactRef("art_1", "dz.zip", 1, strings.Repeat("a", 64))
	report, _ := domain.NewBuildReport("Go", []domain.CheckResult{domain.Pass(domain.RuleNotEmpty, "")})
	s, err := domain.RestoreSubmission(domain.SubmissionID(id), studentID, assignment, artifact, attempt, at, report)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSubmissionRepository(t *testing.T) {
	ctx := context.Background()
	repo := memory.NewSubmissionRepository()
	base := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	for _, s := range []domain.Submission{
		newSubmission(t, "sub_2", "aaivanova", 2, base.Add(time.Hour)),
		newSubmission(t, "sub_1", "aaivanova", 1, base),
		newSubmission(t, "sub_3", "bbpetrov", 1, base.Add(time.Hour)),
	} {
		if err := repo.Add(ctx, s); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := repo.Add(ctx, newSubmission(t, "sub_x", "aaivanova", 2, base)); !errors.Is(err, domain.ErrAttemptTaken) {
		t.Errorf("повтор попытки 2: ошибка %v, ожидалась ErrAttemptTaken", err)
	}

	assignment, _ := domain.NewAssignmentID("dz-3")
	found, _ := repo.FindByAssignment(ctx, assignment)
	if len(found) != 3 || found[0].GetID() != "sub_1" {
		t.Errorf("сдачи по заданию должны идти от старых к новым, первая — sub_1; получено %d шт.", len(found))
	}
	student, _ := domain.NewStudentID("aaivanova")
	if last, _ := repo.GetLastAttempt(ctx, student, assignment); last != 2 {
		t.Errorf("последняя попытка %d, ожидалась 2", last)
	}
	if _, err := repo.FindByID(ctx, "sub_404"); !errors.Is(err, domain.ErrSubmissionNotFound) {
		t.Errorf("ошибка %v, ожидалась ErrSubmissionNotFound", err)
	}
}
