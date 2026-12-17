package types

import (
	"errors"
	"net/mail"
	"strings"
)

var ErrInvalidUsername = errors.New("invalid username. Must be a valid string as email")

type Username struct {
	value string
}

func NewUsername(value string) (Username, error) {
	address, err := mail.ParseAddress(value)
	if err != nil || value == "" || strings.TrimSpace(value) != value || address.Address != value {
		return Username{}, ErrInvalidUsername
	}

	return Username{value: value}, nil
}

func (s Username) Value() string {
	return s.value
}
