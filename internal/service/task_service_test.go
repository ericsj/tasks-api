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

func setup(t *testing.T) (*TaskService, *mockTaskRepository, context.Context, domain.Task) {
	t.Helper()
	repo := &mockTaskRepository{}
	repo.Test(t)
	t.Cleanup(func() { repo.AssertExpectations(t) })
	ctx := context.WithValue(context.Background(), contextKey("test"), "marker")
	taskMock := domain.Task{
		Title:       "foo",
		Description: "bar",
		UserID:      1,
		ID:          2,
		Done:        false,
	}
	return NewTaskService(repo), repo, ctx, taskMock
}

func TestCreateTrimsFields(t *testing.T) {
	service, repo, ctx, expectedSent := setup(t)
	createInput := domain.Task{
		Title:       expectedSent.Title,
		Description: expectedSent.Description,
		UserID:      expectedSent.UserID,
	}
	repo.On("Create", ctx, createInput).Return(expectedSent, nil).Once()
	got, err := service.Create(ctx, expectedSent.UserID, domain.CreateTaskInput{
		Title:       "  foo ",
		Description: "  bar ",
	})
	require.NoError(t, err)
	assert.Equal(t, expectedSent, got)
}

func TestCreateRejectsEmptyTitle(t *testing.T) {
	service, repo, ctx, _ := setup(t)
	_, err := service.Create(ctx, 1, domain.CreateTaskInput{
		Title:       "",
		Description: "  bar ",
	})
	repo.AssertNumberOfCalls(t, "Create", 0)
	assert.ErrorIs(t, err, domain.ErrInvalidTaskInput)
}

func TestGetRejectsInvalidID(t *testing.T) {
	service, repo, ctx, _ := setup(t)
	_, err := service.Get(ctx, 1, 0)
	repo.AssertNumberOfCalls(t, "GetById", 0)
	assert.ErrorIs(t, err, domain.ErrInvalidTaskInput)
}

func TestGetReturnsFoundTask(t *testing.T) {
	service, repo, ctx, storedTask := setup(t)
	repo.On("GetById", ctx, 1, 2).Return(storedTask, nil).Once()
	got, err := service.Get(ctx, 1, 2)
	require.NoError(t, err)
	assert.Equal(t, storedTask, got)
}

func TestList(t *testing.T) {
	service, repo, ctx, taskMock := setup(t)
	userId := taskMock.UserID
	afterId := 2
	limit := 3
	hasMore := true
	tasksMock := []domain.Task{taskMock}
	repo.On("List", ctx, userId, afterId, limit).Return(tasksMock, hasMore, nil).Once()
	tasks, hasMoreReturned, err := service.List(ctx, userId, afterId, limit)
	require.NoError(t, err)
	assert.Equal(t, tasks, tasksMock)
	assert.Equal(t, hasMore, hasMoreReturned)
}

func TestUpdateTrimsFields(t *testing.T) {
	service, repo, ctx, storedTask := setup(t)
	repo.On("Update", ctx, storedTask).Return(storedTask, nil).Once()
	got, err := service.Update(ctx, storedTask.UserID, storedTask.ID, domain.UpdateTaskInput{
		Title:       "  foo ",
		Description: " bar ",
		Done:        storedTask.Done,
	})
	require.NoError(t, err)
	require.Equal(t, got.Title, storedTask.Title)
}

func TestUpdateReturnsErrorWithInvalidFields(t *testing.T) {
	testCases := []struct {
		name  string
		title string
		id    int
	}{
		{
			name:  "Empty title",
			title: "",
			id:    1,
		},
		{
			name:  "Id below accepted ID range",
			title: "foo",
			id:    0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			service, repo, ctx, _ := setup(t)
			userIdMock := 1
			repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
			got, err := service.Update(ctx, userIdMock, tc.id, domain.UpdateTaskInput{
				Title: tc.title,
			})
			assert.Equal(t, domain.Task{}, got)
			assert.ErrorIs(t, err, domain.ErrInvalidTaskInput)
		})
	}
}

func TestUpdateReturnsChangedTask(t *testing.T) {
	service, repo, ctx, storedTask := setup(t)
	repo.On("Update", ctx, storedTask).Return(storedTask, nil).Once()
	got, err := service.Update(ctx, storedTask.UserID, storedTask.ID, domain.UpdateTaskInput{
		Title:       storedTask.Title,
		Description: storedTask.Description,
		Done:        storedTask.Done,
	})
	require.NoError(t, err)
	require.Equal(t, got, storedTask)
}

func TestDeleteReturnsErrorWithInvalidId(t *testing.T) {
	service, repo, ctx, _ := setup(t)
	userIdMock := 1
	invalidIdMock := 0
	repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	err := service.Delete(ctx, userIdMock, invalidIdMock)
	assert.ErrorIs(t, err, domain.ErrInvalidTaskInput)
}

func TestDeleteCallsRepoCorrectly(t *testing.T) {
	service, repo, ctx, storedTask := setup(t)
	repo.On("Delete", ctx, storedTask.UserID, storedTask.ID).Return(nil).Once()
	err := service.Delete(ctx, storedTask.UserID, storedTask.ID)
	require.NoError(t, err)
}
