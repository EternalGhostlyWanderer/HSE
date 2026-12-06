// Package domain — модель сервиса хранения: артефакт и порты хранилищ. Про студентов и задания здесь ничего нет.
package domain

import (
	"encoding/hex"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const maxFileNameLength = 255

// ArtifactID — идентификатор артефакта; правил нет, нужна только типобезопасность.
type ArtifactID string

// FileName — имя, под которым файл прислали. Оно только для показа: на диске файл лежит под ArtifactID,
// поэтому имя вроде «../../etc/passwd» ничего не сломает.
type FileName struct {
	value string
}

// NewFileName проверяет имя: не пустое, без пути и управляющих символов, не длиннее 255 символов.
func NewFileName(raw string) (FileName, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return FileName{}, ErrEmptyFileName
	}
	if !utf8.ValidString(name) || name == "." || name == ".." ||
		strings.ContainsAny(name, "/\\") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return FileName{}, fmt.Errorf("%w: «%s»", ErrInvalidFileName, name)
	}
	if utf8.RuneCountInString(name) > maxFileNameLength {
		return FileName{}, fmt.Errorf("%w: %d символов", ErrFileNameTooLong, utf8.RuneCountInString(name))
	}
	return FileName{value: name}, nil
}

// GetValue возвращает имя файла.
func (n FileName) GetValue() string {
	return n.value
}

// Checksum — SHA-256 содержимого в hex: по ней видно, что файл дошёл без искажений.
type Checksum struct {
	value string
}

// NewChecksum проверяет, что строка — 64 hex-символа, и приводит её к нижнему регистру.
func NewChecksum(raw string) (Checksum, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if _, err := hex.DecodeString(value); err != nil || len(value) != 64 {
		return Checksum{}, fmt.Errorf("%w: «%s»", ErrInvalidChecksum, raw)
	}
	return Checksum{value: value}, nil
}

// GetValue возвращает контрольную сумму.
func (c Checksum) GetValue() string {
	return c.value
}

// Artifact — сохранённый файл: как назывался, сколько весит, контрольная сумма и время сохранения.
type Artifact struct {
	id       ArtifactID
	name     FileName
	size     int64
	checksum Checksum
	storedAt time.Time
}

// NewArtifact создаёт артефакт. Пустой файл допустим: хранилище не решает, годится ли работа,
// это дело сервиса проверки.
func NewArtifact(id ArtifactID, name FileName, size int64, checksum Checksum, storedAt time.Time) (Artifact, error) {
	if id == "" {
		return Artifact{}, ErrEmptyArtifactID
	}
	if size < 0 {
		return Artifact{}, fmt.Errorf("%w: %d", ErrNegativeSize, size)
	}
	return Artifact{id: id, name: name, size: size, checksum: checksum, storedAt: storedAt}, nil
}

// GetID возвращает идентификатор.
func (a Artifact) GetID() ArtifactID {
	return a.id
}

// GetName возвращает исходное имя файла.
func (a Artifact) GetName() FileName {
	return a.name
}

// GetSize возвращает размер в байтах.
func (a Artifact) GetSize() int64 {
	return a.size
}

// GetChecksum возвращает SHA-256 содержимого.
func (a Artifact) GetChecksum() Checksum {
	return a.checksum
}

// GetStoredAt возвращает время сохранения.
func (a Artifact) GetStoredAt() time.Time {
	return a.storedAt
}

// IsEmpty сообщает, что файл пустой (0 байт).
func (a Artifact) IsEmpty() bool {
	return a.size == 0
}
