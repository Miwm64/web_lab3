package auth

import (
	"crypto/sha256"
	"errors"
	"net/http"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/jackc/pgx/v5"
)

const CookieName = "session"

func LookupSession(r *http.Request, queries *db.Queries) (*db.GetUserForSessionRow, []byte, error) {
	cookie, err := r.Cookie(CookieName)
	if err != nil || cookie.Value == "" {
		return nil, nil, nil
	}

	hash := sha256.Sum256([]byte(cookie.Value))
	user, err := queries.GetUserForSession(r.Context(), hash[:])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, hash[:], nil
	}
	if err != nil {
		return nil, nil, err
	}
	return &user, hash[:], nil
}

func IsAdmin(role db.UserRole) bool {
	return role == db.UserRoleAdmin || role == db.UserRoleOwner
}
