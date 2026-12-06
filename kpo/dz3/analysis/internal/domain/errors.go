package domain

import "errors"

var (
	// ErrInvalidStudentID — логин студента не похож на логин ВШЭ.
	ErrInvalidStudentID = errors.New("неверный логин студента")
	// ErrInvalidAssignmentID — код задания с недопустимыми символами.
	ErrInvalidAssignmentID = errors.New("неверный код задания")
	// ErrInvalidArtifactRef — ссылка на файл неполная.
	ErrInvalidArtifactRef = errors.New("неверная ссылка на файл")
	// ErrInvalidSubmission — у сдачи нет id или номер попытки меньше 1.
	ErrInvalidSubmission = errors.New("неверные данные сдачи")
	// ErrUnknownVerdict — вердикт проверки не из списка passed/warning/failed.
	ErrUnknownVerdict = errors.New("неизвестный вердикт проверки")
	// ErrEmptyReport — отчёт без единой проверки.
	ErrEmptyReport = errors.New("в отчёте нет ни одной проверки")
	// ErrSubmissionNotFound — сдачи с таким id нет.
	ErrSubmissionNotFound = errors.New("сдача не найдена")
	// ErrAttemptTaken — номер попытки уже занят: две сдачи одного студента пришли одновременно.
	ErrAttemptTaken = errors.New("номер попытки уже занят параллельной сдачей")
	// ErrUnreadableArchive — архив повреждён.
	ErrUnreadableArchive = errors.New("архив повреждён")
	// ErrUnsupportedArchive — формат архива не поддерживается.
	ErrUnsupportedArchive = errors.New("формат архива не поддерживается")
	// ErrArchiveTooLarge — после распаковки слишком много файлов или байт (защита от zip-бомб).
	ErrArchiveTooLarge = errors.New("архив слишком большой после распаковки")
)
