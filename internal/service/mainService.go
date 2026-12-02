package service

import (
	"fmt"
	"shizonotes-be/internal/apperrors"
)

type MainService struct{}

// func NewMainService() Service {
// 	return &MainService{}
// }

func NewMainService() *MainService {
	return &MainService{}
}

func (svc *MainService) ValidateInput4(input string) (bool, error) {
	expected := "testword"
	if input == expected {
		return true, nil
	}
	return false, fmt.Errorf("%w: got %q, expected %q.", apperrors.ErrInvalidInput, input, expected)
}
