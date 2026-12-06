package postgres_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"dz3/platform/postgres"
	"dz3/storage/internal/domain"
	pgrepo "dz3/storage/internal/infrastructure/postgres"
)

// Интеграционный тест: нужен живой PostgreSQL. Запуск — см. README, раздел «Тесты».
func TestArtifactRepository(t *testing.T) {
	dsn := os.Getenv("TEST_STORAGE_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_STORAGE_DATABASE_URL не задан — интеграционный тест пропущен")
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
	repo := pgrepo.NewArtifactRepository(db)

	name, _ := domain.NewFileName("ДЗ.zip")
	sum, _ := domain.NewChecksum(strings.Repeat("a", 64))
	id := domain.ArtifactID("art_test_" + time.Now().Format("150405.000000"))
	at := time.Now().UTC().Truncate(time.Microsecond)
	artifact, _ := domain.NewArtifact(id, name, 42, sum, at)

	if err := repo.Add(ctx, artifact); err != nil {
		t.Fatalf("Add: %v", err)
	}
	got, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.GetName() != name || got.GetSize() != 42 || got.GetChecksum() != sum || !got.GetStoredAt().Equal(at) {
		t.Errorf("прочитано не то, что сохранено: %+v", got)
	}
	if err := repo.Delete(ctx, id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.FindByID(ctx, id); !errors.Is(err, domain.ErrArtifactNotFound) {
		t.Errorf("после удаления FindByID вернул %v, ожидался ErrArtifactNotFound", err)
	}
	if err := repo.Delete(ctx, id); !errors.Is(err, domain.ErrArtifactNotFound) {
		t.Errorf("повторное удаление вернуло %v, ожидался ErrArtifactNotFound", err)
	}
}
