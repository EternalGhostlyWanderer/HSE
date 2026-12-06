// Package archive — адаптер порта Unpacker: zip, tar.gz или одиночный файл → дерево исходников.
package archive

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"strings"

	"dz3/analysis/internal/domain"
)

// Limits — защита от zip-бомб: сколько файлов и байт можно получить при распаковке.
type Limits struct {
	MaxFiles      int
	MaxFileBytes  int64
	MaxTotalBytes int64
}

// DefaultLimits — лимиты с запасом для учебного проекта.
func DefaultLimits() Limits {
	return Limits{MaxFiles: 5000, MaxFileBytes: 20 << 20, MaxTotalBytes: 100 << 20}
}

// Unpacker выбирает формат по расширению имени файла: .zip, .tar.gz/.tgz — архивы,
// .rar/.7z — не поддерживаются, всё остальное проверяется как одиночный файл.
type Unpacker struct {
	limits Limits
}

// NewUnpacker создаёт распаковщик с лимитами.
func NewUnpacker(limits Limits) *Unpacker {
	return &Unpacker{limits: limits}
}

// Unpack распаковывает содержимое; ошибки — доменные (повреждён, не поддерживается, слишком большой).
// Если файл назван архивом, но не открывается как архив, вердикт — «повреждён», а не «нет кода».
func (u *Unpacker) Unpack(name string, content []byte) (domain.SourceTree, error) {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return u.unzip(content)
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return u.untarGz(content)
	case strings.HasSuffix(lower, ".rar"), strings.HasSuffix(lower, ".7z"):
		return domain.SourceTree{}, fmt.Errorf("%w: RAR и 7z не поддерживаются — упакуйте работу в zip", domain.ErrUnsupportedArchive)
	default:
		return domain.NewSourceTree([]domain.SourceFile{domain.NewSourceFile(name, content)}), nil
	}
}

func (u *Unpacker) unzip(content []byte) (domain.SourceTree, error) {
	reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return domain.SourceTree{}, fmt.Errorf("%w: %v", domain.ErrUnreadableArchive, err)
	}
	collector := u.newCollector()
	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		file, err := entry.Open()
		if err != nil {
			return domain.SourceTree{}, fmt.Errorf("%w: %s: %v", domain.ErrUnreadableArchive, entry.Name, err)
		}
		err = collector.add(entry.Name, file)
		_ = file.Close()
		if err != nil {
			return domain.SourceTree{}, err
		}
	}
	return domain.NewSourceTree(collector.files), nil
}

func (u *Unpacker) untarGz(content []byte) (domain.SourceTree, error) {
	gz, err := gzip.NewReader(bytes.NewReader(content))
	if err != nil {
		return domain.SourceTree{}, fmt.Errorf("%w: %v", domain.ErrUnreadableArchive, err)
	}
	defer gz.Close()
	reader := tar.NewReader(gz)
	collector := u.newCollector()
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return domain.SourceTree{}, fmt.Errorf("%w: %v", domain.ErrUnreadableArchive, err)
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		if err := collector.add(header.Name, reader); err != nil {
			return domain.SourceTree{}, err
		}
	}
	return domain.NewSourceTree(collector.files), nil
}

// collector копит файлы и следит за лимитами: читает не больше лимита + 1 байт, поэтому
// даже архив, который «разворачивается» в гигабайты, не съест память.
type collector struct {
	limits Limits
	files  []domain.SourceFile
	total  int64
}

func (u *Unpacker) newCollector() *collector {
	return &collector{limits: u.limits}
}

func (c *collector) add(name string, content io.Reader) error {
	if len(c.files) >= c.limits.MaxFiles {
		return fmt.Errorf("%w: больше %d файлов", domain.ErrArchiveTooLarge, c.limits.MaxFiles)
	}
	data, err := io.ReadAll(io.LimitReader(content, c.limits.MaxFileBytes+1))
	if err != nil {
		return fmt.Errorf("%w: %s: %v", domain.ErrUnreadableArchive, name, err)
	}
	if int64(len(data)) > c.limits.MaxFileBytes {
		return fmt.Errorf("%w: файл %s больше %d МБ", domain.ErrArchiveTooLarge, name, c.limits.MaxFileBytes>>20)
	}
	c.total += int64(len(data))
	if c.total > c.limits.MaxTotalBytes {
		return fmt.Errorf("%w: больше %d МБ после распаковки", domain.ErrArchiveTooLarge, c.limits.MaxTotalBytes>>20)
	}
	c.files = append(c.files, domain.NewSourceFile(name, data))
	return nil
}
