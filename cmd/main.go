package main

import (
	"net/http"

	"github.com/Miwm64/web_lab3/internal/api"
	"github.com/Miwm64/web_lab3/internal/websocket"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/ws/history", websocket.HandleWebSocket) // jsonrpc notification
	r.Post("/api", api.HandleAPI)                   // jsonrpc answer

	http.ListenAndServe("localhost:8080", r)
}
