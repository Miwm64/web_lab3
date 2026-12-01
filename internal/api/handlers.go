package api

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const sessionCookieName = "session"

type credentials struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (p *Handler) handleCreateUser(ctx context.Context, params json.RawMessage) (bool, *JSONRPCError) {
	var creds credentials
	if err := json.Unmarshal(params, &creds); err != nil {
		return false, &JSONRPCError{-32602, "Invalid params"}
	}

	name := strings.TrimSpace(creds.Name)
	if name == "" || len(name) > 128 || strings.ContainsRune(name, 0) ||
		creds.Password == "" || len(creds.Password) > 1024 {
		return false, &JSONRPCError{-32602, "Invalid params"}
	}

	err := p.queries.AddUser(ctx, db.AddUserParams{
		Name:         name,
		PasswordHash: hashPassword(creds.Password),
		Role:         db.UserRoleUser,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_name_key" {
			return false, &JSONRPCError{-32001, "Username already exists"}
		}
		return false, &JSONRPCError{-32603, "Internal error"}
	}
	return true, nil
}

func (p *Handler) handleLogin(ctx context.Context, w http.ResponseWriter, params json.RawMessage) (bool, *JSONRPCError) {
	var creds credentials
	if err := json.Unmarshal(params, &creds); err != nil {
		return false, &JSONRPCError{-32602, "Invalid params"}
	}

	name := strings.TrimSpace(creds.Name)
	if name == "" || len(name) > 128 || strings.ContainsRune(name, 0) ||
		creds.Password == "" || len(creds.Password) > 1024 {
		return false, &JSONRPCError{-32602, "Invalid params"}
	}

	row, err := p.queries.GetUserForLogin(ctx, name)
	if err != nil || !verifyPassword(creds.Password, row.PasswordHash) {
		return false, &JSONRPCError{-32002, "Login failed"}
	}

	token := uuid.New().String()
	tokenHash := sha256.Sum256([]byte(token))
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	err = p.queries.AddSession(ctx, db.AddSessionParams{
		TokenHash: tokenHash[:],
		UserID:    row.ID,
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})

	if err != nil {
		return false, &JSONRPCError{-32603, "Internal error"}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	return true, nil
}

func (p *Handler) handleLogout(w http.ResponseWriter, r *http.Request) (bool, *JSONRPCError) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil && cookie.Value != "" {
		tokenHash := sha256.Sum256([]byte(cookie.Value))
		if err := p.queries.RemoveSession(r.Context(), tokenHash[:]); err != nil {
			return false, &JSONRPCError{-32603, "Internal error"}
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	return true, nil
}

func (p *Handler) userForRequest(r *http.Request) (db.GetUserForSessionRow, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		return db.GetUserForSessionRow{}, pgx.ErrNoRows
	}

	tokenHash := sha256.Sum256([]byte(cookie.Value))
	return p.queries.GetUserForSession(r.Context(), tokenHash[:])
}

func (p *Handler) handleCheckToken(r *http.Request) (bool, *JSONRPCError) {
	_, err := p.userForRequest(r)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, &JSONRPCError{-32603, "Internal error"}
	}
	return true, nil
}

type userInfo struct {
	ID   int64       `json:"id"`
	Name string      `json:"name"`
	Role db.UserRole `json:"role"`
}

func (p *Handler) handleGetUserInfo(r *http.Request) (*userInfo, *JSONRPCError) {
	user, err := p.userForRequest(r)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, &JSONRPCError{-32603, "Internal error"}
	}
	return &userInfo{ID: user.ID, Name: user.Name, Role: user.Role}, nil
}

func (p *Handler) handleCheckHit(params json.RawMessage) (bool, *JSONRPCError) {
	var point struct {
		X *float64 `json:"x"`
		Y *float64 `json:"y"`
		R *float64 `json:"r"`
	}
	if err := json.Unmarshal(params, &point); err != nil ||
		point.X == nil || point.Y == nil || point.R == nil || *point.R <= 0 {
		return false, &JSONRPCError{-32602, "Invalid params"}
	}
	return checkHit(*point.X, *point.Y, *point.R), nil
}
