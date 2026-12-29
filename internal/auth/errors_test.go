package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"

	"github.com/KaungKhantHarry/go-blog-api/internal/httpx"
	"github.com/KaungKhantHarry/go-blog-api/internal/user"
)

// brokenRepo fails every call, like a database that went away.
type brokenRepo struct{}

var errDBDown = errors.New("connection refused")

func (brokenRepo) Create(context.Context, *user.User) error { return errDBDown }
func (brokenRepo) GetByEmail(context.Context, string) (user.User, error) {
	return user.User{}, errDBDown
}
func (brokenRepo) GetByID(context.Context, int64) (user.User, error) {
	return user.User{}, errDBDown
}

// A database failure must give 500 with a generic message: no internal details.
func TestHandlers_DatabaseErrorGives500(t *testing.T) {
	tokens := newTestTokens()
	h := NewHandler(NewService(brokenRepo{}, tokens))
	token, _ := tokens.Issue(1)

	tests := []struct {
		name  string
		serve func(*httptest.ResponseRecorder)
	}{
		{"signup", func(rec *httptest.ResponseRecorder) {
			body := `{"email":"ann@example.com","password":"password123","name":"Ann"}`
			h.Signup(rec, httptest.NewRequest(http.MethodPost, "/auth/signup", strings.NewReader(body)))
		}},
		{"login", func(rec *httptest.ResponseRecorder) {
			body := `{"email":"ann@example.com","password":"password123"}`
			h.Login(rec, httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(body)))
		}},
		{"me", func(rec *httptest.ResponseRecorder) {
			req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			RequireAuth(tokens)(http.HandlerFunc(h.Me)).ServeHTTP(rec, req)
		}},
		{"me without RequireAuth", func(rec *httptest.ResponseRecorder) {
			// A wiring mistake: route registered without the middleware.
			h.Me(rec, httptest.NewRequest(http.MethodGet, "/auth/me", nil))
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tt.serve(rec)

			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want 500 (body: %s)", rec.Code, rec.Body.String())
			}
			assertErrorBody(t, rec, "internal server error")
		})
	}
}

// Every error from the auth handlers uses the one shape {"error": "..."}.
func TestHandlers_ErrorShape(t *testing.T) {
	h, _ := newTestHandler(t)

	rec := postSignup(h, `{"email":"taken@example.com","password":"password123","name":"Ann"}`)
	assertErrorBody(t, rec, "email already taken")

	rec = postSignup(h, `{"email":"bad","password":"password123","name":"Ann"}`)
	assertErrorBody(t, rec, "invalid email")

	rec = callWithAuth(newTestTokens(), "")
	assertErrorBody(t, rec, "missing or malformed Authorization header")
}

func assertErrorBody(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var body httpx.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %q", rec.Body.String())
	}
	if body.Error != want {
		t.Errorf("error = %q, want %q", body.Error, want)
	}
	if strings.Contains(rec.Body.String(), errDBDown.Error()) {
		t.Errorf("internal error leaked to client: %s", rec.Body.String())
	}
}

func TestParse_RejectsBadSubject(t *testing.T) {
	tokens := newTestTokens()
	for _, sub := range []string{"", "abc", "0", "-5"} {
		signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject:   sub,
			ExpiresAt: jwt.NewNumericDate(tokens.now().Add(tokens.TTL())),
		}).SignedString([]byte(testSecret))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tokens.Parse(signed); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("subject %q: err = %v, want ErrInvalidToken", sub, err)
		}
	}
}
