// Package memory — ArtifactRepository в памяти: для запуска без PostgreSQL (-db=memory) и для тестов.
package memory

import (
	"context"
	"fmt"
	"sync"

	"dz3/storage/internal/domain"
)

// ArtifactRepository хранит артефакты в map; запросы HTTP идут параллельно, поэтому RWMutex.
type ArtifactRepository struct {
	mu        sync.RWMutex
	artifacts map[domain.ArtifactID]domain.Artifact
}

// NewArtifactRepository создаёт пустой репозиторий.
func NewArtifactRepository() *ArtifactRepository {
	return &ArtifactRepository{artifacts: make(map[domain.ArtifactID]domain.Artifact)}
}

// Add сохраняет артефакт.
func (r *ArtifactRepository) Add(_ context.Context, artifact domain.Artifact) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.artifacts[artifact.GetID()] = artifact
	return nil
}

// FindByID ищет артефакт по id.
func (r *ArtifactRepository) FindByID(_ context.Context, id domain.ArtifactID) (domain.Artifact, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	artifact, ok := r.artifacts[id]
	if !ok {
		return domain.Artifact{}, fmt.Errorf("%w: %s", domain.ErrArtifactNotFound, id)
	}
	return artifact, nil
}

// Delete удаляет артефакт.
func (r *ArtifactRepository) Delete(_ context.Context, id domain.ArtifactID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.artifacts[id]; !ok {
		return fmt.Errorf("%w: %s", domain.ErrArtifactNotFound, id)
	}
	delete(r.artifacts, id)
	return nil
}
