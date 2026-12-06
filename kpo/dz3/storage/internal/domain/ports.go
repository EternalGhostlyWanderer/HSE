package domain

import (
	"context"
	"io"
)

// ArtifactRepository — порт хранилища метаданных артефактов.
type ArtifactRepository interface {
	Add(ctx context.Context, artifact Artifact) error
	FindByID(ctx context.Context, id ArtifactID) (Artifact, error)
	Delete(ctx context.Context, id ArtifactID) error
}

// BlobStore — порт хранилища содержимого. Сейчас это папка на диске, для S3 понадобится только новый адаптер.
// Put атомарен: после сбоя не остаётся половины файла.
type BlobStore interface {
	Put(ctx context.Context, id ArtifactID, content io.Reader) error
	Open(ctx context.Context, id ArtifactID) (io.ReadCloser, error)
	Delete(ctx context.Context, id ArtifactID) error
}
