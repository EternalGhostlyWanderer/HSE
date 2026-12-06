package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"dz3/storage/internal/domain"
)

func TestNewFileName(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr error
	}{
		{name: "обычное имя", raw: "dz3.zip", want: "dz3.zip"},
		{name: "кириллица и пробелы по краям", raw: "  ДЗ_финал_финал2.zip ", want: "ДЗ_финал_финал2.zip"},
		{name: "пустое", raw: "   ", wantErr: domain.ErrEmptyFileName},
		{name: "путь со слешем", raw: "../../etc/passwd", wantErr: domain.ErrInvalidFileName},
		{name: "обратный слеш", raw: "C:\\work\\dz.zip", wantErr: domain.ErrInvalidFileName},
		{name: "две точки", raw: "..", wantErr: domain.ErrInvalidFileName},
		{name: "управляющий символ", raw: "dz\n.zip", wantErr: domain.ErrInvalidFileName},
		{name: "слишком длинное", raw: strings.Repeat("я", 256), wantErr: domain.ErrFileNameTooLong},
		{name: "ровно 255 символов", raw: strings.Repeat("я", 255), want: strings.Repeat("я", 255)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewFileName(tc.raw)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ошибка %v, ожидалась %v", err, tc.wantErr)
			}
			if err == nil && got.GetValue() != tc.want {
				t.Errorf("имя %q, ожидалось %q", got.GetValue(), tc.want)
			}
		})
	}
}

func TestNewChecksum(t *testing.T) {
	valid := strings.Repeat("ab", 32)
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr error
	}{
		{name: "нижний регистр", raw: valid, want: valid},
		{name: "верхний регистр приводится", raw: strings.ToUpper(valid), want: valid},
		{name: "короткая", raw: "abc", wantErr: domain.ErrInvalidChecksum},
		{name: "не hex", raw: strings.Repeat("zz", 32), wantErr: domain.ErrInvalidChecksum},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewChecksum(tc.raw)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ошибка %v, ожидалась %v", err, tc.wantErr)
			}
			if err == nil && got.GetValue() != tc.want {
				t.Errorf("сумма %q, ожидалась %q", got.GetValue(), tc.want)
			}
		})
	}
}

func TestNewArtifact(t *testing.T) {
	name, _ := domain.NewFileName("dz3.zip")
	sum, _ := domain.NewChecksum(strings.Repeat("0", 64))
	at := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)

	artifact, err := domain.NewArtifact("art_1", name, 0, sum, at)
	if err != nil {
		t.Fatalf("пустой файл должен приниматься хранилищем, получена ошибка %v", err)
	}
	if !artifact.IsEmpty() {
		t.Errorf("IsEmpty() = false для файла 0 байт")
	}
	if artifact.GetID() != "art_1" || artifact.GetName() != name || artifact.GetChecksum() != sum ||
		!artifact.GetStoredAt().Equal(at) || artifact.GetSize() != 0 {
		t.Errorf("геттеры вернули не то, что передали в конструктор")
	}

	if _, err := domain.NewArtifact("", name, 1, sum, at); !errors.Is(err, domain.ErrEmptyArtifactID) {
		t.Errorf("ошибка %v, ожидалась ErrEmptyArtifactID", err)
	}
	if _, err := domain.NewArtifact("art_1", name, -1, sum, at); !errors.Is(err, domain.ErrNegativeSize) {
		t.Errorf("ошибка %v, ожидалась ErrNegativeSize", err)
	}
}
