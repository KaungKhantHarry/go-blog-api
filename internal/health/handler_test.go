package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(ctx context.Context) error { return f.err }

func TestHandler(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"ping ok", nil, http.StatusOK},
		{"ping fails", errors.New("db down"), http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/health", nil)

			Handler(fakePinger{err: tt.err}).ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			wantBody := `{"status":"ok"}`
			if tt.err != nil {
				wantBody = `{"error":"database unavailable"}`
			}
			if got := strings.TrimSpace(rec.Body.String()); got != wantBody {
				t.Errorf("body = %s, want %s", got, wantBody)
			}
		})
	}
}
