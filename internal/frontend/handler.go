package frontend

import (
	"github.com/Miwm64/web_lab3/web/views"
	"github.com/a-h/templ"
	"github.com/go-chi/chi"
)

func RegisterRoutes(r chi.Router) {
	r.Get("/", templ.Handler(views.Index()).ServeHTTP)
}
