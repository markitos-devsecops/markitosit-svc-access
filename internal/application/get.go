package application

import (
	"markitoit-svc-golden/internal/domain/models"
	"markitoit-svc-golden/internal/domain/persistence"
	"markitoit-svc-golden/internal/domain/types"
)

type GetUseCase struct {
	repository persistence.Repository
}

func NewGetUseCase(repository persistence.Repository) *GetUseCase {
	return &GetUseCase{
		repository: repository,
	}
}

func (c *GetUseCase) Execute(id string) (*models.Credential, error) {
	validId, err := types.NewId(id)
	if err != nil {
		return nil, err
	}
	resource, err := c.repository.Get(&validId)
	if err != nil {
		return nil, err
	}

	return resource, nil
}
