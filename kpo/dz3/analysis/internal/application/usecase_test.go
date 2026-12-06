package application_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"dz3/analysis/internal/application"
	"dz3/analysis/internal/domain"
	"dz3/analysis/internal/infrastructure/memory"
	"dz3/platform/httpx"
)

// tickingClock — каждое обращение на минуту позже: так видно порядок сдач.
type tickingClock struct{ now time.Time }

func (c *tickingClock) Now() time.Time {
	c.now = c.now.Add(time.Minute)
	return c.now
}

type sequenceIDs struct{ n int }

func (s *sequenceIDs) NewID(prefix string) string {
	s.n++
	return fmt.Sprintf("%s_%d", prefix, s.n)
}

// fakeStorage — тестовая реализация порта ArtifactSource.
type fakeStorage struct {
	files     map[string]application.DownloadedArtifact
	err       error
	downloads int
}

func (s *fakeStorage) Download(_ context.Context, id string) (application.DownloadedArtifact, error) {
	s.downloads++
	if s.err != nil {
		return application.DownloadedArtifact{}, s.err
	}
	file, ok := s.files[id]
	if !ok {
		return application.DownloadedArtifact{}, httpx.NewError(404, "artifact_not_found", "нет файла", "")
	}
	return file, nil
}

// singleFileUnpacker — тестовый Unpacker: файл и есть дерево.
type singleFileUnpacker struct{}

func (singleFileUnpacker) Unpack(name string, content []byte) (domain.SourceTree, error) {
	return domain.NewSourceTree([]domain.SourceFile{domain.NewSourceFile(name, content)}), nil
}

type fixture struct {
	storage     *fakeStorage
	submissions *application.SubmissionUseCase
	reports     *application.ReportUseCase
}

func newFixture(repo domain.SubmissionRepository) fixture {
	storage := &fakeStorage{files: map[string]application.DownloadedArtifact{
		"art_ok":    {Name: "main.py", Content: []byte("if __name__ == \"__main__\":\n    print(1)\n")},
		"art_empty": {Name: "empty.txt", Content: nil},
	}}
	clock := &tickingClock{now: time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)}
	factory := domain.NewSubmissionFactory(repo, clock, &sequenceIDs{})
	return fixture{
		storage:     storage,
		submissions: application.NewSubmissionUseCase(repo, factory, domain.NewDefaultBuildChecker(), storage, singleFileUnpacker{}),
		reports:     application.NewReportUseCase(repo),
	}
}

func submit(t *testing.T, f fixture, student, artifact string) application.SubmissionDTO {
	t.Helper()
	dto, err := f.submissions.Submit(context.Background(), application.SubmitCommand{
		StudentID: student, AssignmentID: "dz-3", ArtifactID: artifact,
	})
	if err != nil {
		t.Fatalf("Submit(%s, %s): %v", student, artifact, err)
	}
	return dto
}

func TestSubmitChecksAndNumbersAttempts(t *testing.T) {
	f := newFixture(memory.NewSubmissionRepository())
	first := submit(t, f, "aaivanova@edu.hse.ru", "art_ok")
	if first.Attempt != 1 || first.StudentID != "aaivanova" || !first.Report.Success || first.Report.Language != "Python" {
		t.Errorf("первая сдача %+v: ожидалась попытка 1, логин aaivanova, зелёный билд на Python", first)
	}
	if first.Artifact.Name != "main.py" || len(first.Artifact.SHA256) != 64 || first.Artifact.Size == 0 {
		t.Errorf("ссылка на файл заполнена не полностью: %+v", first.Artifact)
	}
	second := submit(t, f, "AAIvanova", "art_empty")
	if second.Attempt != 2 || second.Report.Success || second.Report.Status != "failed" {
		t.Errorf("вторая сдача %+v: ожидалась попытка 2 с красным билдом", second)
	}

	got, err := f.submissions.Get(context.Background(), second.ID)
	if err != nil || got.ID != second.ID || got.Report.Status != "failed" {
		t.Errorf("Get вернул %+v, %v", got, err)
	}
	if _, err := f.submissions.Get(context.Background(), "sub_404"); !errors.Is(err, domain.ErrSubmissionNotFound) {
		t.Errorf("ошибка %v, ожидалась ErrSubmissionNotFound", err)
	}
}

func TestSubmitRejectsBeforeDownload(t *testing.T) {
	tests := []struct {
		name    string
		cmd     application.SubmitCommand
		wantErr error
	}{
		{name: "неверный студент", cmd: application.SubmitCommand{StudentID: "Иванова", AssignmentID: "dz-3", ArtifactID: "art_ok"}, wantErr: domain.ErrInvalidStudentID},
		{name: "неверное задание", cmd: application.SubmitCommand{StudentID: "aaivanova", AssignmentID: "ДЗ 3", ArtifactID: "art_ok"}, wantErr: domain.ErrInvalidAssignmentID},
		{name: "нет файла", cmd: application.SubmitCommand{StudentID: "aaivanova", AssignmentID: "dz-3"}, wantErr: domain.ErrInvalidArtifactRef},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(memory.NewSubmissionRepository())
			if _, err := f.submissions.Submit(context.Background(), tc.cmd); !errors.Is(err, tc.wantErr) {
				t.Errorf("ошибка %v, ожидалась %v", err, tc.wantErr)
			}
			if f.storage.downloads != 0 {
				t.Errorf("файл скачивался %d раз — неверный запрос нужно отбить до похода в хранилище", f.storage.downloads)
			}
		})
	}
}

func TestSubmitStorageDownSavesNothing(t *testing.T) {
	repo := memory.NewSubmissionRepository()
	f := newFixture(repo)
	f.storage.err = httpx.NewError(503, "storage_unavailable", "Сервис хранения файлов недоступен", "")

	_, err := f.submissions.Submit(context.Background(), application.SubmitCommand{StudentID: "aaivanova", AssignmentID: "dz-3", ArtifactID: "art_ok"})
	var apiErr *httpx.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "storage_unavailable" {
		t.Fatalf("ошибка %v, ожидалась storage_unavailable", err)
	}
	summary, _ := f.reports.SummarizeAssignment(context.Background(), "dz-3")
	if summary.Total != 0 {
		t.Errorf("при недоступном хранилище сохранено %d сдач, ожидалось 0", summary.Total)
	}
}

type conflictRepo struct{ *memory.SubmissionRepository }

func (conflictRepo) Add(context.Context, domain.Submission) error {
	return domain.ErrAttemptTaken
}

func TestSubmitAttemptConflict(t *testing.T) {
	f := newFixture(conflictRepo{memory.NewSubmissionRepository()})
	_, err := f.submissions.Submit(context.Background(), application.SubmitCommand{StudentID: "aaivanova", AssignmentID: "dz-3", ArtifactID: "art_ok"})
	if !errors.Is(err, domain.ErrAttemptTaken) {
		t.Errorf("ошибка %v, ожидалась ErrAttemptTaken", err)
	}
}

func TestSummarizeAssignment(t *testing.T) {
	f := newFixture(memory.NewSubmissionRepository())
	submit(t, f, "aaivanova", "art_ok")    // зелёная, потом красная → засчитана красная
	submit(t, f, "aaivanova", "art_empty") //
	submit(t, f, "bbpetrov", "art_empty")  // красная, потом зелёная → засчитана зелёная
	last := submit(t, f, "bbpetrov", "art_ok")

	summary, err := f.reports.SummarizeAssignment(context.Background(), "DZ-3")
	if err != nil {
		t.Fatalf("SummarizeAssignment: %v", err)
	}
	if summary.AssignmentID != "dz-3" || summary.Total != 4 || summary.Passed != 2 || summary.Failed != 2 || summary.StudentsPassed != 1 {
		t.Errorf("сводка %+v: ожидалось 4 сдачи, 2 зелёных, 2 красных, 1 студент с зачтённым билдом", summary)
	}
	if len(summary.Students) != 2 || summary.Students[0].StudentID != "aaivanova" || summary.Students[1].StudentID != "bbpetrov" {
		t.Fatalf("студенты %+v, ожидались aaivanova и bbpetrov по алфавиту", summary.Students)
	}
	ivanova, petrov := summary.Students[0], summary.Students[1]
	if ivanova.Attempts != 2 || !ivanova.EverPassed || ivanova.Latest.Report.Success {
		t.Errorf("aaivanova: %+v — ожидались 2 попытки, был зелёный, последняя красная", ivanova)
	}
	if petrov.Latest.ID != last.ID || !petrov.Latest.Report.Success {
		t.Errorf("bbpetrov: последняя попытка %s, ожидалась %s", petrov.Latest.ID, last.ID)
	}
	if summary.Submissions[0].ID != last.ID {
		t.Errorf("первой в списке должна быть самая свежая сдача %s, а не %s", last.ID, summary.Submissions[0].ID)
	}
}

func TestSummarizeEmptyAndInvalid(t *testing.T) {
	f := newFixture(memory.NewSubmissionRepository())
	summary, err := f.reports.SummarizeAssignment(context.Background(), "dz-99")
	if err != nil || summary.Total != 0 || summary.Students == nil || summary.Submissions == nil {
		t.Errorf("пустая сводка %+v, %v: ожидались нули и пустые (не nil) списки", summary, err)
	}
	if _, err := f.reports.SummarizeAssignment(context.Background(), "дз 3"); !errors.Is(err, domain.ErrInvalidAssignmentID) {
		t.Errorf("ошибка %v, ожидалась ErrInvalidAssignmentID", err)
	}
}
