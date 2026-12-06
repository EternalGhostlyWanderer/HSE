package domain_test

import (
	"errors"
	"strings"
	"testing"

	"dz3/analysis/internal/domain"
)

func TestNewStudentID(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "логин", raw: "aaivanova", want: "aaivanova"},
		{name: "почта edu.hse.ru", raw: "aaivanova@edu.hse.ru", want: "aaivanova"},
		{name: "почта hse.ru", raw: "ppetrov@hse.ru", want: "ppetrov"},
		{name: "регистр и пробелы", raw: "  AAIvanova@EDU.HSE.RU ", want: "aaivanova"},
		{name: "суффикс тёзки", raw: "aaivanova_5@edu.hse.ru", want: "aaivanova_5"},
		{name: "двойная фамилия", raw: "aarimskaya-korsakova", want: "aarimskaya-korsakova"},
		{name: "чужой домен", raw: "aaivanova@gmail.com", wantErr: true},
		{name: "кириллица", raw: "ааиванова", wantErr: true},
		{name: "слишком короткий", raw: "ab", wantErr: true},
		{name: "цифры в начале", raw: "1aivanova", wantErr: true},
		{name: "пустой", raw: "", wantErr: true},
		{name: "слишком длинный", raw: strings.Repeat("a", 65), wantErr: true},
		{name: "пробел внутри", raw: "aa ivanova", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NewStudentID(tc.raw)
			if tc.wantErr {
				if !errors.Is(err, domain.ErrInvalidStudentID) {
					t.Errorf("ошибка %v, ожидалась ErrInvalidStudentID", err)
				}
				return
			}
			if err != nil || got.GetValue() != tc.want {
				t.Errorf("получено %q (%v), ожидалось %q", got.GetValue(), err, tc.want)
			}
		})
	}
}

func TestNewAssignmentID(t *testing.T) {
	tests := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{raw: "dz-3", want: "dz-3"},
		{raw: " KPO.DZ_3 ", want: "kpo.dz_3"},
		{raw: "3", want: "3"},
		{raw: "", wantErr: true},
		{raw: "-dz", wantErr: true},
		{raw: "дз-3", wantErr: true},
		{raw: "dz/3", wantErr: true},
		{raw: strings.Repeat("a", 33), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			got, err := domain.NewAssignmentID(tc.raw)
			if tc.wantErr {
				if !errors.Is(err, domain.ErrInvalidAssignmentID) {
					t.Errorf("ошибка %v, ожидалась ErrInvalidAssignmentID", err)
				}
				return
			}
			if err != nil || got.GetValue() != tc.want {
				t.Errorf("получено %q (%v), ожидалось %q", got.GetValue(), err, tc.want)
			}
		})
	}
}
