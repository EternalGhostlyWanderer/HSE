package application_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"dz3/storage/internal/application"
	"dz3/storage/internal/domain"
	"dz3/storage/internal/infrastructure/disk"
	"dz3/storage/internal/infrastructure/memory"
)

// SHA-256 строки «hello».
const helloSHA = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"

var testTime = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)

type fixedClock struct{}

func (fixedClock) Now() time.Time { return testTime }

type sequenceIDs struct{ n int }

func (s *sequenceIDs) NewID(prefix string) string {
	s.n++
	return fmt.Sprintf("%s_%d", prefix, s.n)
}

type failingRepository struct{ domain.ArtifactRepository }

func (failingRepository) Add(context.Context, domain.Artifact) error {
	return errors.New("база упала")
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("клиент оборвал загрузку")
}

func newUseCase(t *testing.T, repo domain.ArtifactRepository) (*application.ArtifactUseCase, string) {
	t.Helper()
	dir := t.TempDir()
	blobs, err := disk.NewBlobStore(dir)
	if err != nil {
		t.Fatalf("папка для файлов: %v", err)
	}
	return application.NewArtifactUseCase(repo, blobs, fixedClock{}, &sequenceIDs{}), dir
}

func countFiles(t *testing.T, dir string) int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("чтение папки: %v", err)
	}
	return len(entries)
}

func TestUploadStoresFileAndMetadata(t *testing.T) {
	useCase, _ := newUseCase(t, memory.NewArtifactRepository())
	ctx := context.Background()

	artifact, err := useCase.Upload(ctx, "hello.txt", strings.NewReader("hello"))
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	want := application.ArtifactDTO{ID: "art_1", Name: "hello.txt", Size: 5, SHA256: helloSHA, StoredAt: testTime}
	if artifact != want {
		t.Errorf("артефакт %+v, ожидался %+v", artifact, want)
	}

	got, err := useCase.Get(ctx, "art_1")
	if err != nil || got != want {
		t.Errorf("Get вернул %+v, %v; ожидался %+v", got, err, want)
	}

	meta, content, err := useCase.Open(ctx, "art_1")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer content.Close()
	data, _ := io.ReadAll(content)
	if string(data) != "hello" || meta != want {
		t.Errorf("содержимое %q и метаданные %+v не совпали с сохранёнными", data, meta)
	}
}

func TestUploadRejectsBadName(t *testing.T) {
	useCase, dir := newUseCase(t, memory.NewArtifactRepository())
	_, err := useCase.Upload(context.Background(), "../secret", strings.NewReader("x"))
	if !errors.Is(err, domain.ErrInvalidFileName) {
		t.Errorf("ошибка %v, ожидалась ErrInvalidFileName", err)
	}
	if n := countFiles(t, dir); n != 0 {
		t.Errorf("при неверном имени на диске осталось %d файлов, ожидалось 0", n)
	}
}

func TestUploadCleansUpWhenMetadataFails(t *testing.T) {
	useCase, dir := newUseCase(t, failingRepository{memory.NewArtifactRepository()})
	if _, err := useCase.Upload(context.Background(), "a.zip", strings.NewReader("data")); err == nil {
		t.Fatal("ожидалась ошибка сохранения метаданных")
	}
	if n := countFiles(t, dir); n != 0 {
		t.Errorf("файл без метаданных остался на диске: %d файлов, ожидалось 0", n)
	}
}

func TestUploadInterruptedLeavesNothing(t *testing.T) {
	useCase, dir := newUseCase(t, memory.NewArtifactRepository())
	if _, err := useCase.Upload(context.Background(), "a.zip", failingReader{}); err == nil {
		t.Fatal("ожидалась ошибка при оборванной загрузке")
	}
	if n := countFiles(t, dir); n != 0 {
		t.Errorf("после обрыва на диске %d файлов, ожидалось 0", n)
	}
}

func TestDeleteRemovesArtifact(t *testing.T) {
	useCase, dir := newUseCase(t, memory.NewArtifactRepository())
	ctx := context.Background()
	artifact, err := useCase.Upload(ctx, "a.zip", strings.NewReader("data"))
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if err := useCase.Delete(ctx, artifact.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := useCase.Get(ctx, artifact.ID); !errors.Is(err, domain.ErrArtifactNotFound) {
		t.Errorf("после удаления Get вернул %v, ожидался ErrArtifactNotFound", err)
	}
	if _, _, err := useCase.Open(ctx, artifact.ID); !errors.Is(err, domain.ErrArtifactNotFound) {
		t.Errorf("после удаления Open вернул %v, ожидался ErrArtifactNotFound", err)
	}
	if err := useCase.Delete(ctx, artifact.ID); !errors.Is(err, domain.ErrArtifactNotFound) {
		t.Errorf("повторное удаление вернуло %v, ожидался ErrArtifactNotFound", err)
	}
	if n := countFiles(t, dir); n != 0 {
		t.Errorf("после удаления на диске %d файлов, ожидалось 0", n)
	}
}
