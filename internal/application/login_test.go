package application_test

import (
	"markitoit-svc-golden/internal/application"
	"markitoit-svc-golden/internal/test"
	"testing"

	"github.com/stretchr/testify/assert"
)

var loginRepository = test.NewRepositoryStubSpy()
var loginHasher = test.NewHasherStubSpy()
var loginTokener = test.NewTokenerStubSpy()
var loginSut = application.NewLoginUseCase(loginRepository, loginHasher, loginTokener)

func TestLogin_ItShouldCreateAResource(t *testing.T) {
	result, err := loginSut.Execute(test.VALID_USERNAME, test.VALID_HASH)

	assert.NotNil(t, result)
	assert.NoError(t, err)
	assert.True(t, loginTokener.GenerateTokenHaveBeenCalled())
	assert.True(t, loginRepository.GetByUsernameHaveBeenCalled())
	assert.True(t, loginHasher.CheckHashHaveBeenCalled())
}

func TestLogin_ItShouldResultAnErrorOnInvalidUsername(t *testing.T) {
	result, err := loginSut.Execute(test.NOT_VALID_USERNAME, test.VALID_HASH)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, application.ErrUnauthorized)
	assert.False(t, loginTokener.GenerateTokenHaveBeenCalled())
	assert.False(t, loginRepository.GetByUsernameHaveBeenCalled())
	assert.False(t, loginHasher.CheckHashHaveBeenCalled())
}
