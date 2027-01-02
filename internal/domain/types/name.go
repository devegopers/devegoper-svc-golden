package types

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrInvalidName = errors.New("name must start with a letter, contain only letters, numbers, and hyphens, end with a letter or number, and be between 10 and 150 characters long")
	nameRegex      = regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`)
)

type Name struct {
	value string
}

func NewName(value string) (Name, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))

	if len(normalized) < 10 || len(normalized) > 150 {
		return Name{}, ErrInvalidName
	}

	if !nameRegex.MatchString(normalized) {
		return Name{}, ErrInvalidName
	}

	return Name{value: normalized}, nil
}

func (s Name) Value() string {
	return s.value
}
