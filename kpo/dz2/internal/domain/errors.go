package domain

import "errors"

var (
	ErrInvalidScore         = errors.New("балл должен быть неотрицательным числом")
	ErrInvalidMaxScore      = errors.New("максимальный балл критерия должен быть больше нуля")
	ErrInvalidWeight        = errors.New("вес критерия должен быть больше нуля")
	ErrInvalidPercent       = errors.New("процент должен быть в диапазоне 0..100")
	ErrInvalidName          = errors.New("ФИО: фамилия и имя обязательны, отчество по желанию; только буквы, дефис и апостроф")
	ErrInvalidCriterionName = errors.New("название критерия не может быть пустым")
	ErrCommentTooLong       = errors.New("комментарий слишком длинный")
	ErrScoreOutOfRange      = errors.New("балл выходит за пределы критерия")
	ErrCriterionNotFound    = errors.New("критерия нет в рубрикаторе")
	ErrDuplicateCriterion   = errors.New("критерий с таким названием уже есть в рубрикаторе")
	ErrCriterionInUse       = errors.New("по критерию уже выставлены оценки")
	ErrDuplicateEvaluation  = errors.New("по этому критерию студенту уже выставлена оценка")
	ErrEvaluationNotFound   = errors.New("оценка не найдена")
	ErrStudentNotFound      = errors.New("студент не найден")
	ErrStudentExists        = errors.New("студент с таким id уже существует")
	ErrNilStrategy          = errors.New("не задана стратегия подсчёта итога")
)
