package frontend

import (
	"github.com/Miwm64/web_lab3/web/views"
	"github.com/Miwm64/web_lab3/web/views/pages"
	"github.com/a-h/templ"
	"github.com/go-chi/chi"
)

func RegisterRoutes(r chi.Router) {
	r.Get("/", templ.Handler(views.Index()).ServeHTTP)
	r.Get("/login", templ.Handler(pages.Login()).ServeHTTP)
	r.Get("/register", templ.Handler(pages.Register()).ServeHTTP)
	r.Get("/admin", templ.Handler(pages.Admin()).ServeHTTP)
	r.Get("/admin/users", templ.Handler(pages.Users()).ServeHTTP)
	r.Get("/account", templ.Handler(pages.Account()).ServeHTTP)
}
