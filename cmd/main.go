package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Miwm64/web_lab3/internal/api"
	"github.com/Miwm64/web_lab3/internal/websocket"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	fmt.Println("Starting web_lab3...")
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal(err)
	}


	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/index.html") // main html
	})

	assets := http.FileServer(http.Dir("web/static"))
	r.Handle("/static/*", http.StripPrefix("/static/", assets)) // static files: html, js, css

	r.Get("/static", api.HandleAPI)
	r.Get("/ws/history", websocket.HandleWebSocket) // jsonrpc notification
	r.Post("/api", api.HandleAPI)                   // jsonrpc answer

	err = http.ListenAndServe(":4000", r)
	if err != nil {
		log.Fatal(err)
	}
}
