package contracts

import (
	"context"
	"markitoit-svc-golden/internal/domain/models"
	"markitoit-svc-golden/internal/domain/types"
)

type Repository interface {
	Ping(ctx context.Context) error
	Save(model *models.Credential) error
	Update(model *models.Credential) error
	Get(id *types.Id) (*models.Credential, error)
	GetByUsername(username *types.Username) (*models.Credential, error)
	Delete(id *types.Id) error
}
