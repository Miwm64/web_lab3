package api

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/jackc/pgx/v5/pgconn"
)

func (p *Handler) handleCreateUser(ctx context.Context, params json.RawMessage) (bool, *JSONRPCError) {
	var credentials struct {
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(params, &credentials); err != nil {
		return false, &JSONRPCError{-32602, "Invalid params"}
	}

	name := strings.TrimSpace(credentials.Name)
	if name == "" || len(name) > 128 || strings.ContainsRune(name, 0) ||
		credentials.Password == "" || len(credentials.Password) > 1024 {
		return false, &JSONRPCError{-32602, "Invalid params"}
	}

	err := p.queries.AddUser(ctx, db.AddUserParams{
		Name:         name,
		PasswordHash: hashPassword(credentials.Password),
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
