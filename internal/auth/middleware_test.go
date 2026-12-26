package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// echoUserID is a handler that writes the user ID RequireAuth stored.
var echoUserID = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	id, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "no user id", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]int64{"user_id": id})
})

func callWithAuth(tokens *TokenManager, header string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if header != "" {
		req.Header.Set("Authorization", header)
	}
	rec := httptest.NewRecorder()
	RequireAuth(tokens)(echoUserID).ServeHTTP(rec, req)
	return rec
}

func TestRequireAuth_ValidTokenPutsUserIDInContext(t *testing.T) {
	tokens := newTestTokens()
	token, err := tokens.Issue(42)
	if err != nil {
		t.Fatal(err)
	}

	for _, header := range []string{"Bearer " + token, "bearer " + token} {
		rec := callWithAuth(tokens, header)
		if rec.Code != http.StatusOK {
			t.Fatalf("%q: status = %d, want 200 (body: %s)", header[:7], rec.Code, rec.Body.String())
		}
		if got := strings.TrimSpace(rec.Body.String()); got != `{"user_id":42}` {
			t.Errorf("body = %s, want user_id 42", got)
		}
	}
}

func TestRequireAuth_Rejects(t *testing.T) {
	tokens := newTestTokens()
	valid, _ := tokens.Issue(42)

	otherSecret, _ := NewTokenManager("a-different-secret-also-32-bytes-long", time.Hour).Issue(42)

	expiredMgr := newTestTokens()
	expiredMgr.now = func() time.Time { return time.Now().Add(-2 * time.Hour) } // issued 2h ago, 1h TTL
	expired, _ := expiredMgr.Issue(42)

	// A token claiming alg "none" must never be accepted.
	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Subject:   "42",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)

	tests := []struct {
		name   string
		header string
	}{
		{"missing header", ""},
		{"wrong scheme", "Basic " + valid},
		{"no scheme", valid},
		{"empty token", "Bearer "},
		{"garbage token", "Bearer not.a.jwt"},
		{"tampered token", "Bearer " + valid[:len(valid)-2] + "xx"},
		{"signed with another secret", "Bearer " + otherSecret},
		{"expired token", "Bearer " + expired},
		{"alg none", "Bearer " + none},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := callWithAuth(tokens, tt.header)
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401 (body: %s)", rec.Code, rec.Body.String())
			}
			if rec.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Errorf("missing WWW-Authenticate: Bearer header")
			}
		})
	}
}

func TestMe_ReturnsLoggedInUser(t *testing.T) {
	h, tokens, userID := newLoginHandler(t)
	token, _ := tokens.Issue(userID)

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	RequireAuth(tokens)(http.HandlerFunc(h.Me)).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	var resp UserResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.ID != userID || resp.Email != "ann@example.com" {
		t.Errorf("unexpected user: %+v", resp)
	}
	if strings.Contains(strings.ToLower(rec.Body.String()), "hash") {
		t.Errorf("response leaks password hash: %s", rec.Body.String())
	}
}

func TestMe_UserDeletedAfterLogin(t *testing.T) {
	h, tokens, _ := newLoginHandler(t)
	token, _ := tokens.Issue(999) // valid token, no such user

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	RequireAuth(tokens)(http.HandlerFunc(h.Me)).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}
