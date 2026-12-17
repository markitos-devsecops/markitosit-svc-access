package application_test

import (
	"markitoit-svc-golden/internal/application"
	"markitoit-svc-golden/internal/domain/types"
	"markitoit-svc-golden/internal/test"
	"testing"

	"github.com/stretchr/testify/assert"
)

var updateRepository = test.NewRepositoryStubSpy()
var updateSut = application.NewUpdateUseCase(updateRepository)

func TestUpdate_ItShouldUpdateAResource(t *testing.T) {
	err := updateSut.Execute(test.VALID_ID, test.VALID_USERNAME, test.VALID_HASH, test.VALID_TAGS)

	assert.NoError(t, err)
	assert.True(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidUsername(t *testing.T) {
	err := updateSut.Execute(test.VALID_ID, test.NOT_VALID_USERNAME, test.VALID_HASH, test.VALID_TAGS)

	assert.ErrorIs(t, err, types.ErrInvalidUsername)
	assert.False(t, updateRepository.UpdateHaveBeenCalled())

}

func TestUpdate_ItShouldResultAnErrorOnInvalidHash(t *testing.T) {
	err := updateSut.Execute(test.VALID_ID, test.VALID_USERNAME, test.NOT_VALID_HASH, test.VALID_TAGS)

	assert.ErrorIs(t, err, types.ErrInvalidHash)
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidTags(t *testing.T) {
	err := updateSut.Execute(test.VALID_ID, test.VALID_USERNAME, test.VALID_HASH, test.NOT_VALID_TAGS)

	assert.ErrorIs(t, err, types.ErrInvalidTags)
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidTagsAndUsername(t *testing.T) {
	err := updateSut.Execute(test.VALID_ID, test.NOT_VALID_USERNAME, test.VALID_HASH, test.NOT_VALID_TAGS)

	assert.ErrorIs(t, err, types.ErrInvalidUsername)
	assert.ErrorIs(t, err, types.ErrInvalidTags)
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}
