package clients

import (
	"markitoit-svc-golden/internal/domain/models"
	"markitoit-svc-golden/internal/domain/types"
	"markitoit-svc-golden/internal/test"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const testPostgresDSN = "postgres://postgres:postgres@localhost:5433/service_credentials?sslmode=disable"

func TestPostgresRepositorySave(t *testing.T) {
	repository := newTestRepository(t)
	model := newTestCredential(t)
	t.Cleanup(func() {
		_ = repository.Delete(&model.Id)
	})

	err := repository.Save(model)

	assert.NoError(t, err)
}

func TestPostgresRepositoryUpdate(t *testing.T) {
	repository := newTestRepository(t)
	model := newTestCredential(t)
	t.Cleanup(func() {
		_ = repository.Delete(&model.Id)
	})
	assert.NoError(t, repository.Save(model))

	username, err := types.NewUsername("updated-username@gmail.com")
	assert.NoError(t, err)
	hash, err := types.NewHash(strings.Repeat("u", types.HASH_HOW_MANY_CHARS))
	assert.NoError(t, err)
	tags, err := types.NewTags("updated,tag")
	assert.NoError(t, err)
	model.Username = username
	model.Hash = hash
	model.Tags = tags
	model.UpdatedAt = time.Now()

	err = repository.Update(model)
	result, getErr := repository.Get(&model.Id)

	assert.NoError(t, err)
	assert.NoError(t, getErr)
	assert.Equal(t, model.Username.Value(), result.Username.Value())
	assert.Equal(t, model.Hash.Value(), result.Hash.Value())
	assert.Equal(t, model.Tags.String(), result.Tags.String())
}

func TestPostgresRepositoryGet(t *testing.T) {
	repository := newTestRepository(t)
	model := newTestCredential(t)
	t.Cleanup(func() {
		_ = repository.Delete(&model.Id)
	})
	assert.NoError(t, repository.Save(model))

	result, err := repository.Get(&model.Id)

	assert.NoError(t, err)
	assert.Equal(t, model.Id.Value(), result.Id.Value())
	assert.Equal(t, model.Username.Value(), result.Username.Value())
	assert.Equal(t, model.Hash.Value(), result.Hash.Value())
	assert.Equal(t, model.Tags.String(), result.Tags.String())
}

func TestPostgresRepositoryDelete(t *testing.T) {
	repository := newTestRepository(t)
	model := newTestCredential(t)
	assert.NoError(t, repository.Save(model))

	err := repository.Delete(&model.Id)
	_, getErr := repository.Get(&model.Id)

	assert.NoError(t, err)
	assert.ErrorIs(t, getErr, ErrRecordNotFound)
}

func newTestRepository(t *testing.T) *PostgresRepository {
	t.Helper()

	repository, err := NewPostgresRepository(testPostgresDSN)
	assert.NoError(t, err)

	return repository
}

func newTestCredential(t *testing.T) *models.Credential {
	t.Helper()

	model, errs := models.NewCredential(
		test.VALID_USERNAME,
		test.VALID_HASH,
		test.VALID_TAGS,
	)
	assert.Empty(t, errs)

	return model
}
