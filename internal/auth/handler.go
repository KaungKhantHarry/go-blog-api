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

// LoginRequest is the JSON body for POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email" example:"ann@example.com"`
	Password string `json:"password" example:"correct-horse"`
}

// LoginResponse holds the token to send as "Authorization: Bearer <token>".
type LoginResponse struct {
	Token     string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	TokenType string `json:"token_type" example:"Bearer"`
	ExpiresIn int    `json:"expires_in" example:"86400"` // seconds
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
		writeJSON(w, http.StatusCreated, toUserResponse(u))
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

// Login checks the email and password and returns a JWT.
//
// @Summary  Log in
// @Tags     auth
// @Accept   json
// @Produce  json
// @Param    body body     LoginRequest true "Email and password"
// @Success  200  {object} LoginResponse
// @Failure  400  {object} ErrorResponse "Bad JSON or missing fields"
// @Failure  401  {object} ErrorResponse "Wrong email or password"
// @Failure  500  {object} ErrorResponse
// @Router   /auth/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email and password are required")
		return
	}

	token, err := h.service.Login(r.Context(), req.Email, req.Password)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, LoginResponse{
			Token:     token,
			TokenType: "Bearer",
			ExpiresIn: int(h.service.TokenTTL().Seconds()),
		})
	case errors.Is(err, ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid email or password")
	default:
		log.Printf("login: %v", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

// Me returns the logged-in user. It must run behind RequireAuth.
//
// @Summary   Current user
// @Tags      auth
// @Produce   json
// @Security  BearerAuth
// @Success   200 {object} UserResponse
// @Failure   401 {object} ErrorResponse "Missing, bad or expired token"
// @Failure   500 {object} ErrorResponse
// @Router    /auth/me [get]
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	id, ok := UserIDFromContext(r.Context())
	if !ok {
		// Only happens if the route was registered without RequireAuth.
		log.Print("me: no user id in context")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	u, err := h.service.CurrentUser(r.Context(), id)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, toUserResponse(u))
	case errors.Is(err, user.ErrNotFound):
		// Valid token, but the account no longer exists.
		unauthorized(w, "user no longer exists")
	default:
		log.Printf("me: %v", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func toUserResponse(u user.User) UserResponse {
	return UserResponse{ID: u.ID, Email: u.Email, Name: u.Name, CreatedAt: u.CreatedAt}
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
