package auth

import (
	"context"
	"net/http"

	"github.com/Miwm64/web_lab3/internal/logging"
)

type userIDKey struct{}

func UserID(ctx context.Context) int64 {
	id, _ := ctx.Value(userIDKey{}).(int64)
	return id
}

func (s *Sessions) RequireSession(adminOnly bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			user, err := s.Lookup(r.Context(), TokenHash(r))
			switch {
			case err != nil:
				logging.Failure(r.Context(), "authenticate page", err)
				http.Error(w, "Internal error", http.StatusInternalServerError)
			case user == nil:
				http.Redirect(w, r, "/login", http.StatusSeeOther)
			case adminOnly && !IsAdmin(user.Role):
				http.Error(w, "Administrator role required", http.StatusForbidden)
			default:
				ctx := context.WithValue(r.Context(), userIDKey{}, user.ID)
				next.ServeHTTP(w, r.WithContext(ctx))
			}
		})
	}
}
