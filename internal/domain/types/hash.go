package types

import (
	"fmt"
	"unicode/utf8"
)

var HASH_HOW_MANY_CHARS int = 60

var ErrInvalidHash = fmt.Errorf("invalid hash. Must be %d characters", HASH_HOW_MANY_CHARS)

type Hash struct {
	value string
}

func NewHash(value string) (Hash, error) {
	length := utf8.RuneCountInString(value)
	if length < HASH_HOW_MANY_CHARS || length > HASH_HOW_MANY_CHARS {
		return Hash{}, ErrInvalidHash
	}

	return Hash{value: value}, nil
}

func (h Hash) Value() string {
	return h.value
}
