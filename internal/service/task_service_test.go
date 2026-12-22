package service

import (
	"context"
	"testing"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockTaskRepository struct {
	mock.Mock
}

func (m *mockTaskRepository) List(ctx context.Context, userId, cursor, limit int) ([]domain.Task, bool, error) {
	args := m.Called(ctx, userId, cursor, limit)
	return args.Get(0).([]domain.Task), args.Bool(1), args.Error(2)
}

func (m *mockTaskRepository) GetById(ctx context.Context, userId, id int) (domain.Task, error) {
	args := m.Called(ctx, userId, id)
	return args.Get(0).(domain.Task), args.Error(1)
}

func (m *mockTaskRepository) Create(ctx context.Context, task domain.Task) (domain.Task, error) {
	args := m.Called(ctx, task)
	return args.Get(0).(domain.Task), args.Error(1)
}

func (m *mockTaskRepository) Update(ctx context.Context, task domain.Task) (domain.Task, error) {
	args := m.Called(ctx, task)
	return args.Get(0).(domain.Task), args.Error(1)
}

func (m *mockTaskRepository) Delete(ctx context.Context, userId, id int) error {
	args := m.Called(ctx, userId, id)
	return args.Error(0)
}

type contextKey string

func setup(t *testing.T) (*TaskService, *mockTaskRepository, context.Context) {
	t.Helper()
	repo := &mockTaskRepository{}
	repo.Test(t)
	t.Cleanup(func() { repo.AssertExpectations(t) })
	ctx := context.WithValue(context.Background(), contextKey("test"), "marker")
	return NewTaskService(repo), repo, ctx
}

func TestCreateTrimsFields(t *testing.T) {
	service, repo, ctx := setup(t)
	expectedSent := domain.Task{
		Title:       "foo",
		Description: "bar",
		UserID:      1,
	}
	stored := expectedSent
	stored.ID = 2
	repo.On("Create", ctx, expectedSent).Return(stored, nil).Once()
	got, err := service.Create(ctx, 1, domain.CreateTaskInput{
		Title:       "  foo ",
		Description: "  bar ",
	})
	require.NoError(t, err)
	assert.Equal(t, stored, got)
}

func TestCreateRejectsEmptyTitle(t *testing.T) {
	service, repo, ctx := setup(t)
	_, err := service.Create(ctx, 1, domain.CreateTaskInput{
		Title:       "",
		Description: "  bar ",
	})
	repo.AssertNumberOfCalls(t, "Create", 0)
	assert.ErrorIs(t, err, domain.ErrInvalidTaskInput)
}

func TestGetRejectsInvalidID(t *testing.T) {
	service, repo, ctx := setup(t)
	_, err := service.Get(ctx, 1, 0)
	repo.AssertNumberOfCalls(t, "GetById", 0)
	assert.ErrorIs(t, err, domain.ErrInvalidTaskInput)
}

func TestGetReturnsFoundTask(t *testing.T) {
	service, repo, ctx := setup(t)
	storedTask := domain.Task{
		Title:       "foo",
		Description: "bar",
		UserID:      1,
		ID:          2,
		Done:        false,
	}
	repo.On("GetById", ctx, 1, 2).Return(storedTask, nil).Once()
	got, err := service.Get(ctx, 1, 2)
	require.NoError(t, err)
	assert.Equal(t, storedTask, got)
}

func TestList(t *testing.T) {
	service, repo, ctx := setup(t)
	userId := 1
	afterId := 2
	limit := 3
	hasMore := true
	tasksMock := []domain.Task{
		{
			Title:       "foo2",
			Description: "bar2",
			UserID:      1,
			ID:          2,
			Done:        true,
		},
	}
	repo.On("List", ctx, userId, afterId, limit).Return(tasksMock, hasMore, nil).Once()
	tasks, hasMoreReturned, err := service.List(ctx, userId, afterId, limit)
	require.NoError(t, err)
	assert.Equal(t, tasks, tasksMock)
	assert.Equal(t, hasMore, hasMoreReturned)
}

func TestUpdateChangesTask(t *testing.T) {
	service, repo, ctx := setup(t)

	storedTask := domain.Task{
		Title:       "foo2",
		Description: "bar2",
		UserID:      1,
		ID:          2,
		Done:        true,
	}
	repo.On("Update", ctx, storedTask).Return(storedTask, nil).Once()
	got, err := service.Update(ctx, 1, 2, domain.UpdateTaskInput{
		Title:       "  foo2 ",
		Description: "  bar2 ",
		Done:        true,
	})
	require.NoError(t, err)
	require.Equal(t, got, storedTask)
}
