package frontend

import (
	"net/http"

	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/web/views"
	"github.com/Miwm64/web_lab3/web/views/pages"
	"github.com/a-h/templ"
	"github.com/go-chi/chi"
)

func RegisterRoutes(r chi.Router, queries *db.Queries) {
	r.Get("/login", templ.Handler(pages.Login()).ServeHTTP)
	r.Get("/register", templ.Handler(pages.Register()).ServeHTTP)

	user := r.With(requireSession(queries, false))
	user.Get("/", templ.Handler(views.Index()).ServeHTTP)
	user.Get("/account", templ.Handler(pages.Account()).ServeHTTP)

	admin := r.With(requireSession(queries, true))
	admin.Get("/admin", templ.Handler(pages.Admin()).ServeHTTP)
	admin.Get("/admin/users", templ.Handler(pages.Users()).ServeHTTP)
}

func requireSession(queries *db.Queries, adminOnly bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			user, _, err := auth.LookupSession(r, queries)
			switch {
			case err != nil:
				http.Error(w, "Internal error", http.StatusInternalServerError)
			case user == nil:
				http.Redirect(w, r, "/login", http.StatusSeeOther)
			case adminOnly && !auth.IsAdmin(user.Role):
				http.Error(w, "Administrator role required", http.StatusForbidden)
			default:
				next.ServeHTTP(w, r)
			}
		})
	}
}
