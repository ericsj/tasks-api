package httpapi

import (
	"net/http"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/ericsj/tasks-api/internal/httpapi/httpapi_deps"
)

type AuthHandler struct {
	service httpapi_deps.AuthService
} 

func NewAuthHandler(authService httpapi_deps.AuthService)*AuthHandler {
	return &AuthHandler{
		service: authService,
	}
}

func(h *AuthHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /register", h.register)
	mux.HandleFunc("POST /login", h.login)
}

// Register godoc
// @Summary Registers a new user
// @Tags  Auth
// @Accept json
// @Produce json
// @Param request body domain.RegisterInput true "User data"
// @Success 201
// @Failure 400 {object} ErrorResponse "Invalid request body"
// @Router /register [post]
func (h *AuthHandler) register(w http.ResponseWriter, r *http.Request) {
	var input domain.RegisterInput
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	user, err := h.service.Register(r.Context(), input.Email, input.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w,http.StatusCreated,user)
}

// Login godoc
// @Summary Login
// @Tags  Auth
// @Accept json
// @Produce json
// @Param request body domain.LoginInput true "Login credentials"
// @Success 200
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 400 {object} ErrorResponse "Invalid request body"
// @Router /login [post]
func (h *AuthHandler) login(w http.ResponseWriter, r *http.Request) {
	var input domain.RegisterInput
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	resp, err := h.service.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w,http.StatusOK,resp)
}

