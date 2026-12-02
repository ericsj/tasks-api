package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/ericsj/tasks-api/internal/auth"
	"github.com/ericsj/tasks-api/internal/domain"
)

type fakeTaskService struct {
    tasks map[int]domain.Task
    nextID int
}

func newFakeTaskService(t map[int]domain.Task) *fakeTaskService {
	return &fakeTaskService{
		tasks: t,
	}
}

func createAndRegisterHandler(s *fakeTaskService) http.Handler {
	handler := NewTaskHandler(s)
	mux := http.NewServeMux()
	handler.Register(mux)
	return mux

}

func (s *fakeTaskService) Create(_ context.Context, userId int, input domain.CreateTaskInput) (domain.Task, error) {
	task := domain.Task{
		Title: input.Title,
		Description: input.Description,
	}
	task.ID = s.nextID
	s.nextID++
	s.tasks[task.ID] = task
	return task, nil
}

func (s *fakeTaskService) Get(_ context.Context, userId, id int) (domain.Task, error) {
	task, ok := s.tasks[id]
	if !ok {
		return domain.Task{}, domain.ErrNotFound
	}
	return task, nil}

func (s *fakeTaskService) List(_ context.Context, userId, cursor, limit int) ([]domain.Task, bool, error) {
	result := make([]domain.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		result = append(result, task)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result, false, nil
}

func (s *fakeTaskService) Update(_ context.Context, userId, id int, input domain.UpdateTaskInput) (domain.Task, error) {
	if _, ok := s.tasks[id]; !ok {
		return domain.Task{}, domain.ErrNotFound
	}
	task := domain.Task{
		ID: id,
		Title: input.Title,
		Description: input.Description,
	}
	s.tasks[id] = task
	return task, nil
}

func (s *fakeTaskService) Delete(_ context.Context, userId, id int) error {
	if _, ok := s.tasks[id]; !ok {
		return domain.ErrNotFound
	}
	delete(s.tasks, id)
	return nil
}

func TestHandlerGetByIdSuccess(t *testing.T) {
	fakeUserId := 1
	svc := newFakeTaskService(
		map[int]domain.Task {
			1:{
			ID: 1,
			Title: "foo",
			UserID: fakeUserId,
			},
		},
	)
	handler := createAndRegisterHandler(svc)
	req := httptest.NewRequest(
		http.MethodGet,
		"/tasks/1",
		nil,
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusOK {
		t.Fatalf("status = %d; want 200", responseWritter.Code)
	}
	var got domain.Task
	if err := json.NewDecoder(responseWritter.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.ID != 1 || got.Title != "foo" {
		t.Fatalf("Body %#v", got)
	}
}

func TestHandlerGetByIdNotFound(t *testing.T) {
	fakeUserId := 1
	svc := newFakeTaskService(
		map[int]domain.Task {
		},
	)
	handler := createAndRegisterHandler(svc)
	req := httptest.NewRequest(
		http.MethodGet,
		"/tasks/3",
		nil,
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusNotFound {
		t.Fatalf("status = %d; want 404", responseWritter.Code)
	}
}

func TestHandlerList(t *testing.T) {
	fakeUserId := 1
	svc := newFakeTaskService(
		map[int]domain.Task {
			1:{
			ID: 1,
			Title: "foo",
			UserID: fakeUserId,
			},
			2:{
			ID: 2,
			Title: "foo",
			UserID: fakeUserId,
			},
		},
	)
	handler := createAndRegisterHandler(svc)
	req := httptest.NewRequest(
		http.MethodGet,
		"/tasks",
		nil,
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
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
}}

func TestHandlerCreateSuccess(t *testing.T) {
	fakeUserId := 1
	svc := newFakeTaskService(
		map[int]domain.Task {
			1:{
			ID: 1,
			Title: "foo",
			UserID: fakeUserId,
			},
		},
	)
	handler := createAndRegisterHandler(svc)
	req := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		strings.NewReader((`{"Title": "new task"}`)),
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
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
	if got.ID != 0 || got.Title != "new task" {
		t.Fatalf("Properties of the returned object are not matching the request object. Returned object: %#v", got)
	}
}

func TestHandlerCreateInvalidJson(t *testing.T) {
	fakeUserId := 1
	svc := newFakeTaskService(
		map[int]domain.Task {
			1:{
			ID: 1,
			Title: "foo",
			UserID: 1,
			},
		},
	)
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
	fakeUserId := 1
	svc := newFakeTaskService(
		map[int]domain.Task {
			1:{
			ID: 1,
			Title: "foo",
			UserID: fakeUserId,
			},
		},
	)
	handler := createAndRegisterHandler(svc)
	req := httptest.NewRequest(
		http.MethodPut,
		"/tasks/1",
		strings.NewReader((`{"Title": "new task 2"}`)),
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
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
	if got.ID != 1 || got.Title != "new task 2" {
		t.Fatalf("Properties of the returned object are not matching the request object. Returned object: %#v", got)
	}
}

func TestHandlerUpdateInvalidJson(t *testing.T) {
	fakeUserId := 1
	svc := newFakeTaskService(
		map[int]domain.Task {
			1:{
			ID: 1,
			Title: "foo",
			UserID: fakeUserId,
			},
		},
	)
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
	fakeUserId := 1
	svc := newFakeTaskService(
		map[int]domain.Task {
			1:{
			ID: 1,
			Title: "foo",
			UserID: fakeUserId,
			},
		},
	)
	handler := createAndRegisterHandler(svc)
	req := httptest.NewRequest(
		http.MethodDelete,
		"/tasks/1",
		nil,
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusNoContent {
		t.Fatalf("status = %d; want 204", responseWritter.Code)
	}
}

func TestHandlerDeleteNotFound(t *testing.T) {
	fakeUserId := 1
	svc := newFakeTaskService(
		map[int]domain.Task {
			1:{
			ID: 1,
			Title: "foo",
			UserID: fakeUserId,
			},
		},
	)
	handler := createAndRegisterHandler(svc)
	req := httptest.NewRequest(
		http.MethodDelete,
		"/tasks/2",
		nil,
	)
	responseWritter := httptest.NewRecorder()
	ctx := auth.ContextWithUserId(req.Context(), fakeUserId)
	handler.ServeHTTP(responseWritter, req.WithContext(ctx))
	if responseWritter.Code != http.StatusNotFound {
		t.Fatalf("status = %d; want 404", responseWritter.Code)
	}
}