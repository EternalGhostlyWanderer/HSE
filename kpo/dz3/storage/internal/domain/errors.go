package domain

import "errors"

var (
	// ErrEmptyFileName — у присланного файла нет имени.
	ErrEmptyFileName = errors.New("у файла нет имени")
	// ErrInvalidFileName — имя содержит путь или управляющие символы.
	ErrInvalidFileName = errors.New("недопустимое имя файла")
	// ErrFileNameTooLong — имя длиннее 255 символов.
	ErrFileNameTooLong = errors.New("имя файла длиннее 255 символов")
	// ErrInvalidChecksum — строка не похожа на SHA-256 в hex.
	ErrInvalidChecksum = errors.New("контрольная сумма должна быть SHA-256 в hex")
	// ErrNegativeSize — размер файла меньше нуля.
	ErrNegativeSize = errors.New("размер файла не может быть отрицательным")
	// ErrEmptyArtifactID — артефакт без идентификатора.
	ErrEmptyArtifactID = errors.New("у артефакта нет идентификатора")
	// ErrArtifactNotFound — артефакта с таким id нет.
	ErrArtifactNotFound = errors.New("артефакт не найден")
)
