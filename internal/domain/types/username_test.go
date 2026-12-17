package types_test

import (
	"markitoit-svc-golden/internal/domain/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUsername_ItShouldCreateAResource(t *testing.T) {
	validName := "username@domain.com"

	sut, err := types.NewUsername(validName)

	assert.Nil(t, err)
	assert.NotNil(t, sut)
	assert.IsType(t, types.Username{}, sut)
}

func TestUsername_ItShouldResultAnErrorForAnInvalidName(t *testing.T) {
	invalidName := "an invalid name must be username-formatted"

	sut, err := types.NewUsername(invalidName)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidUsername, err)
	assert.Zero(t, sut)
}

func TestUsername_ItShouldResultAnErrorForAnEmptyName(t *testing.T) {
	emptyName := ""

	sut, err := types.NewUsername(emptyName)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidUsername, err)
	assert.Zero(t, sut)
}
