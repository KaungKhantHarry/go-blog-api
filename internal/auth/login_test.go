package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/KaungKhantHarry/go-blog-api/internal/user"
)

// newLoginHandler returns a handler whose repo holds ann@example.com
// with password "password123", plus the token manager and the user's ID.
func newLoginHandler(t *testing.T) (*Handler, *TokenManager, int64) {
	t.Helper()
	tokens := newTestTokens()
	svc := NewService(user.NewFakeRepository(), tokens)
	u, err := svc.Signup(context.Background(), "ann@example.com", "password123", "Ann")
	if err != nil {
		t.Fatalf("setup signup: %v", err)
	}
	return NewHandler(svc), tokens, u.ID
}

func postLogin(h *Handler, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.Login(rec, req)
	return rec
}

func TestLogin_RightPasswordReturnsToken(t *testing.T) {
	h, tokens, userID := newLoginHandler(t)

	rec := postLogin(h, `{"email":"ann@example.com","password":"password123"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}

	var resp LoginResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.TokenType != "Bearer" || resp.ExpiresIn != 3600 {
		t.Errorf("unexpected response: %+v", resp)
	}

	gotID, err := tokens.Parse(resp.Token)
	if err != nil {
		t.Fatalf("token does not parse: %v", err)
	}
	if gotID != userID {
		t.Errorf("token user id = %d, want %d", gotID, userID)
	}
}

func TestLogin_Status(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"email in different case", `{"email":" Ann@Example.com ","password":"password123"}`, http.StatusOK},
		{"wrong password", `{"email":"ann@example.com","password":"wrong-password"}`, http.StatusUnauthorized},
		{"unknown email", `{"email":"nobody@example.com","password":"password123"}`, http.StatusUnauthorized},
		{"bad JSON", `{"email":`, http.StatusBadRequest},
		{"missing password", `{"email":"ann@example.com"}`, http.StatusBadRequest},
		{"missing email", `{"password":"password123"}`, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, _, _ := newLoginHandler(t)
			rec := postLogin(h, tt.body)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d (body: %s)", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

// Wrong password and unknown email must look the same to the client.
func TestLogin_SameErrorForWrongPasswordAndUnknownEmail(t *testing.T) {
	h, _, _ := newLoginHandler(t)
	wrongPw := postLogin(h, `{"email":"ann@example.com","password":"wrong-password"}`).Body.String()
	unknown := postLogin(h, `{"email":"nobody@example.com","password":"password123"}`).Body.String()
	if wrongPw != unknown {
		t.Errorf("responses differ:\n wrong password: %s\n unknown email:  %s", wrongPw, unknown)
	}
}
