package types_test

import (
	"markitoit-svc-golden/internal/domain/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHash_ItShouldCreateAResource(t *testing.T) {
	validHash := "This is a valid hash with more than 10 characters."

	sut, err := types.NewHash(validHash)

	assert.Nil(t, err)
	assert.NotNil(t, sut)
	assert.IsType(t, types.Hash{}, sut)
}

func TestHash_ItShouldResultAnErrorForAnInvalidHash(t *testing.T) {
	invalidHash := "a"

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
