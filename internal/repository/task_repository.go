package repository

import (
	"errors"

	"github.com/ericsj/tasks-api/internal/domain"
)

var ErrNotFound = errors.New("task not found")

type TaskRepository interface {
	List() ([]domain.Task, error)
	GetById(id int) (domain.Task, error)
	Create(task domain.Task) (domain.Task, error)
	Update(task domain.Task) (domain.Task, error)
	Delete(id int) error
}
