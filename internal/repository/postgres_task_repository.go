package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/ericsj/tasks-api/internal/service/service_deps"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresTaskRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresTaskRepository(pool *pgxpool.Pool) *PostgresTaskRepository {
	return &PostgresTaskRepository{
		pool: pool,
	}
}

func (r *PostgresTaskRepository) List(ctx context.Context, userId, afterId, limit int) ([]domain.Task, bool, error) {
	const query = `
		SELECT id, title, description, done
		FROM tasks
		WHERE user_id = $1 AND id > $2
		ORDER BY id
		LIMIT $3
	`
	rows, err := r.pool.Query(ctx, query, userId, afterId, limit + 1)
	if err != nil {
		return nil, false, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()
	tasks := make([]domain.Task, 0)
	for rows.Next() {
		var task domain.Task
		if err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Done,
		); err != nil {
			return nil, false, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks,task)
	}
	if err := rows.Err(); err != nil {
		return nil, false, fmt.Errorf("iterate tasks: %w",  err)
	}
	hasMore := len(tasks) > limit
	if hasMore { tasks = tasks[:limit] }
	return tasks, hasMore, nil
}

func (r *PostgresTaskRepository) GetById(ctx context.Context, userId, id int) (domain.Task, error) {
	const query = `
		SELECT id, title, description, done
		FROM tasks
		WHERE user_id = $1 AND id = $2
	`
	var task domain.Task
	err := r.pool.QueryRow(ctx, query, userId, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Done,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("get task %d: %w", id, err)
	}
	return task, nil
}

func (r *PostgresTaskRepository) Create(ctx context.Context, task domain.Task) (domain.Task, error) {
	const query = `
		INSERT INTO tasks (title, description, done, user_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, title, description, done
	`	
	var created domain.Task
	err := r.pool.QueryRow(
		ctx, query,
		task.Title,
		task.Description,
		task.Done,
		task.UserID,
	).Scan(
		&created.ID,
		&created.Title,
		&created.Description,
		&created.Done,
	)
	if err != nil {
		return domain.Task{}, fmt.Errorf("Create task: %w", err)
	}
	return created, nil
}

func (r *PostgresTaskRepository) Update(ctx context.Context, task domain.Task) (domain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1, description = $2, done = $3
		WHERE user_id = $4 AND id = $5
		RETURNING id, title, description, done
	`	
	var updated domain.Task
	err := r.pool.QueryRow(
		ctx, query,
		task.Title,
		task.Description,
		task.Done,
		task.UserID,
		task.ID,
	).Scan(
		&updated.ID,
		&updated.Title,
		&updated.Description,
		&updated.Done,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("Update task: %d, %w", task.ID, err)
	}
	return updated, nil
}


func (r *PostgresTaskRepository) Delete(ctx context.Context, userId, id int) (error) {
	const query = `
		DELETE FROM tasks
		WHERE user_id = $1 AND id = $2
		RETURNING id, title, description, done
	`	
	var deleted domain.Task
	err := r.pool.QueryRow(ctx, query, userId, id).Scan(
		&deleted.ID,
		&deleted.Title,
		&deleted.Description,
		&deleted.Done,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("Update task: %d, %w", id, err)
	}
	return nil
}

var _ service_deps.TaskRepository = (*PostgresTaskRepository)(nil)