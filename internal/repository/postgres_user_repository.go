package repository

import (
	"context"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/ericsj/tasks-api/internal/httpapi"
	"github.com/ericsj/tasks-api/internal/service/service_deps"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserPostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresUserRepository(pool *pgxpool.Pool) (*UserPostgresRepository) {
	return &UserPostgresRepository{
		pool: pool,
	}
}

func(r *UserPostgresRepository) GetByEmail(ctx context.Context, email string)(*domain.User, error) {
	const checkUserExistsQuery = `SELECT id, email, password_hash FROM users
		WHERE email = $1
	`
	var foundUser domain.User
	err := r.pool.QueryRow(ctx, checkUserExistsQuery, email).Scan(
		&foundUser.Id,
		&foundUser.Email,
		&foundUser.PasswordHash,
	)
	if err == pgx.ErrNoRows {
		return nil, httpapi.ErrNotFound
	}
	if err != nil { return  nil, err}
	return &foundUser, nil
}

func (r *UserPostgresRepository) Create(ctx context.Context, email, passwordHash string) (*domain.FilteredUserAttributes, error) {
	const createQuery = `INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, email
	`
	var filteredUserAttributes domain.FilteredUserAttributes
	err := r.pool.QueryRow(ctx, createQuery, email, passwordHash).Scan(
		&filteredUserAttributes.Id,
		&filteredUserAttributes.Email,
	)
	if err != nil {
		return  nil, err
	}
	return &filteredUserAttributes, nil
}

 var _ service_deps.UserRepository = (*UserPostgresRepository)(nil)