// Package domain — модель сервиса проверки: сдача, отчёт о проверке, правила «собираемости».
package domain

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const maxLoginLength = 64

var (
	// Логин ВШЭ: инициалы имени и отчества и фамилия латиницей; дефис — для двойной фамилии,
	// суффикс «_N» — так почта ВШЭ различает тёзок (aaivanova_5).
	loginPattern      = regexp.MustCompile("^[a-z]{2}[a-z]+(-[a-z]+)*(_[0-9]+)?$")
	assignmentPattern = regexp.MustCompile("^[a-z0-9][a-z0-9._-]{0,31}$")
	studentDomains    = []string{"edu.hse.ru", "hse.ru"}
)

// StudentID — студент: логин ВШЭ («aaivanova») или почта с ним («aaivanova@edu.hse.ru»).
// Хранится всегда логин, поэтому сдачи с логина и с почты — попытки одного и того же студента.
type StudentID struct {
	value string
}

// NewStudentID проверяет логин или почту и приводит к логину в нижнем регистре.
func NewStudentID(raw string) (StudentID, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if local, emailDomain, isEmail := strings.Cut(value, "@"); isEmail {
		if !slices.Contains(studentDomains, emailDomain) {
			return StudentID{}, fmt.Errorf("%w: почта «%s» не в домене edu.hse.ru или hse.ru", ErrInvalidStudentID, raw)
		}
		value = local
	}
	if len(value) > maxLoginLength || !loginPattern.MatchString(value) {
		return StudentID{}, fmt.Errorf("%w: «%s»", ErrInvalidStudentID, raw)
	}
	return StudentID{value: value}, nil
}

// GetValue возвращает логин.
func (s StudentID) GetValue() string {
	return s.value
}

// AssignmentID — код задания («dz-3»): он попадает в URL, поэтому только латиница, цифры, «-», «_», «.».
type AssignmentID struct {
	value string
}

// NewAssignmentID проверяет код задания и приводит его к нижнему регистру.
func NewAssignmentID(raw string) (AssignmentID, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if !assignmentPattern.MatchString(value) {
		return AssignmentID{}, fmt.Errorf("%w: «%s»", ErrInvalidAssignmentID, raw)
	}
	return AssignmentID{value: value}, nil
}

// GetValue возвращает код задания.
func (a AssignmentID) GetValue() string {
	return a.value
}
