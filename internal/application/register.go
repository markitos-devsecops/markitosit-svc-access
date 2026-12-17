package application

import (
	"errors"
	"markitoit-svc-golden/internal/domain/contracts"
	"markitoit-svc-golden/internal/domain/models"
)

type RegisterUseCase struct {
	repository contracts.Repository
	hasher     contracts.Hasher
}

func NewRegisterUseCase(repository contracts.Repository, hasher contracts.Hasher) *RegisterUseCase {
	return &RegisterUseCase{
		repository: repository,
		hasher:     hasher,
	}
}

func (c *RegisterUseCase) Execute(username, hash, tags string) (*string, error) {
	hashedPassword, err := c.hasher.Hash(hash)
	if err != nil {
		return nil, err
	}

	resource, errs := models.NewCredential(username, hashedPassword, tags)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	if err := c.repository.Save(resource); err != nil {
		return nil, err
	}

	result := resource.Id.Value()

	return &result, nil
}
