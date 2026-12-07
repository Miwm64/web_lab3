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

	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type credentials struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type userInfo struct {
	ID   int64       `json:"id"`
	Name string      `json:"name"`
	Role db.UserRole `json:"role"`
}

func (c *credentials) valid() bool {
	c.Name = strings.TrimSpace(c.Name)

	return c.Name != "" &&
		len(c.Name) <= 128 &&
		!strings.ContainsRune(c.Name, 0) &&
		c.Password != "" &&
		len(c.Password) <= 1024
}

func (p *Handler) handleCreateUser(
	ctx context.Context,
	params json.RawMessage,
) (bool, *jsonrpc.Error) {
	var creds credentials

	if err := json.Unmarshal(params, &creds); err != nil || !creds.valid() {
		return false, invalidParams()
	}

	err := p.queries.AddUser(ctx, db.AddUserParams{
		Name:         creds.Name,
		PasswordHash: hashPassword(creds.Password),
		Role:         db.UserRoleUser,
	})

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "users_name_key" {
			return false, &jsonrpc.Error{
				Code:    jsonrpc.CodeUsernameExists,
				Message: "Username already exists",
			}
		}

		return false, internalError()
	}

	return true, nil
}

func (p *Handler) handleLogin(
	ctx context.Context,
	w http.ResponseWriter,
	params json.RawMessage,
) (bool, *jsonrpc.Error) {
	var creds credentials

	if err := json.Unmarshal(params, &creds); err != nil || !creds.valid() {
		return false, invalidParams()
	}

	row, err := p.queries.GetUserForLogin(ctx, creds.Name)
	if err != nil || !verifyPassword(creds.Password, row.PasswordHash) {
		return false, &jsonrpc.Error{
			Code:    jsonrpc.CodeLoginFailed,
			Message: "Login failed",
		}
	}

	token := uuid.New().String()
	tokenHash := sha256.Sum256([]byte(token))
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	err = p.queries.AddSession(ctx, db.AddSessionParams{
		TokenHash: tokenHash[:],
		UserID:    row.ID,
		ExpiresAt: pgtype.Timestamptz{
			Time:  expiresAt,
			Valid: true,
		},
	})

	if err != nil {
		return false, internalError()
	}

	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	return true, nil
}

func (p *Handler) handleLogout(
	ctx context.Context,
	w http.ResponseWriter,
	tokenHash []byte,
) (bool, *jsonrpc.Error) {
	if len(tokenHash) != 0 {
		if err := p.queries.RemoveSession(ctx, tokenHash); err != nil {
			return false, internalError()
		}
	}

	clearSessionCookie(w)
	return true, nil
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (p *Handler) handleUpdatePassword(
	ctx context.Context,
	w http.ResponseWriter,
	userID int64,
	tokenHash []byte,
	params json.RawMessage,
) (bool, *jsonrpc.Error) {
	var passwords struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}

	if err := json.Unmarshal(params, &passwords); err != nil ||
		passwords.CurrentPassword == "" ||
		len(passwords.CurrentPassword) > 1024 ||
		passwords.NewPassword == "" ||
		len(passwords.NewPassword) > 1024 {
		return false, invalidParams()
	}

	currentHash, err := p.queries.GetUserPasswordHash(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, &jsonrpc.Error{
			Code:    jsonrpc.CodeAuthenticationRequired,
			Message: "Authentication required",
		}
	}
	if err != nil {
		return false, internalError()
	}

	if !verifyPassword(passwords.CurrentPassword, currentHash) {
		return false, &jsonrpc.Error{
			Code:    jsonrpc.CodeIncorrectPassword,
			Message: "Incorrect current password",
		}
	}

	newHash := hashPassword(passwords.NewPassword)

	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return false, internalError()
	}

	defer func() { _ = tx.Rollback(ctx) }()

	queries := p.queries.WithTx(tx)

	updated, err := queries.UpdatePassword(ctx, db.UpdatePasswordParams{
		ID:           userID,
		PasswordHash: newHash,
		CurrentHash:  currentHash,
		TokenHash:    tokenHash,
	})

	if err != nil {
		return false, internalError()
	}

	if updated == 0 {
		return false, &jsonrpc.Error{
			Code:    jsonrpc.CodeAuthenticationRequired,
			Message: "Session or password changed",
		}
	}

	if err := queries.RemoveUserSessions(ctx, userID); err != nil {
		return false, internalError()
	}

	if err := tx.Commit(ctx); err != nil {
		return false, internalError()
	}

	clearSessionCookie(w)
	return true, nil
}
