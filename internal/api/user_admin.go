package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
)

func (p *Handler) requireAdmin(r *http.Request) (*userInfo, *jsonrpc.Error) {
	user, rpcErr := p.handleGetUserInfo(r)
	if rpcErr != nil {
		return nil, rpcErr
	}
	if user == nil {
		return nil, &jsonrpc.Error{Code: jsonrpc.CodeAuthenticationRequired, Message: "Authentication required"}
	}
	if user.Role != db.UserRoleAdmin && user.Role != db.UserRoleOwner {
		return nil, &jsonrpc.Error{Code: jsonrpc.CodeForbidden, Message: "Administrator role required"}
	}
	return user, nil
}

func (p *Handler) handleListUsers(r *http.Request) ([]userInfo, *jsonrpc.Error) {
	if _, rpcErr := p.requireAdmin(r); rpcErr != nil {
		return nil, rpcErr
	}
	rows, err := p.queries.ListUsers(r.Context())
	if err != nil {
		return nil, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	users := make([]userInfo, 0, len(rows))
	for _, row := range rows {
		users = append(users, userInfo(row))
	}
	return users, nil
}

func (p *Handler) handleUpdateUserRole(r *http.Request, params json.RawMessage) (bool, *jsonrpc.Error) {
	actor, rpcErr := p.requireAdmin(r)
	if rpcErr != nil {
		return false, rpcErr
	}
	var target struct {
		ID   int64       `json:"id"`
		Role db.UserRole `json:"role"`
	}
	if err := json.Unmarshal(params, &target); err != nil || target.ID <= 0 ||
		(target.Role != db.UserRoleAdmin && target.Role != db.UserRoleUser) {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Invalid params"}
	}
	if target.Role == db.UserRoleUser && actor.ID != target.ID && actor.Role != db.UserRoleOwner {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeForbidden, Message: "Only the owner can demote another admin"}
	}
	updated, err := p.queries.UpdateUserRole(r.Context(), db.UpdateUserRoleParams{ID: target.ID, NewRole: target.Role})
	if err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	return updated != 0, nil
}

func (p *Handler) handleRemoveUser(r *http.Request, params json.RawMessage) (bool, *jsonrpc.Error) {
	actor, rpcErr := p.requireAdmin(r)
	if rpcErr != nil {
		return false, rpcErr
	}
	if actor.Role != db.UserRoleOwner {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeForbidden, Message: "Owner role required"}
	}
	var target struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(params, &target); err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Invalid params"}
	}
	name := strings.TrimSpace(target.Name)
	if name == "" || len(name) > 128 || strings.ContainsRune(name, 0) {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Invalid params"}
	}
	deleted, err := p.queries.RemoveUser(r.Context(), name)
	if err != nil {
		return false, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	return deleted != 0, nil
}
