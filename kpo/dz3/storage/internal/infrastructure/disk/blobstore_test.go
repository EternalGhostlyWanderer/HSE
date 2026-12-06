package disk_test

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dz3/storage/internal/domain"
	"dz3/storage/internal/infrastructure/disk"
)

func TestBlobStoreRoundTrip(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "nested", "files")
	store, err := disk.NewBlobStore(dir)
	if err != nil {
		t.Fatalf("NewBlobStore: %v", err)
	}
	if err := store.Put(ctx, "art_1", strings.NewReader("содержимое")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	file, err := store.Open(ctx, "art_1")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	data, _ := io.ReadAll(file)
	_ = file.Close()
	if string(data) != "содержимое" {
		t.Errorf("прочитано %q, ожидалось «содержимое»", data)
	}
	if err := store.Delete(ctx, "art_1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := store.Delete(ctx, "art_1"); err != nil {
		t.Errorf("повторное удаление должно быть тихим, получено %v", err)
	}
	if _, err := store.Open(ctx, "art_1"); !errors.Is(err, domain.ErrArtifactNotFound) {
		t.Errorf("Open удалённого вернул %v, ожидался ErrArtifactNotFound", err)
	}
}

func TestBlobStoreRejectsPathTraversal(t *testing.T) {
	ctx := context.Background()
	store, _ := disk.NewBlobStore(t.TempDir())
	for _, id := range []domain.ArtifactID{"", "..", "../escape", "a/b"} {
		if err := store.Put(ctx, id, strings.NewReader("x")); !errors.Is(err, domain.ErrArtifactNotFound) {
			t.Errorf("Put(%q) вернул %v, ожидался отказ", id, err)
		}
		if _, err := store.Open(ctx, id); !errors.Is(err, domain.ErrArtifactNotFound) {
			t.Errorf("Open(%q) вернул %v, ожидался отказ", id, err)
		}
		if err := store.Delete(ctx, id); !errors.Is(err, domain.ErrArtifactNotFound) {
			t.Errorf("Delete(%q) вернул %v, ожидался отказ", id, err)
		}
	}
}

func TestNewBlobStoreFailsOnFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := disk.NewBlobStore(filepath.Join(path, "sub")); err == nil {
		t.Error("ожидалась ошибка: папку нельзя создать внутри файла")
	}
}
