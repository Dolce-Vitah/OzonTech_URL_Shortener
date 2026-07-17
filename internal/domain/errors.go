package domain

import "errors"

var (
	// ErrInvalidURL означает, что переданный URL не проходит правила валидации сервиса.
	ErrInvalidURL = errors.New("invalid url")

	// ErrInvalidCode означает, что короткий код имеет неверный формат.
	ErrInvalidCode = errors.New("invalid short code")

	// ErrNotFound означает, что валидный короткий код не найден в хранилище.
	ErrNotFound = errors.New("short code not found")

	// ErrCodeCollision означает, что сгенерированный код уже принадлежит другому URL.
	ErrCodeCollision = errors.New("short code collision")

	// ErrTooManyCollisions означает, что сервис исчерпал попытки генерации кода.
	ErrTooManyCollisions = errors.New("too many short code collisions")
)
