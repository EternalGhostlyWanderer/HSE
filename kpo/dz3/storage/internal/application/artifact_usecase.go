package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"

	"dz3/storage/internal/domain"
)

// ArtifactUseCase — сценарии хранилища: сохранить файл, выдать метаданные и содержимое, удалить.
type ArtifactUseCase struct {
	artifacts domain.ArtifactRepository
	blobs     domain.BlobStore
	clock     Clock
	ids       IDGenerator
}

// NewArtifactUseCase собирает сценарий из портов.
func NewArtifactUseCase(artifacts domain.ArtifactRepository, blobs domain.BlobStore, clock Clock, ids IDGenerator) *ArtifactUseCase {
	return &ArtifactUseCase{artifacts: artifacts, blobs: blobs, clock: clock, ids: ids}
}

// Upload сохраняет файл. Размер и SHA-256 считаются на лету, пока файл пишется на диск, —
// файл целиком в память не загружается.
func (u *ArtifactUseCase) Upload(ctx context.Context, name string, content io.Reader) (ArtifactDTO, error) {
	fileName, err := domain.NewFileName(name)
	if err != nil {
		return ArtifactDTO{}, err
	}
	id := domain.ArtifactID(u.ids.NewID("art"))
	hash := sha256.New()
	counter := &countingReader{reader: io.TeeReader(content, hash)}
	if err := u.blobs.Put(ctx, id, counter); err != nil {
		return ArtifactDTO{}, fmt.Errorf("запись файла «%s»: %w", fileName.GetValue(), err)
	}
	checksum, err := domain.NewChecksum(hex.EncodeToString(hash.Sum(nil)))
	if err != nil {
		u.discard(ctx, id)
		return ArtifactDTO{}, err
	}
	artifact, err := domain.NewArtifact(id, fileName, counter.count, checksum, u.clock.Now())
	if err == nil {
		err = u.artifacts.Add(ctx, artifact)
	}
	if err != nil {
		u.discard(ctx, id)
		return ArtifactDTO{}, err
	}
	return toArtifactDTO(artifact), nil
}

// Get возвращает метаданные артефакта.
func (u *ArtifactUseCase) Get(ctx context.Context, id string) (ArtifactDTO, error) {
	artifact, err := u.artifacts.FindByID(ctx, domain.ArtifactID(id))
	if err != nil {
		return ArtifactDTO{}, err
	}
	return toArtifactDTO(artifact), nil
}

// Open возвращает метаданные и поток содержимого; закрыть поток должен вызывающий.
// Сначала ищем запись в базе: на диск идём только по id, который точно существует.
func (u *ArtifactUseCase) Open(ctx context.Context, id string) (ArtifactDTO, io.ReadCloser, error) {
	artifact, err := u.artifacts.FindByID(ctx, domain.ArtifactID(id))
	if err != nil {
		return ArtifactDTO{}, nil, err
	}
	content, err := u.blobs.Open(ctx, artifact.GetID())
	if err != nil {
		return ArtifactDTO{}, nil, err
	}
	return toArtifactDTO(artifact), content, nil
}

// Delete удаляет артефакт. Его вызывает gateway, когда сдача не состоялась (компенсация).
func (u *ArtifactUseCase) Delete(ctx context.Context, id string) error {
	artifactID := domain.ArtifactID(id)
	if err := u.artifacts.Delete(ctx, artifactID); err != nil {
		return err
	}
	return u.blobs.Delete(ctx, artifactID)
}

// discard убирает файл, для которого не удалось сохранить метаданные, — без них его никто не найдёт.
// Контекст отвязан от запроса: убрать файл нужно, даже если клиент уже отключился.
func (u *ArtifactUseCase) discard(ctx context.Context, id domain.ArtifactID) {
	_ = u.blobs.Delete(context.WithoutCancel(ctx), id)
}

type countingReader struct {
	reader io.Reader
	count  int64
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.count += int64(n)
	return n, err
}
