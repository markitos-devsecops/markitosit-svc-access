package test

import (
	"context"
	"errors"
	"markitoit-svc-golden/internal/domain/models"
	"markitoit-svc-golden/internal/domain/types"
	"time"
)

type RepositoryStubSpy struct {
	PingCalled          bool
	SaveCalled          bool
	UpdateCalled        bool
	GetCalled           bool
	DeleteCalled        bool
	GetByUsernameCalled bool
}

func NewRepositoryStubSpy() *RepositoryStubSpy {
	return &RepositoryStubSpy{
		PingCalled:          false,
		SaveCalled:          false,
		UpdateCalled:        false,
		GetCalled:           false,
		DeleteCalled:        false,
		GetByUsernameCalled: false,
	}
}

func (r *RepositoryStubSpy) Ping(ctx context.Context) error {
	r.PingCalled = true
	return nil
}

func (r *RepositoryStubSpy) Save(model *models.Credential) error {
	r.SaveCalled = true
	return nil
}

func (r *RepositoryStubSpy) SaveHaveBeenCalled() bool {
	result := r.SaveCalled

	r.SaveCalled = false

	return result
}

func (r *RepositoryStubSpy) Update(model *models.Credential) error {
	r.UpdateCalled = true
	return nil
}

func (r *RepositoryStubSpy) UpdateHaveBeenCalled() bool {
	result := r.UpdateCalled

	r.UpdateCalled = false

	return result
}

func (r *RepositoryStubSpy) Get(id *types.Id) (*models.Credential, error) {
	r.GetCalled = true

	resource, errs := models.NewExistingCredential(VALID_ID, VALID_USERNAME, VALID_HASH, VALID_TAGS, time.Now(), time.Now())
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	return resource, nil
}

func (r *RepositoryStubSpy) GetHaveBeenCalled() bool {
	result := r.GetCalled

	r.GetCalled = false

	return result
}

func (r *RepositoryStubSpy) Delete(id *types.Id) error {
	r.DeleteCalled = true
	return nil
}

func (r *RepositoryStubSpy) DeleteHaveBeenCalled() bool {
	result := r.DeleteCalled

	r.DeleteCalled = false

	return result
}

func (r *RepositoryStubSpy) GetByUsername(username *types.Username) (*models.Credential, error) {
	r.GetByUsernameCalled = true

	resource, _ := models.NewExistingCredential(VALID_ID, VALID_USERNAME, VALID_HASH, VALID_TAGS, time.Now(), time.Now())

	return resource, nil
}

func (r *RepositoryStubSpy) GetByUsernameHaveBeenCalled() bool {
	result := r.GetByUsernameCalled

	r.GetByUsernameCalled = false

	return result
}
