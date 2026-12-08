package frontend

import (
	"net/http"

	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/internal/logging"
	"github.com/Miwm64/web_lab3/web/views"
	"github.com/Miwm64/web_lab3/web/views/pages"
	"github.com/a-h/templ"
	"github.com/go-chi/chi"
)

func RegisterRoutes(r chi.Router, sessions *auth.Sessions) {
	r.Get("/login", templ.Handler(pages.Login()).ServeHTTP)
	r.Get("/register", templ.Handler(pages.Register()).ServeHTTP)

	user := r.With(requireSession(sessions, false))
	user.Get("/", templ.Handler(views.Index()).ServeHTTP)
	user.Get("/account", templ.Handler(pages.Account()).ServeHTTP)

	admin := r.With(requireSession(sessions, true))
	admin.Get("/admin", templ.Handler(pages.Admin()).ServeHTTP)
	admin.Get("/admin/users", templ.Handler(pages.Users()).ServeHTTP)
}

func requireSession(sessions *auth.Sessions, adminOnly bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			user, err := sessions.Lookup(r.Context(), auth.TokenHash(r))
			switch {
			case err != nil:
				logging.Failure(r.Context(), "authenticate page", err)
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
