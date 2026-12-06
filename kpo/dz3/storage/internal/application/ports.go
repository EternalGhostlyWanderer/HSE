// Package application — сценарии сервиса хранения и его порты.
package application

import (
	"context"
	"io"
	"time"
)

// Clock — порт часов: в тестах время фиксированное.
type Clock interface {
	Now() time.Time
}

// IDGenerator — порт генератора идентификаторов.
type IDGenerator interface {
	NewID(prefix string) string
}

// ArtifactService — входной порт: через него HTTP-адаптер вызывает сценарии.
type ArtifactService interface {
	Upload(ctx context.Context, name string, content io.Reader) (ArtifactDTO, error)
	Get(ctx context.Context, id string) (ArtifactDTO, error)
	Open(ctx context.Context, id string) (ArtifactDTO, io.ReadCloser, error)
	Delete(ctx context.Context, id string) error
}
