package domain

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type StudentID string
type CriterionID string
type EvaluationID string
type Score struct{ value float64 }

func NewScore(v float64) (Score, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return Score{}, fmt.Errorf("%w: %v", ErrInvalidScore, v)
	}
	return Score{value: v}, nil
}

func (s Score) GetValue() float64 { return s.value }

type MaxScore struct{ value float64 }

func NewMaxScore(v float64) (MaxScore, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return MaxScore{}, fmt.Errorf("%w: %v", ErrInvalidMaxScore, v)
	}
	return MaxScore{value: v}, nil
}

func (m MaxScore) GetValue() float64 { return m.value }

type Weight struct{ value float64 }

func NewWeight(v float64) (Weight, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return Weight{}, fmt.Errorf("%w: %v", ErrInvalidWeight, v)
	}
	return Weight{value: v}, nil
}

func (w Weight) GetValue() float64 { return w.value }

// Percent — итог в процентах, всегда в диапазоне [0, 100].
type Percent struct{ value float64 }

const percentEpsilon = 1e-9

func NewPercent(v float64) (Percent, error) {
	if math.IsNaN(v) || v < -percentEpsilon || v > 100+percentEpsilon {
		return Percent{}, fmt.Errorf("%w: %v", ErrInvalidPercent, v)
	}
	return Percent{value: math.Min(100, math.Max(0, v))}, nil
}

func (p Percent) GetValue() float64 { return p.value }

func (p Percent) OutOfTen() float64 { return p.value / 10 }

// FullName — ФИО студента: фамилия и имя обязательны, отчество — по желанию.
// Каждая часть состоит из букв; внутри допустимы дефис и апостроф (Анна-Мария, О'Нил).
type FullName struct {
	lastName   string
	firstName  string
	middleName string // пустая строка, если отчества нет
}

// NewFullName принимает «Фамилия Имя» или «Фамилия Имя Отчество».
func NewFullName(s string) (FullName, error) {
	parts := strings.Fields(s) // лишние пробелы отбрасываются
	if len(parts) < 2 || len(parts) > 3 {
		return FullName{}, ErrInvalidName
	}
	for _, p := range parts {
		if !isNamePart(p) {
			return FullName{}, ErrInvalidName
		}
	}
	n := FullName{lastName: parts[0], firstName: parts[1]}
	if len(parts) == 3 {
		n.middleName = parts[2]
	}
	return n, nil
}

// isNamePart: начинается с буквы, заканчивается буквой, внутри — буквы, дефис, апостроф.
func isNamePart(p string) bool {
	runes := []rune(p)
	isLetter := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsMark(r) }
	if !unicode.IsLetter(runes[0]) || !isLetter(runes[len(runes)-1]) {
		return false
	}
	for _, r := range runes {
		if !isLetter(r) && r != '-' && r != '\'' && r != '’' {
			return false
		}
	}
	return true
}

func (n FullName) GetLastName() string   { return n.lastName }
func (n FullName) GetFirstName() string  { return n.firstName }
func (n FullName) GetMiddleName() string { return n.middleName }
func (n FullName) HasMiddleName() bool   { return n.middleName != "" }

// GetValue — ФИО одной строкой
func (n FullName) GetValue() string {
	if n.HasMiddleName() {
		return n.lastName + " " + n.firstName + " " + n.middleName
	}
	return n.lastName + " " + n.firstName
}

const maxCommentLen = 500

// Comment — необязательный комментарий к оценке
type Comment struct{ value string }

func NewComment(s string) (Comment, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxCommentLen {
		return Comment{}, ErrCommentTooLong
	}
	return Comment{value: s}, nil
}

func (c Comment) GetValue() string { return c.value }

// formatNumber печатает число без лишних нулей
func formatNumber(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
