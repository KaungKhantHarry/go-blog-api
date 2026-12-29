package health

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/KaungKhantHarry/go-blog-api/internal/httpx"
)

// Pinger is anything that can check its connection, such as *pgxpool.Pool.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Response is the body of a healthy reply.
type Response struct {
	Status string `json:"status" example:"ok"`
}

// Handler returns 200 if the ping succeeds and 503 if it fails.
//
// @Summary  Health check
// @Tags     health
// @Produce  json
// @Success  200 {object} health.Response
// @Failure  503 {object} httpx.ErrorResponse "Database unreachable"
// @Router   /health [get]
func Handler(p Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := p.Ping(ctx); err != nil {
			log.Printf("health: ping: %v", err)
			httpx.WriteError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, Response{Status: "ok"})
	}
}
