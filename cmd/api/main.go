package main

import (
	"context"
	"log"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "github.com/KaungKhantHarry/go-blog-api/docs"
	"github.com/KaungKhantHarry/go-blog-api/internal/config"
	"github.com/KaungKhantHarry/go-blog-api/internal/database"
	"github.com/KaungKhantHarry/go-blog-api/internal/health"
)

// @title    Go Blog API
// @version  1.0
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

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, world!\n"))
	})
	mux.Handle("GET /health", health.Handler(pool))
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	addr := ":8080"
	log.Printf("starting server on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
