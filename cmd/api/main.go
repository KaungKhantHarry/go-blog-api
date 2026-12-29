package main

import (
	"context"
	"log"
	"net/http"
	"time"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "github.com/KaungKhantHarry/go-blog-api/docs"
	"github.com/KaungKhantHarry/go-blog-api/internal/auth"
	"github.com/KaungKhantHarry/go-blog-api/internal/config"
	"github.com/KaungKhantHarry/go-blog-api/internal/database"
	"github.com/KaungKhantHarry/go-blog-api/internal/health"
	"github.com/KaungKhantHarry/go-blog-api/internal/httpx"
	"github.com/KaungKhantHarry/go-blog-api/internal/user"
)

// tokenTTL is how long a login token stays valid.
const tokenTTL = 24 * time.Hour

// @title    Go Blog API
// @version  1.0
//
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Type "Bearer " followed by the token from /auth/login.
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	pool, err := database.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	log.Println("connected to database")

	// request → handler → service → repository → Postgres
	userRepo := user.NewPostgresRepository(pool)
	tokens := auth.NewTokenManager(cfg.JWTSecret, tokenTTL)
	authHandler := auth.NewHandler(auth.NewService(userRepo, tokens))
	requireAuth := auth.RequireAuth(tokens)

	mux := http.NewServeMux()

	// "/{$}" matches only "/" itself; "GET /" would also catch every unknown path.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{
			"name": "Go Blog API",
			"docs": "/swagger/index.html",
		})
	})
	mux.Handle("GET /health", health.Handler(pool))
	mux.HandleFunc("POST /auth/signup", authHandler.Signup)
	mux.HandleFunc("POST /auth/login", authHandler.Login)
	mux.Handle("GET /auth/me", requireAuth(http.HandlerFunc(authHandler.Me)))
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	addr := ":8080"
	log.Printf("starting server on %s", addr)
	log.Fatal(http.ListenAndServe(addr, httpx.JSONErrors(mux)))
}
