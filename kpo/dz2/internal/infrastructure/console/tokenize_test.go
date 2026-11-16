// Юнит-тесты разбора строки на слова. Пакет console (внутренний),
// потому что tokenize — неэкспортируемая функция.
package console

import (
	"reflect"
	"testing"
)

func TestTokenize(t *testing.T) {
	cases := []struct {
		name string
		line string
		want []string
	}{
		{"пустая строка", "", nil},
		{"только пробелы", "   \t  ", nil},
		{"слова через пробел", "student add Иванов Иван", []string{"student", "add", "Иванов", "Иван"}},
		{"лишние пробелы", "  final   all  ", []string{"final", "all"}},
		{"кавычки объединяют слова", `criterion add "Домашние задания" 10 3`, []string{"criterion", "add", "Домашние задания", "10", "3"}},
		{"пустые кавычки — пустой аргумент", `a "" b`, []string{"a", "", "b"}},
		{"апостроф — обычный символ", "student add О'Нил Шон", []string{"student", "add", "О'Нил", "Шон"}},
		{"кавычки внутри слова", `ab"c d"e`, []string{"abc de"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tokenize(tc.line)
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("tokenize(%q) = %q, ожидали %q", tc.line, got, tc.want)
			}
		})
	}
}

func TestTokenizeUnclosedQuote(t *testing.T) {
	for _, line := range []string{`criterion add "Домашние задания 10 3`, `"`, `a "b" "c`} {
		if _, err := tokenize(line); err == nil {
			t.Errorf("tokenize(%q): ожидали ошибку «не закрыта кавычка»", line)
		}
	}
}

func TestParseNumber(t *testing.T) {
	for in, want := range map[string]float64{"10": 10, "8.5": 8.5, "8,5": 8.5, "0": 0} {
		got, err := parseNumber(in, "балл")
		if err != nil || got != want {
			t.Errorf("parseNumber(%q) = %v, %v; ожидали %v", in, got, err, want)
		}
	}
	for _, in := range []string{"", "abc", "1.2.3"} {
		if _, err := parseNumber(in, "балл"); err == nil {
			t.Errorf("parseNumber(%q): ожидали ошибку", in)
		}
	}
}
