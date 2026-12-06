package application

import (
	"time"

	"dz3/storage/internal/domain"
)

// ArtifactDTO — метаданные артефакта для ответа API.
type ArtifactDTO struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	SHA256   string    `json:"sha256"`
	StoredAt time.Time `json:"stored_at"`
}

func toArtifactDTO(a domain.Artifact) ArtifactDTO {
	return ArtifactDTO{
		ID:       string(a.GetID()),
		Name:     a.GetName().GetValue(),
		Size:     a.GetSize(),
		SHA256:   a.GetChecksum().GetValue(),
		StoredAt: a.GetStoredAt(),
	}
}
