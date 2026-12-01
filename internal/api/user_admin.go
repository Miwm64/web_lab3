package api

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
)

func (p *Handler) handleListUsers(
	ctx context.Context,
) ([]userInfo, *jsonrpc.Error) {
	rows, err := p.queries.ListUsers(ctx)
	if err != nil {
		return nil, internalError()
	}

	users := make([]userInfo, 0, len(rows))

	for _, row := range rows {
		users = append(users, userInfo(row))
	}

	return users, nil
}

func (p *Handler) handleUpdateUserRole(
	ctx context.Context,
	actor userInfo,
	params json.RawMessage,
) (bool, *jsonrpc.Error) {
	var target struct {
		ID   int64       `json:"id"`
		Role db.UserRole `json:"role"`
	}

	if err := json.Unmarshal(params, &target); err != nil ||
		target.ID <= 0 ||
		(target.Role != db.UserRoleAdmin && target.Role != db.UserRoleUser) {
		return false, invalidParams()
	}

	if target.Role == db.UserRoleUser &&
		actor.ID != target.ID &&
		actor.Role != db.UserRoleOwner {
		return false, &jsonrpc.Error{
			Code:    jsonrpc.CodeForbidden,
			Message: "Only the owner can demote another admin",
		}
	}

	updated, err := p.queries.UpdateUserRole(ctx, db.UpdateUserRoleParams{
		ID:      target.ID,
		NewRole: target.Role,
	})

	if err != nil {
		return false, internalError()
	}

	return updated != 0, nil
}

func (p *Handler) handleRemoveUser(
	ctx context.Context,
	params json.RawMessage,
) (bool, *jsonrpc.Error) {
	var target struct {
		Name string `json:"name"`
	}

	if err := json.Unmarshal(params, &target); err != nil {
		return false, invalidParams()
	}

	name := strings.TrimSpace(target.Name)

	if name == "" || len(name) > 128 || strings.ContainsRune(name, 0) {
		return false, invalidParams()
	}

	deleted, err := p.queries.RemoveUser(ctx, name)
	if err != nil {
		return false, internalError()
	}

	return deleted != 0, nil
}
