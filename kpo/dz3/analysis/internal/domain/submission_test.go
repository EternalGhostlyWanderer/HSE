package domain_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"dz3/analysis/internal/domain"
)

var testTime = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

type fixedClock struct{}

func (fixedClock) Now() time.Time { return testTime }

type fixedIDs struct{}

func (fixedIDs) NewID(prefix string) string { return prefix + "_1" }

// lastAttemptRepo — тестовый репозиторий, который знает только номер последней попытки.
type lastAttemptRepo struct {
	domain.SubmissionRepository
	last int
	err  error
}

func (r lastAttemptRepo) GetLastAttempt(context.Context, domain.StudentID, domain.AssignmentID) (int, error) {
	return r.last, r.err
}

func mustReport(t *testing.T, checks ...domain.CheckResult) domain.BuildReport {
	t.Helper()
	report, err := domain.NewBuildReport("Go", checks)
	if err != nil {
		t.Fatalf("NewBuildReport: %v", err)
	}
	return report
}

func testArtifact(t *testing.T) domain.ArtifactRef {
	t.Helper()
	artifact, err := domain.NewArtifactRef("art_1", "dz.zip", 10, strings.Repeat("a", 64))
	if err != nil {
		t.Fatalf("NewArtifactRef: %v", err)
	}
	return artifact
}

func TestFactoryNumbersAttempts(t *testing.T) {
	student, _ := domain.NewStudentID("aaivanova")
	assignment, _ := domain.NewAssignmentID("dz-3")
	report := mustReport(t, domain.Pass(domain.RuleNotEmpty, "ok"))

	factory := domain.NewSubmissionFactory(lastAttemptRepo{last: 2}, fixedClock{}, fixedIDs{})
	submission, err := factory.Create(context.Background(), student, assignment, testArtifact(t), report)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if submission.GetAttempt() != 3 {
		t.Errorf("попытка %d, ожидалась 3 (после двух прошлых)", submission.GetAttempt())
	}
	if submission.GetID() != "sub_1" || !submission.GetSubmittedAt().Equal(testTime) ||
		submission.GetStudent() != student || submission.GetAssignment() != assignment ||
		submission.GetArtifact() != testArtifact(t) || !submission.GetReport().IsSuccess() {
		t.Error("фабрика собрала сдачу не из тех данных")
	}

	repoDown := errors.New("база недоступна")
	broken := domain.NewSubmissionFactory(lastAttemptRepo{err: repoDown}, fixedClock{}, fixedIDs{})
	if _, err := broken.Create(context.Background(), student, assignment, testArtifact(t), report); !errors.Is(err, repoDown) {
		t.Errorf("ошибка %v, ожидалась ошибка репозитория", err)
	}
}

func TestRestoreSubmissionValidates(t *testing.T) {
	student, _ := domain.NewStudentID("aaivanova")
	assignment, _ := domain.NewAssignmentID("dz-3")
	report := mustReport(t, domain.Pass(domain.RuleNotEmpty, "ok"))
	if _, err := domain.RestoreSubmission("", student, assignment, testArtifact(t), 1, testTime, report); !errors.Is(err, domain.ErrInvalidSubmission) {
		t.Errorf("сдача без id: ошибка %v, ожидалась ErrInvalidSubmission", err)
	}
	if _, err := domain.RestoreSubmission("sub_1", student, assignment, testArtifact(t), 0, testTime, report); !errors.Is(err, domain.ErrInvalidSubmission) {
		t.Errorf("попытка 0: ошибка %v, ожидалась ErrInvalidSubmission", err)
	}
}

func TestNewArtifactRef(t *testing.T) {
	sum := strings.Repeat("f", 64)
	if _, err := domain.NewArtifactRef("art_1", "a.zip", 0, sum); err != nil {
		t.Errorf("пустой файл — допустимая ссылка, получено %v", err)
	}
	bad := []struct {
		id   domain.ArtifactID
		name string
		size int64
		sum  string
	}{
		{"", "a.zip", 1, sum},
		{"art_1", "", 1, sum},
		{"art_1", "a.zip", -1, sum},
		{"art_1", "a.zip", 1, "abc"},
	}
	for _, tc := range bad {
		if _, err := domain.NewArtifactRef(tc.id, tc.name, tc.size, tc.sum); !errors.Is(err, domain.ErrInvalidArtifactRef) {
			t.Errorf("NewArtifactRef(%q, %q, %d): ошибка %v, ожидалась ErrInvalidArtifactRef", tc.id, tc.name, tc.size, err)
		}
	}
}

func TestBuildReportStatusFollowsChecks(t *testing.T) {
	tests := []struct {
		name   string
		checks []domain.CheckResult
		want   domain.BuildStatus
	}{
		{name: "всё пройдено", checks: []domain.CheckResult{domain.Pass("a", "")}, want: domain.StatusPassed},
		{name: "замечания не валят билд", checks: []domain.CheckResult{domain.Pass("a", ""), domain.Warn("b", "")}, want: domain.StatusPassed},
		{name: "один провал — красный", checks: []domain.CheckResult{domain.Pass("a", ""), domain.Fail("b", ""), domain.Warn("c", "")}, want: domain.StatusFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report := mustReport(t, tc.checks...)
			if report.GetStatus() != tc.want || report.IsSuccess() != (tc.want == domain.StatusPassed) {
				t.Errorf("статус %s, ожидался %s", report.GetStatus(), tc.want)
			}
		})
	}
	if _, err := domain.NewBuildReport("Go", nil); !errors.Is(err, domain.ErrEmptyReport) {
		t.Errorf("пустой отчёт: ошибка %v, ожидалась ErrEmptyReport", err)
	}
}

func TestBuildReportIsImmutable(t *testing.T) {
	checks := []domain.CheckResult{domain.Pass("a", "")}
	report := mustReport(t, checks...)
	checks[0] = domain.Fail("a", "")
	got := report.GetChecks()
	got[0] = domain.Fail("a", "")
	if !report.IsSuccess() || report.GetChecks()[0].IsFailed() {
		t.Error("отчёт изменился снаружи — VO должен быть неизменяемым")
	}
}

func TestNewCheckResult(t *testing.T) {
	check, err := domain.NewCheckResult("syntax", domain.VerdictWarning, "замечание")
	if err != nil || check.GetRule() != "syntax" || check.GetVerdict() != domain.VerdictWarning || check.GetMessage() != "замечание" {
		t.Errorf("получено %+v, %v", check, err)
	}
	if _, err := domain.NewCheckResult("syntax", "maybe", ""); !errors.Is(err, domain.ErrUnknownVerdict) {
		t.Errorf("ошибка %v, ожидалась ErrUnknownVerdict", err)
	}
	if _, err := domain.NewCheckResult("", domain.VerdictPassed, ""); !errors.Is(err, domain.ErrUnknownVerdict) {
		t.Errorf("проверка без имени: ошибка %v, ожидалась ErrUnknownVerdict", err)
	}
}
