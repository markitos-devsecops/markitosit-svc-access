package application_test

import (
	"markitoit-svc-golden/internal/application"
	"markitoit-svc-golden/internal/domain/types"
	"markitoit-svc-golden/internal/test"
	"testing"

	"github.com/stretchr/testify/assert"
)

var createRepository = test.NewRepositoryStubSpy()
var createSut = application.NewCreateUseCase(createRepository)

func TestCreate_ItShouldCreateAResource(t *testing.T) {

	result, err := createSut.Execute(test.VALID_USERNAME, test.VALID_HASH, test.VALID_TAGS)

	assert.NotNil(t, result)
	assert.NoError(t, err)
	assert.True(t, createRepository.SaveHaveBeenCalled())
	assert.True(t, types.IsUUIDV4(*result))
}

func TestCreate_ItShouldResultAnErrorOnInvalidUsername(t *testing.T) {
	result, err := createSut.Execute(test.NOT_VALID_USERNAME, test.VALID_HASH, test.VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidUsername)
	assert.False(t, createRepository.SaveHaveBeenCalled())

}

func TestCreate_ItShouldResultAnErrorOnInvalidHash(t *testing.T) {
	result, err := createSut.Execute(test.VALID_USERNAME, test.NOT_VALID_HASH, test.VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidHash)
	assert.False(t, createRepository.SaveHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidTags(t *testing.T) {
	result, err := createSut.Execute(test.VALID_USERNAME, test.VALID_HASH, test.NOT_VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidTags)
	assert.False(t, createRepository.SaveHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidTagsAndUsername(t *testing.T) {
	result, err := createSut.Execute(test.NOT_VALID_USERNAME, test.VALID_HASH, test.NOT_VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidUsername)
	assert.ErrorIs(t, err, types.ErrInvalidTags)
	assert.False(t, createRepository.SaveHaveBeenCalled())
}
