package frontend

import (
	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/web/views"
	"github.com/Miwm64/web_lab3/web/views/pages"
	"github.com/a-h/templ"
	"github.com/go-chi/chi"
)

func RegisterRoutes(r chi.Router, sessions *auth.Sessions) {
	r.Get("/login", templ.Handler(pages.Login()).ServeHTTP)
	r.Get("/register", templ.Handler(pages.Register()).ServeHTTP)

	user := r.With(sessions.RequireSession(false))
	user.Get("/", templ.Handler(views.Index()).ServeHTTP)
	user.Get("/account", templ.Handler(pages.Account()).ServeHTTP)

	admin := r.With(sessions.RequireSession(true))
	admin.Get("/admin", templ.Handler(pages.Admin()).ServeHTTP)
	admin.Get("/admin/users", templ.Handler(pages.Users()).ServeHTTP)
}
