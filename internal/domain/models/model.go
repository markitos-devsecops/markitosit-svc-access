package models

import (
	"markitoit-svc-golden/internal/domain/types"
	"time"
)

type Credential struct {
	Id        types.Id
	Username  types.Username
	Hash      types.Hash
	Tags      types.Tags
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewExistingCredential(id, username, hash, tags string, createdAt time.Time, updatedAt time.Time) (*Credential, []error) {
	var errs []error
	validId, err := types.NewId(id)
	if err != nil {
		errs = append(errs, err)
	}

	validName, err := types.NewUsername(username)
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

	if len(errs) > 0 {
		return nil, errs
	}

	return &Credential{
		Id:        validId,
		Username:  validName,
		Hash:      validHash,
		Tags:      validTags,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

func NewCredential(username, hash, tags string) (*Credential, []error) {
	var errs []error
	validId, err := types.NewRandomId()
	if err != nil {
		errs = append(errs, err)
	}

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

	if len(errs) > 0 {
		return nil, errs
	}

	return &Credential{
		Id:        validId,
		Username:  validUsername,
		Hash:      validHash,
		Tags:      validTags,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}
