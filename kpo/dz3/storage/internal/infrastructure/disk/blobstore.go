// Package disk — адаптер BlobStore: содержимое файлов лежит в папке (в Docker — на volume).
package disk

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"dz3/storage/internal/domain"
)

// BlobStore хранит содержимое артефакта в файле «{id}.bin».
type BlobStore struct {
	dir string
}

// NewBlobStore создаёт папку, если её ещё нет.
func NewBlobStore(dir string) (*BlobStore, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("папка для файлов %s: %w", dir, err)
	}
	return &BlobStore{dir: dir}, nil
}

// Put пишет атомарно: сначала во временный файл, потом переименование.
// Если загрузка оборвётся на середине, на диске не останется половины файла.
func (s *BlobStore) Put(_ context.Context, id domain.ArtifactID, content io.Reader) error {
	path, err := s.path(id)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return fmt.Errorf("временный файл: %w", err)
	}
	_, err = io.Copy(tmp, content)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return nil
}

// Open открывает содержимое на чтение.
func (s *BlobStore) Open(_ context.Context, id domain.ArtifactID) (io.ReadCloser, error) {
	path, err := s.path(id)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: нет содержимого %s", domain.ErrArtifactNotFound, id)
	}
	return file, err
}

// Delete удаляет содержимое; если файла уже нет — это не ошибка.
func (s *BlobStore) Delete(_ context.Context, id domain.ArtifactID) error {
	path, err := s.path(id)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// path строит путь только из «чистого» id: никаких «..» и разделителей.
func (s *BlobStore) path(id domain.ArtifactID) (string, error) {
	name := string(id)
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name {
		return "", fmt.Errorf("%w: %q", domain.ErrArtifactNotFound, name)
	}
	return filepath.Join(s.dir, name+".bin"), nil
}
