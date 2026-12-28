package repository

import (
	"context"
	"testing"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupUserRepo(t *testing.T) (context.Context, *UserPostgresRepository) {
	t.Helper()
	ctx, _, userRepo := setupRepos(t)
	_, err := userRepo.pool.Exec(ctx, "TRUNCATE TABLE users RESTART IDENTITY CASCADE")
	require.NoError(t, err)
	return ctx, userRepo
}

func TestPostgresUserRepositoryCreateReturnsIdAndEmail(t *testing.T) {
	ctx, userRepo := setupUserRepo(t)

	created, err := userRepo.Create(ctx, "foo@bar.com", "hash")

	require.NoError(t, err)
	assert.Equal(t, &domain.FilteredUserAttributes{Id: 1, Email: "foo@bar.com"}, created)
}

func TestPostgresUserRepositoryGetByEmailReturnsMatchingUser(t *testing.T) {
	ctx, userRepo := setupUserRepo(t)
	_, err := userRepo.Create(ctx, "other@bar.com", "other hash")
	require.NoError(t, err)
	created, err := userRepo.Create(ctx, "foo@bar.com", "hash")
	require.NoError(t, err)

	found, err := userRepo.GetByEmail(ctx, "foo@bar.com")

	require.NoError(t, err)
	assert.Equal(t, &domain.User{Id: created.Id, Email: "foo@bar.com", PasswordHash: "hash"}, found)
}

func TestPostgresUserRepositoryGetByEmailReturnsErrNotFoundWhenEmailDoesNotExist(t *testing.T) {
	ctx, userRepo := setupUserRepo(t)

	found, err := userRepo.GetByEmail(ctx, "missing@bar.com")

	assert.ErrorIs(t, err, domain.ErrNotFound)
	assert.Nil(t, found)
}

func TestPostgresUserRepositoryReturnsErrorWhenQueryFails(t *testing.T) {
	ctx, userRepo := setupUserRepo(t)
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()

	found, err := userRepo.GetByEmail(canceledCtx, "foo@bar.com")
	assert.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, found)

	created, err := userRepo.Create(canceledCtx, "foo@bar.com", "hash")
	assert.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, created)
}
