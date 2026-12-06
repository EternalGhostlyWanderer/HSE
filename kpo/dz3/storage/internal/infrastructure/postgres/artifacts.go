// Package postgres — адаптер ArtifactRepository на PostgreSQL (база storage, к ней есть доступ только у этого сервиса).
package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"dz3/storage/internal/domain"
)

// Schema — таблицы сервиса хранения; применяется при старте.
//
//go:embed schema.sql
var Schema string

// ArtifactRepository хранит метаданные артефактов в таблице artifacts.
type ArtifactRepository struct {
	db *sql.DB
}

// NewArtifactRepository создаёт репозиторий поверх открытого подключения.
func NewArtifactRepository(db *sql.DB) *ArtifactRepository {
	return &ArtifactRepository{db: db}
}

// Add сохраняет артефакт.
func (r *ArtifactRepository) Add(ctx context.Context, artifact domain.Artifact) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO artifacts (id, name, size, sha256, stored_at) VALUES ($1, $2, $3, $4, $5)",
		string(artifact.GetID()), artifact.GetName().GetValue(), artifact.GetSize(),
		artifact.GetChecksum().GetValue(), artifact.GetStoredAt())
	if err != nil {
		return fmt.Errorf("сохранение артефакта %s: %w", artifact.GetID(), err)
	}
	return nil
}

// FindByID ищет артефакт по id.
func (r *ArtifactRepository) FindByID(ctx context.Context, id domain.ArtifactID) (domain.Artifact, error) {
	var (
		name, checksum string
		size           int64
		storedAt       time.Time
	)
	err := r.db.QueryRowContext(ctx,
		"SELECT name, size, sha256, stored_at FROM artifacts WHERE id = $1", string(id)).
		Scan(&name, &size, &checksum, &storedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Artifact{}, fmt.Errorf("%w: %s", domain.ErrArtifactNotFound, id)
	}
	if err != nil {
		return domain.Artifact{}, fmt.Errorf("чтение артефакта %s: %w", id, err)
	}
	return restoreArtifact(id, name, size, checksum, storedAt)
}

// Delete удаляет запись; если её не было — ErrArtifactNotFound.
func (r *ArtifactRepository) Delete(ctx context.Context, id domain.ArtifactID) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM artifacts WHERE id = $1", string(id))
	if err != nil {
		return fmt.Errorf("удаление артефакта %s: %w", id, err)
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return fmt.Errorf("%w: %s", domain.ErrArtifactNotFound, id)
	}
	return nil
}

// restoreArtifact собирает артефакт из строки таблицы через те же конструкторы, что и при создании.
func restoreArtifact(id domain.ArtifactID, name string, size int64, checksum string, storedAt time.Time) (domain.Artifact, error) {
	fileName, err := domain.NewFileName(name)
	if err != nil {
		return domain.Artifact{}, err
	}
	sum, err := domain.NewChecksum(checksum)
	if err != nil {
		return domain.Artifact{}, err
	}
	return domain.NewArtifact(id, fileName, size, sum, storedAt.UTC())
}
