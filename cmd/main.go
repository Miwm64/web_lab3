package main

import (
	"context"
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
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	handler, cleanup, err := createHandler(context.Background())
	if err != nil {
		return err
	}
	defer cleanup()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/index.html")
	})

	assets := http.FileServer(http.Dir("web/static"))
	r.Handle("/static/*", http.StripPrefix("/static/", assets))
	r.Get("/ws/history", websocket.HandleWebSocket)
	r.Post("/api", handler.HandleAPI)

	return http.ListenAndServe(":4000", r)
}

func createHandler(ctx context.Context) (*api.Handler, func(), error) {
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, nil, err
	}

	return api.New(pool), pool.Close, nil
}
