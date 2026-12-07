package api

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/Miwm64/web_lab3/internal/service"
)

func (p *Handler) handleCreateUser(ctx context.Context, params json.RawMessage) (bool, *jsonrpc.Error) {
	var creds service.Credentials
	if json.Unmarshal(params, &creds) != nil {
		return false, invalidParams()
	}
	err := p.accounts.Register(ctx, creds)
	return err == nil, rpcError(err)
}

func (p *Handler) handleLogin(ctx context.Context, w http.ResponseWriter, params json.RawMessage) (bool, *jsonrpc.Error) {
	var creds service.Credentials
	if json.Unmarshal(params, &creds) != nil {
		return false, invalidParams()
	}
	session, err := p.accounts.Login(ctx, creds)
	if err != nil {
		return false, rpcError(err)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    session.Token,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	return true, nil
}

func (p *Handler) handleLogout(ctx context.Context, w http.ResponseWriter, tokenHash []byte) (bool, *jsonrpc.Error) {
	if err := p.accounts.Logout(ctx, tokenHash); err != nil {
		return false, rpcError(err)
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

	if json.Unmarshal(params, &passwords) != nil {
		return false, invalidParams()
	}
	if err := p.accounts.ChangePassword(ctx, userID, tokenHash, passwords.CurrentPassword, passwords.NewPassword); err != nil {
		return false, rpcError(err)
	}
	clearSessionCookie(w)
	return true, nil
}

func (p *Handler) handleListUsers(ctx context.Context) ([]service.User, *jsonrpc.Error) {
	users, err := p.accounts.ListUsers(ctx)
	return users, rpcError(err)
}

func (p *Handler) handleUpdateUserRole(ctx context.Context, actor service.User, params json.RawMessage) (bool, *jsonrpc.Error) {
	var target struct {
		ID   int64       `json:"id"`
		Role db.UserRole `json:"role"`
	}
	if json.Unmarshal(params, &target) != nil {
		return false, invalidParams()
	}
	updated, err := p.accounts.UpdateRole(ctx, actor, target.ID, target.Role)
	return updated, rpcError(err)
}

func (p *Handler) handleRemoveUser(ctx context.Context, params json.RawMessage) (bool, *jsonrpc.Error) {
	var target struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(params, &target) != nil {
		return false, invalidParams()
	}
	deleted, err := p.accounts.Remove(ctx, target.Name)
	return deleted, rpcError(err)
}
