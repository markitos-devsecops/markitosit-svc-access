package types_test

import (
	"markitoit-svc-golden/internal/domain/types"
	"markitoit-svc-golden/internal/test"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHash_ItShouldCreateAResource(t *testing.T) {
	validHash := test.VALID_HASH

	sut, err := types.NewHash(validHash)

	assert.Nil(t, err)
	assert.NotNil(t, sut)
	assert.IsType(t, types.Hash{}, sut)
}

func TestHash_ItShouldResultAnErrorForAnInvalidHash(t *testing.T) {
	invalidHash := test.NOT_VALID_HASH

	sut, err := types.NewHash(invalidHash)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidHash, err)
	assert.Zero(t, sut)
}

func TestHash_ItShouldResultAnErrorForAnEmptyHash(t *testing.T) {
	emptyHash := ""

	sut, err := types.NewHash(emptyHash)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidHash, err)
	assert.Zero(t, sut)
}
