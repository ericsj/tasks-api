package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/ericsj/tasks-api/internal/auth"
	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/ericsj/tasks-api/internal/httpapi/httputils"
)

type TaskHandler struct {
	service domain.TaskService
}

func NewTaskHandler(s domain.TaskService) *TaskHandler {
	return &TaskHandler{
		service: s,
	}
}

func (h *TaskHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /tasks", h.list)
	mux.HandleFunc("GET /tasks/{id}", h.get)
	mux.HandleFunc("POST /tasks", h.create)
	mux.HandleFunc("PUT /tasks/{id}", h.update)
	mux.HandleFunc("DELETE /tasks/{id}", h.delete)
}

// ListTasks godoc
// @Summary List tasks
// @Tags  Tasks
// @Produce json
// @Success 200 {object} domain.Task
// @Router /tasks [get]
func (h *TaskHandler) list(w http.ResponseWriter, r *http.Request) {
	decodedCursor, err := httputils.DecodeCursor(r)
	if err != nil {
		writeError(w, err)
		return
	}
	validatedLimit, err := httputils.DecodeAndValidateLimit(r)
	if err != nil {
		writeError(w, err)
		return
	}
	userId, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	tasks, hasMore, err := h.service.List(r.Context(), userId, decodedCursor, validatedLimit)
	if err != nil {
		writeError(w, err)
		return
	}
	var encodedCursor *string
	if hasMore == true {
		lastTaskID := tasks[len(tasks)-1].ID
		encodedCursorVar := httputils.EncodeCursor(lastTaskID)
		encodedCursor = &encodedCursorVar
	}
	responseBody := ListResponseBody{
		Data:       tasks,
		NextCursor: encodedCursor,
	}
	writeJSON(w, http.StatusOK, responseBody)
}

// GetTaskByID godoc
// @Summary Finds a task by ID
// @Tags  Tasks
// @Produce json
// @Param id path int true "Task ID"
// @Success 200 {object} domain.Task
// @Failure 404 {object} ErrorResponse "Task not found"
// @Router /tasks/{id} [get]
func (h *TaskHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	userId, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	task, err := h.service.Get(r.Context(), userId, id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

// CreateTask godoc
// @Summary Updates a task
// @Tags  Tasks
// @Accept json
// @Produce json
// @Param request body domain.CreateTaskInput true "Task data"
// @Success 200 {object} domain.Task
// @Failure 400 {object} ErrorResponse "Invalid request body"
// @Router /tasks/{id} [put]
func (h *TaskHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var input domain.UpdateTaskInput
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	userId, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	updatedTask, err := h.service.Update(r.Context(), userId, id, input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updatedTask)
}

// CreateTask godoc
// @Summary Creates a new task
// @Tags  Tasks
// @Accept json
// @Produce json
// @Param request body domain.CreateTaskInput true "Task data"
// @Success 201 {object} domain.Task
// @Failure 400 {object} ErrorResponse "Invalid request body"
// @Router /tasks [post]
func (h *TaskHandler) create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateTaskInput
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	userId, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	createdTask, err := h.service.Create(r.Context(), userId, input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, createdTask)
}

// DeleteTask godoc
// @Summary Deletes a task
// @Tags  Tasks
// @Param id path int true "Task ID"
// @Success 204
// @Failure 404 {object} ErrorResponse "Task not found"
// @Router /tasks/{id} [delete]
func (h *TaskHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	userId, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if err := h.service.Delete(r.Context(), userId, id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func parseID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return 0, domain.ErrInvalidTaskInput
	}
	return id, nil
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidTaskInput):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid input"})
	case errors.Is(err, domain.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	case errors.Is(err, httputils.ErrInvalidCursor):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid cursor"})
	case errors.Is(err, httputils.InvalidLimitErr):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid limit"})
	case errors.Is(err, httputils.InvalidLimitRangeErr):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid limit range. Limit value should be between 1 and 100 (inclusive)"})
	case errors.Is(err, domain.ErrUserAlreadyExists):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "user already exists"})
	case errors.Is(err, domain.ErrInvalidCredentialsInput):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "make sure email/password are not empty and password length is between 12 and 72 bytes"})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("Body must contain exactly one JSON value")
	}
	return nil
}
