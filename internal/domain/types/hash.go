package types

import (
	"errors"
	"unicode/utf8"
)

const (
	minHashLength = 10
	maxHashLength = 100
)

var ErrInvalidHash = errors.New("invalid hash. Must be between 10 and 100 characters")

type Hash struct {
	value string
}

func NewHash(value string) (Hash, error) {
	length := utf8.RuneCountInString(value)
	if length < minHashLength || length > maxHashLength {
		return Hash{}, ErrInvalidHash
	}

	return Hash{value: value}, nil
}

func (h Hash) Value() string {
	return h.value
}
