package application

import (
	"errors"
	"markitoit-svc-golden/internal/domain/contracts"
	"markitoit-svc-golden/internal/domain/models"
)

type RegisterUseCase struct {
	repository contracts.Repository
}

func NewRegisterUseCase(repository contracts.Repository) *RegisterUseCase {
	return &RegisterUseCase{
		repository: repository,
	}
}

func (c *RegisterUseCase) Execute(username, hash, tags string) (*string, error) {
	resource, errs := models.NewCredential(username, hash, tags)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	if err := c.repository.Save(resource); err != nil {
		return nil, err
	}

	result := resource.Id.Value()

	return &result, nil
}
