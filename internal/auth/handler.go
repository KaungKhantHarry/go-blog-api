package auth

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/KaungKhantHarry/go-blog-api/internal/user"
)

// SignupRequest is the JSON body for POST /auth/signup.
type SignupRequest struct {
	Email    string `json:"email" example:"ann@example.com"`
	Password string `json:"password" example:"correct-horse"`
	Name     string `json:"name" example:"Ann"`
}

// UserResponse is the user sent back to the client. It never includes
// the password or its hash.
type UserResponse struct {
	ID        int64     `json:"id" example:"1"`
	Email     string    `json:"email" example:"ann@example.com"`
	Name      string    `json:"name" example:"Ann"`
	CreatedAt time.Time `json:"created_at"`
}

// ErrorResponse is the JSON body for any error.
type ErrorResponse struct {
	Error string `json:"error" example:"email already taken"`
}

// Handler serves the auth endpoints.
type Handler struct {
	service *Service
}

// NewHandler returns a Handler that uses service.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Signup creates a new user.
//
// @Summary  Sign up
// @Tags     auth
// @Accept   json
// @Produce  json
// @Param    body body     SignupRequest true "New user"
// @Success  201  {object} UserResponse
// @Failure  400  {object} ErrorResponse "Bad JSON, email, password or name"
// @Failure  409  {object} ErrorResponse "Email already taken"
// @Failure  500  {object} ErrorResponse
// @Router   /auth/signup [post]
func (h *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB is plenty

	var req SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	u, err := h.service.Signup(r.Context(), req.Email, req.Password, req.Name)
	switch {
	case err == nil:
		writeJSON(w, http.StatusCreated, UserResponse{
			ID:        u.ID,
			Email:     u.Email,
			Name:      u.Name,
			CreatedAt: u.CreatedAt,
		})
	case errors.Is(err, ErrInvalidEmail),
		errors.Is(err, ErrInvalidPassword),
		errors.Is(err, ErrInvalidName):
		writeError(w, http.StatusBadRequest, publicMessage(err))
	case errors.Is(err, user.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email already taken")
	default:
		log.Printf("signup: %v", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

// publicMessage drops the "auth: " prefix from a validation error.
func publicMessage(err error) string {
	switch {
	case errors.Is(err, ErrInvalidEmail):
		return "invalid email"
	case errors.Is(err, ErrInvalidPassword):
		return "password must be 8 to 72 bytes"
	case errors.Is(err, ErrInvalidName):
		return "name is required"
	}
	return "bad request"
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}
