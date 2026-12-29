package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/KaungKhantHarry/go-blog-api/internal/httpx"
)

type contextKey struct{}

// userIDKey is unexported so only this package can set the user ID.
var userIDKey = contextKey{}

// UserIDFromContext returns the user ID that RequireAuth stored.
// ok is false if the request did not pass through RequireAuth.
func UserIDFromContext(ctx context.Context) (id int64, ok bool) {
	id, ok = ctx.Value(userIDKey).(int64)
	return id, ok
}

// RequireAuth reads "Authorization: Bearer <token>", checks the token,
// and puts the user ID in the request context. Otherwise it answers 401.
func RequireAuth(tokens *TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := bearerToken(r.Header.Get("Authorization"))
			if !ok {
				unauthorized(w, "missing or malformed Authorization header")
				return
			}

			userID, err := tokens.Parse(token)
			if err != nil {
				unauthorized(w, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// bearerToken pulls the token out of "Bearer <token>".
// The scheme name is case-insensitive, as HTTP says it should be.
func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	return token, token != ""
}

func unauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("WWW-Authenticate", `Bearer`)
	httpx.WriteError(w, http.StatusUnauthorized, msg)
}
