package repository

import (
	"context"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/ericsj/tasks-api/internal/service/service_protocols"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	// "golang.org/x/crypto/bcrypt"
)

type UserPostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresUserRepository(pool *pgxpool.Pool) (*UserPostgresRepository) {
	return &UserPostgresRepository{
		pool: pool,
	}
}

func(r *UserPostgresRepository) GetByEmail(ctx context.Context, email, password string)(*domain.User, error) {
	const checkUserExistsQuery = `SELECT (id, email, passwordHash) FROM users
		WHERE email = $1
	`
	var foundUser domain.User
	err := r.pool.QueryRow(ctx, checkUserExistsQuery, email).Scan(
		&foundUser.Id,
		&foundUser.Email,
		&foundUser.PasswordHash,
	)
	if err == pgx.ErrNoRows {
		return nil, service_protocols.ErrUserAlreadyExists
	}
	if err != nil { return  nil, err}
	return &foundUser, nil
}

func (r *UserPostgresRepository) Create(ctx context.Context, email, passwordHash string) error {
	const createQuery = `INSERT INTO users (email, passwordHash)
		VALUES ($1, $2)
		RETURNING email
	`
	_,err := r.pool.Exec(ctx, createQuery, email, passwordHash)
	if err != nil {
		return  err
	}
	return nil
}

 var _ service_protocols.UserRepository = (*UserPostgresRepository)(nil)