package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/ericsj/tasks-api/internal/auth"
	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/ericsj/tasks-api/internal/httpapi/httputils"
	"github.com/stretchr/testify/mock"
)

type mockTaskService struct {
	mock.Mock
}

var _ domain.TaskService = (*mockTaskService)(nil)

func (m *mockTaskService) Create(ctx context.Context, userId int, input domain.CreateTaskInput) (domain.Task, error) {
	mockedReturn := m.Called(ctx, userId, input)
	return mockedReturn.Get(0).(domain.Task), mockedReturn.Error(1)
}

func (m *mockTaskService) Get(ctx context.Context, userId, id int) (domain.Task, error) {
	mockedReturn := m.Called(ctx, userId, id)
	return mockedReturn.Get(0).(domain.Task), mockedReturn.Error(1)
}

func (m *mockTaskService) List(ctx context.Context, userId, cursor, limit int) ([]domain.Task, bool, error) {
	mockedReturn := m.Called(ctx, userId, cursor, limit)
	return mockedReturn.Get(0).([]domain.Task), mockedReturn.Bool(1), mockedReturn.Error(2)
}

func (m *mockTaskService) Update(ctx context.Context, userId, id int, input domain.UpdateTaskInput) (domain.Task, error) {
	mockedReturn := m.Called(ctx, userId, id, input)
	return mockedReturn.Get(0).(domain.Task), mockedReturn.Error(1)
}

func (m *mockTaskService) Delete(ctx context.Context, userId, id int) error {
	mockedReturn := m.Called(ctx, userId, id)
	return mockedReturn.Error(0)
}

func newMockTaskService(t *testing.T) *mockTaskService {
	t.Helper()
	svc := &mockTaskService{}
	svc.Test(t)
	t.Cleanup(func() { svc.AssertExpectations(t) })
	return svc
}

func createAndRegisterHandler(m *mockTaskService) http.Handler {
	handler := NewTaskHandler(m)
	mux := http.NewServeMux()
	handler.Register(mux)
	return mux
}

func getFakeTask(fakeUserId int) *domain.Task {
	return &domain.Task{
		ID:     1,
		Title:  "foo",
		UserID: fakeUserId,
	}
}

func TestHandlerGetByIdSuccess(t *testing.T) {
	fakeUserId := 2
	svc := newMockTaskService(t)
	handler := createAndRegisterHandler(svc)
	fakeTask := *getFakeTask(fakeUserId)
	req := httptest.NewRequest(
		http.MethodGet,
		fmt.Sprintf("/tasks/%d", fakeTask.ID),
		nil,
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	svc.On("Get", ctx, fakeUserId, fakeTask.ID).Return(fakeTask, nil).Once()
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusOK {
		t.Fatalf("status = %d; want 200", responseWritter.Code)
	}
	var got domain.Task
	if err := json.NewDecoder(responseWritter.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.ID != fakeTask.ID || got.Title != fakeTask.Title {
		t.Fatalf("Body %#v", got)
	}
}

func TestHandlerGetByIdNotFound(t *testing.T) {
	fakeUserId := 2
	nonExistentTaskId := 89
	svc := newMockTaskService(t)
	handler := createAndRegisterHandler(svc)
	req := httptest.NewRequest(
		http.MethodGet,
		fmt.Sprintf("/tasks/%d", nonExistentTaskId),
		nil,
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	svc.On("Get", ctx, fakeUserId, nonExistentTaskId).Return(domain.Task{}, domain.ErrNotFound).Once()
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusNotFound {
		t.Fatalf("status = %d; want 404", responseWritter.Code)
	}
}

func TestHandlerList(t *testing.T) {
	fakeUserId := 2
	svc := newMockTaskService(t)
	handler := createAndRegisterHandler(svc)
	expectedCursor := 10
	expectedLimit := 2
	query := url.Values{}
	query.Set("cursor", httputils.EncodeCursor(expectedCursor))
	query.Set("limit", strconv.Itoa(expectedLimit))
	req := httptest.NewRequest(
		http.MethodGet,
		"/tasks?"+query.Encode(),
		nil,
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	svc.On("List", ctx, fakeUserId, expectedCursor, expectedLimit).
		Return([]domain.Task{
			{ID: 11, Title: "foo", UserID: fakeUserId},
			{ID: 12, Title: "foo", UserID: fakeUserId},
		}, false, nil).Once()
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusOK {
		t.Fatalf("status = %d; want 200", responseWritter.Code)
	}
	var got ListResponseBody
	if err := json.NewDecoder(responseWritter.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Data) != 2 {
		t.Fatalf("Expected lenght of response to match number of tasks. Body: %#v", got)
	}
}

func TestHandlerCreateSuccess(t *testing.T) {
	fakeUserId := 2
	svc := newMockTaskService(t)
	handler := createAndRegisterHandler(svc)
	fakeTaskTitle := "new task"
	fakeTask := *getFakeTask(fakeUserId)
	fakeTask.Title = fakeTaskTitle
	createTaskInput := domain.CreateTaskInput{
		Title: fakeTaskTitle,
	}
	req := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		strings.NewReader((fmt.Sprintf(`{"Title": "%s"}`, fakeTaskTitle))),
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	svc.On("Create", ctx, fakeUserId, createTaskInput).Return(fakeTask, nil).Once()
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusCreated {
		t.Fatalf("status = %d; want 201", responseWritter.Code)
	}
	if responseWritter.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("Expected content-type header to be application/json. Returned Content-Type: %v", responseWritter.Header().Get("Content-Type"))
	}
	var got domain.Task
	if err := json.NewDecoder(responseWritter.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.ID != fakeTask.ID || got.Title != fakeTaskTitle {
		t.Fatalf("Properties of the returned object are not matching the request object. Returned object: %#v", got)
	}
}

func TestHandlerCreateInvalidJson(t *testing.T) {
	fakeUserId := 1
	svc := newMockTaskService(t)
	handler := createAndRegisterHandler(svc)
	req := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		strings.NewReader((`{"Title": "new task}`)),
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusBadRequest {
		t.Fatalf("status = %d; want 400", responseWritter.Code)
	}
}

func TestHandlerUpdateSuccess(t *testing.T) {
	fakeUserId := 22
	svc := newMockTaskService(t)
	handler := createAndRegisterHandler(svc)
	fakeTask := *getFakeTask(fakeUserId)
	fakeTaskTitle := "new task 2"
	updateTaskInput := domain.UpdateTaskInput{
		Title: fakeTaskTitle,
	}
	updateTaskInputJson, err := json.Marshal(updateTaskInput)
	if err != nil {
		t.Fatalf("falha ao serializar input: %v", err)
	}
	req := httptest.NewRequest(
		http.MethodPut,
		fmt.Sprintf("/tasks/%d", fakeTask.ID),
		bytes.NewReader(updateTaskInputJson),
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	svc.On("Update", ctx, fakeUserId, fakeTask.ID, updateTaskInput).Return(fakeTask, nil).Once()
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusOK {
		t.Fatalf("status = %d; want 200", responseWritter.Code)
	}
	if responseWritter.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("Expected content-type header to be application/json. Returned Content-Type: %v", responseWritter.Header().Get("Content-Type"))
	}
	var got domain.Task
	if err := json.NewDecoder(responseWritter.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.ID != fakeTask.ID || got.Title != fakeTask.Title {
		t.Fatalf("Properties of the returned object are not matching the request object. Returned object: %#v", got)
	}
}

func TestHandlerUpdateInvalidJson(t *testing.T) {
	fakeUserId := 1
	svc := newMockTaskService(t)
	handler := createAndRegisterHandler(svc)
	req := httptest.NewRequest(
		http.MethodPut,
		"/tasks/1",
		strings.NewReader((`{"Title": "new task}`)),
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusBadRequest {
		t.Fatalf("status = %d; want 400", responseWritter.Code)
	}
}

func TestHandlerDeleteSuccess(t *testing.T) {
	fakeUserId := 23
	fakeTaskId := 1
	svc := newMockTaskService(t)
	handler := createAndRegisterHandler(svc)
	req := httptest.NewRequest(
		http.MethodDelete,
		fmt.Sprintf("/tasks/%d", fakeTaskId),
		nil,
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	svc.On("Delete", ctx, fakeUserId, fakeTaskId).Return(nil).Once()
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusNoContent {
		t.Fatalf("status = %d; want 204", responseWritter.Code)
	}
}

func TestHandlerDeleteNotFound(t *testing.T) {
	fakeUserId := 1
	nonExistentTaskId := 23
	svc := newMockTaskService(t)
	handler := createAndRegisterHandler(svc)
	req := httptest.NewRequest(
		http.MethodDelete,
		fmt.Sprintf("/tasks/%d", nonExistentTaskId),
		nil,
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	svc.On("Delete", ctx, fakeUserId, nonExistentTaskId).Return(domain.ErrNotFound).Once()
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusNotFound {
		t.Fatalf("status = %d; want 404", responseWritter.Code)
	}
}
