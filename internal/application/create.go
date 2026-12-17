package application

import (
	"errors"
	"markitoit-svc-golden/internal/domain/models"
	"markitoit-svc-golden/internal/domain/persistence"
)

type CreateUseCase struct {
	repository persistence.Repository
}

func NewCreateUseCase(repository persistence.Repository) *CreateUseCase {
	return &CreateUseCase{
		repository: repository,
	}
}

func (c *CreateUseCase) Execute(username, hash, tags string) (*string, error) {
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
