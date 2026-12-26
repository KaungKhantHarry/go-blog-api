package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/KaungKhantHarry/go-blog-api/internal/user"
)

// newTestHandler returns a handler backed by a fake repository that
// already holds taken@example.com.
func newTestHandler(t *testing.T) (*Handler, *user.FakeRepository) {
	t.Helper()
	repo := user.NewFakeRepository()
	existing := &user.User{Email: "taken@example.com", PasswordHash: "x", Name: "Existing"}
	if err := repo.Create(context.Background(), existing); err != nil {
		t.Fatalf("setup: %v", err)
	}
	return NewHandler(NewService(repo, newTestTokens())), repo
}

const testSecret = "test-secret-that-is-at-least-32-bytes!"

func newTestTokens() *TokenManager {
	return NewTokenManager(testSecret, time.Hour)
}

func postSignup(h *Handler, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/auth/signup", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.Signup(rec, req)
	return rec
}

func TestSignup_Status(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"created", `{"email":"ann@example.com","password":"password123","name":"Ann"}`, http.StatusCreated},
		{"bad JSON", `{"email":`, http.StatusBadRequest},
		{"invalid email", `{"email":"not-an-email","password":"password123","name":"Ann"}`, http.StatusBadRequest},
		{"password too short", `{"email":"ann@example.com","password":"short","name":"Ann"}`, http.StatusBadRequest},
		{"password too long", `{"email":"ann@example.com","password":"` + strings.Repeat("a", 73) + `","name":"Ann"}`, http.StatusBadRequest},
		{"missing name", `{"email":"ann@example.com","password":"password123"}`, http.StatusBadRequest},
		{"email taken", `{"email":"taken@example.com","password":"password123","name":"Ann"}`, http.StatusConflict},
		{"email taken, different case", `{"email":" Taken@Example.com ","password":"password123","name":"Ann"}`, http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, _ := newTestHandler(t)
			rec := postSignup(h, tt.body)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d (body: %s)", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestSignup_PasswordIsHashedAndNeverReturned(t *testing.T) {
	h, repo := newTestHandler(t)
	const password = "password123"

	rec := postSignup(h, `{"email":"ann@example.com","password":"`+password+`","name":"Ann"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body: %s)", rec.Code, rec.Body.String())
	}

	// The response must not contain the password or a hash field.
	body := rec.Body.String()
	if strings.Contains(body, password) || strings.Contains(strings.ToLower(body), "hash") {
		t.Errorf("response leaks password data: %s", body)
	}
	var resp UserResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.ID == 0 || resp.Email != "ann@example.com" || resp.Name != "Ann" {
		t.Errorf("unexpected response: %+v", resp)
	}

	// The stored value must be a bcrypt hash of the password, not the password.
	saved, err := repo.GetByEmail(context.Background(), "ann@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if saved.PasswordHash == password {
		t.Fatal("password stored as plain text")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(saved.PasswordHash), []byte(password)); err != nil {
		t.Errorf("stored hash does not match password: %v", err)
	}
}
