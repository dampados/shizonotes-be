package apperrors

import "errors"

var (
	ErrConfigFileNotFound = errors.New("Config file .env not found")
)
