package application

import (
	"errors"
	"markitoit-svc-golden/internal/domain/contracts"
	"markitoit-svc-golden/internal/domain/types"
)

var ErrUnauthorized error = errors.New("Invalid credentials")

type LoginUseCase struct {
	repository contracts.Repository
	hasher     contracts.Hasher
	tokener    contracts.Tokener
}

func NewLoginUseCase(repository contracts.Repository, hasher contracts.Hasher, tokener contracts.Tokener) *LoginUseCase {
	return &LoginUseCase{
		repository: repository,
		hasher:     hasher,
		tokener:    tokener,
	}
}

func (c *LoginUseCase) Execute(username, plainPassword string) (*string, error) {
	validUsername, err := types.NewUsername(username)
	if err != nil {
		return nil, ErrUnauthorized
	}
	existing, err := c.repository.GetByUsername(&validUsername)
	if err != nil {
		return nil, ErrUnauthorized
	}

	if !c.hasher.CheckHash(existing.Hash.Value(), plainPassword) {
		return nil, ErrUnauthorized
	}

	result, err := c.tokener.GenerateToken(existing.Id.Value())
	if err != nil {
		return nil, ErrUnauthorized
	}

	return &result, nil
}
