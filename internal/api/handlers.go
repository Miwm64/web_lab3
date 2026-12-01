package api

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const sessionCookieName = "session"

type credentials struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (p *Handler) handleCreateUser(ctx context.Context, params json.RawMessage) (bool, *jsonrpc.Error) {
	var creds credentials
	if err := json.Unmarshal(params, &creds); err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Invalid params"}
	}

	name := strings.TrimSpace(creds.Name)
	if name == "" || len(name) > 128 || strings.ContainsRune(name, 0) ||
		creds.Password == "" || len(creds.Password) > 1024 {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Invalid params"}
	}

	err := p.queries.AddUser(ctx, db.AddUserParams{
		Name:         name,
		PasswordHash: hashPassword(creds.Password),
		Role:         db.UserRoleUser,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_name_key" {
			return false, &jsonrpc.Error{Code: jsonrpc.CodeUsernameExists, Message: "Username already exists"}
		}
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	return true, nil
}

func (p *Handler) handleLogin(ctx context.Context, w http.ResponseWriter, params json.RawMessage) (bool, *jsonrpc.Error) {
	var creds credentials
	if err := json.Unmarshal(params, &creds); err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Invalid params"}
	}

	name := strings.TrimSpace(creds.Name)
	if name == "" || len(name) > 128 || strings.ContainsRune(name, 0) ||
		creds.Password == "" || len(creds.Password) > 1024 {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Invalid params"}
	}

	row, err := p.queries.GetUserForLogin(ctx, name)
	if err != nil || !verifyPassword(creds.Password, row.PasswordHash) {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeLoginFailed, Message: "Login failed"}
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
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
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

func (p *Handler) handleLogout(w http.ResponseWriter, r *http.Request) (bool, *jsonrpc.Error) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil && cookie.Value != "" {
		tokenHash := sha256.Sum256([]byte(cookie.Value))
		if err := p.queries.RemoveSession(r.Context(), tokenHash[:]); err != nil {
			return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
		}
	}

	clearSessionCookie(w)
	return true, nil
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (p *Handler) userForRequest(r *http.Request) (db.GetUserForSessionRow, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		return db.GetUserForSessionRow{}, pgx.ErrNoRows
	}

	tokenHash := sha256.Sum256([]byte(cookie.Value))
	return p.queries.GetUserForSession(r.Context(), tokenHash[:])
}

func (p *Handler) handleCheckToken(r *http.Request) (bool, *jsonrpc.Error) {
	_, err := p.userForRequest(r)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	return true, nil
}

type userInfo struct {
	ID   int64       `json:"id"`
	Name string      `json:"name"`
	Role db.UserRole `json:"role"`
}

func (p *Handler) handleGetUserInfo(r *http.Request) (*userInfo, *jsonrpc.Error) {
	user, err := p.userForRequest(r)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	return &userInfo{ID: user.ID, Name: user.Name, Role: user.Role}, nil
}

func (p *Handler) handleUpdatePassword(w http.ResponseWriter, r *http.Request, params json.RawMessage) (bool, *jsonrpc.Error) {
	var passwords struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := json.Unmarshal(params, &passwords); err != nil ||
		passwords.CurrentPassword == "" || len(passwords.CurrentPassword) > 1024 ||
		passwords.NewPassword == "" || len(passwords.NewPassword) > 1024 {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Invalid params"}
	}

	ctx := r.Context()
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeAuthenticationRequired, Message: "Authentication required"}
	}
	tokenHash := sha256.Sum256([]byte(cookie.Value))
	user, err := p.queries.GetUserForSession(ctx, tokenHash[:])
	if errors.Is(err, pgx.ErrNoRows) {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeAuthenticationRequired, Message: "Authentication required"}
	}
	if err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	currentHash, err := p.queries.GetUserPasswordHash(ctx, user.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeAuthenticationRequired, Message: "Authentication required"}
	}
	if err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	if !verifyPassword(passwords.CurrentPassword, currentHash) {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeIncorrectPassword, Message: "Incorrect current password"}
	}
	newHash := hashPassword(passwords.NewPassword)

	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	defer func() { _ = tx.Rollback(ctx) }()
	queries := p.queries.WithTx(tx)
	updated, err := queries.UpdatePassword(ctx, db.UpdatePasswordParams{
		ID: user.ID, PasswordHash: newHash, CurrentHash: currentHash, TokenHash: tokenHash[:],
	})
	if err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	if updated == 0 {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeAuthenticationRequired, Message: "Session or password changed"}
	}
	if err := queries.RemoveUserSessions(ctx, user.ID); err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	if err := tx.Commit(ctx); err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}

	clearSessionCookie(w)
	return true, nil
}

func (p *Handler) handleCheckHit(ctx context.Context, params json.RawMessage) (bool, *jsonrpc.Error) {
	var point struct {
		X *float64 `json:"x"`
		Y *float64 `json:"y"`
		R *float64 `json:"r"`
	}
	if err := json.Unmarshal(params, &point); err != nil ||
		point.X == nil || point.Y == nil || point.R == nil || *point.R <= 0 {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Invalid params"}
	}
	area, err := p.queries.GetActiveAreaVersion(ctx)
	if err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	// Undo the published translation and rotation to check in local coordinates.
	x, y := *point.X-area.OffsetX, *point.Y-area.OffsetY
	sin, cos := math.Sincos(area.RotationRadians)
	return checkHit(cos*x+sin*y, cos*y-sin*x, *point.R), nil
}
