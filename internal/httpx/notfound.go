package httpx

import (
	"net/http"
	"strings"
)

// JSONErrors wraps mux so its own 404 Not Found and 405 Method Not Allowed
// replies use the JSON error shape instead of plain text.
// Requests that match a route are passed straight through.
func JSONErrors(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}

		// No route matched: let mux decide between 404 and 405 (and set
		// the Allow header for 405), but swallow its plain-text body.
		capture := &statusOnly{header: w.Header(), status: http.StatusOK}
		mux.ServeHTTP(capture, r)

		WriteError(w, capture.status, strings.ToLower(http.StatusText(capture.status)))
	})
}

// statusOnly records the status code and shares headers with the real
// response, but discards the body.
type statusOnly struct {
	header http.Header
	status int
}

func (s *statusOnly) Header() http.Header         { return s.header }
func (s *statusOnly) WriteHeader(status int)      { s.status = status }
func (s *statusOnly) Write(b []byte) (int, error) { return len(b), nil }
