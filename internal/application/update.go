package application

import (
	"errors"
	"markitoit-svc-golden/internal/domain/contracts"
	"markitoit-svc-golden/internal/domain/types"
	"time"
)

type UpdateUseCase struct {
	repository contracts.Repository
}

func NewUpdateUseCase(repository contracts.Repository) *UpdateUseCase {
	return &UpdateUseCase{
		repository: repository,
	}
}

func (c *UpdateUseCase) Execute(id, username, hash, tags string) error {
	validId, err := types.NewId(id)
	if err != nil {
		return err
	}
	resource, err := c.repository.Get(&validId)
	if err != nil {
		return err
	}

	var errs []error
	validUsername, err := types.NewUsername(username)
	if err != nil {
		errs = append(errs, err)
	}

	validHash, err := types.NewHash(hash)
	if err != nil {
		errs = append(errs, err)
	}

	validTags, err := types.NewTags(tags)
	if err != nil {
		errs = append(errs, err)
	}

	resource.UpdatedAt = time.Now()
	resource.Username = validUsername
	resource.Hash = validHash
	resource.Tags = validTags

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	if err := c.repository.Update(resource); err != nil {
		return err
	}

	return nil
}
