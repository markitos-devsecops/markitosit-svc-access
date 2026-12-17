package application_test

import (
	"markitoit-svc-golden/internal/application"
	"markitoit-svc-golden/internal/domain/types"
	"markitoit-svc-golden/internal/test"
	"testing"

	"github.com/stretchr/testify/assert"
)

var deleteRepository = test.NewRepositoryStubSpy()
var deleteSut = application.NewDeleteUseCase(deleteRepository)

func TestDelete_ItShouldResultAResource(t *testing.T) {
	err := deleteSut.Execute(test.VALID_ID)

	assert.NoError(t, err)
	assert.True(t, deleteRepository.DeleteHaveBeenCalled())
}

func TestDelete_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	err := deleteSut.Execute(test.NOT_VALID_ID)

	assert.ErrorIs(t, err, types.ErrInvalidId)
	assert.False(t, deleteRepository.DeleteHaveBeenCalled())
}
