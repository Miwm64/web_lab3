package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/jackc/pgx/v5"
)

const CookieName = "session"

type Sessions struct {
	queries *db.Queries
}

func NewSessions(queries *db.Queries) *Sessions {
	return &Sessions{queries: queries}
}

func TokenHash(r *http.Request) []byte {
	cookie, err := r.Cookie(CookieName)
	if err != nil || cookie.Value == "" {
		return nil
	}
	hash := sha256.Sum256([]byte(cookie.Value))
	return hash[:]
}

func (s *Sessions) Lookup(ctx context.Context, tokenHash []byte) (*db.GetUserForSessionRow, error) {
	if len(tokenHash) == 0 {
		return nil, nil
	}
	user, err := s.queries.GetUserForSession(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func IsAdmin(role db.UserRole) bool {
	return role == db.UserRoleAdmin || role == db.UserRoleOwner
}
