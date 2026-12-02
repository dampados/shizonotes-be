package apperrors

import "errors"

var (
	ErrInvalidExpectedWord = errors.New("zalupa expected, not this")
	ErrInvalidInput        = errors.New("invalid input")
)
