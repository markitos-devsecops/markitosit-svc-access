package application_test

import (
	"fmt"
	"markitoit-svc-golden/internal/application"
	"markitoit-svc-golden/internal/domain/types"
	"markitoit-svc-golden/internal/test"
	"testing"

	"github.com/stretchr/testify/assert"
)

var createRepository = test.NewRepositoryStubSpy()
var hasher = test.NewHasherStubSpy()
var registerSut = application.NewRegisterUseCase(createRepository, hasher)

func TestRegister_ItShouldCreateAResource(t *testing.T) {

	result, err := registerSut.Execute(test.VALID_USERNAME, test.VALID_HASH, test.VALID_TAGS)

	assert.NotNil(t, result)
	assert.NoError(t, err)
	assert.True(t, createRepository.SaveHaveBeenCalled())
	assert.True(t, hasher.HashHaveBeenCalled())
	assert.True(t, types.IsUUIDV4(*result))
	assert.False(t, hasher.HashHaveBeenCalled())
}

func TestRegister_ItShouldResultAnErrorOnInvalidUsername(t *testing.T) {
	fmt.Println("hasher.HashHaveBeenCalled()", hasher.HashHaveBeenCalled())
	result, err := registerSut.Execute(test.NOT_VALID_USERNAME, test.VALID_HASH, test.VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidUsername)
	assert.False(t, createRepository.SaveHaveBeenCalled())
	assert.True(t, hasher.HashHaveBeenCalled())

}

func TestRegister_ItShouldResultAnErrorOnInvalidHash(t *testing.T) {
	result, err := registerSut.Execute(test.VALID_USERNAME, test.NOT_VALID_HASH, test.VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidHash)
	assert.False(t, createRepository.SaveHaveBeenCalled())
	assert.True(t, hasher.HashHaveBeenCalled())
}

func TestRegister_ItShouldResultAnErrorOnInvalidTags(t *testing.T) {
	result, err := registerSut.Execute(test.VALID_USERNAME, test.VALID_HASH, test.NOT_VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidTags)
	assert.False(t, createRepository.SaveHaveBeenCalled())
	assert.True(t, hasher.HashHaveBeenCalled())
}

func TestRegister_ItShouldResultAnErrorOnInvalidTagsAndUsername(t *testing.T) {
	result, err := registerSut.Execute(test.NOT_VALID_USERNAME, test.VALID_HASH, test.NOT_VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidUsername)
	assert.ErrorIs(t, err, types.ErrInvalidTags)
	assert.False(t, createRepository.SaveHaveBeenCalled())
	assert.True(t, hasher.HashHaveBeenCalled())
}
