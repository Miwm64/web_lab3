package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUsernameExists         = errors.New("username already exists")
	ErrLoginFailed            = errors.New("login failed")
	ErrAuthenticationRequired = errors.New("authentication required")
	ErrIncorrectPassword      = errors.New("incorrect current password")
	ErrSessionChanged         = errors.New("session or password changed")
	ErrDemoteForbidden        = errors.New("only the owner can demote another admin")
)

type Accounts struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewAccounts(pool *pgxpool.Pool) *Accounts {
	return &Accounts{pool: pool, queries: db.New(pool)}
}

type Credentials struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type User struct {
	ID   int64       `json:"id"`
	Name string      `json:"name"`
	Role db.UserRole `json:"role"`
}

func (c *Credentials) valid() bool {
	c.Name = strings.TrimSpace(c.Name)

	return c.Name != "" &&
		len(c.Name) <= 128 &&
		!strings.ContainsRune(c.Name, 0) &&
		c.Password != "" &&
		len(c.Password) <= 1024
}

func (s *Accounts) Register(ctx context.Context, creds Credentials) error {
	if !creds.valid() {
		return ErrInvalidParams
	}
	err := s.queries.AddUser(ctx, db.AddUserParams{
		Name:         creds.Name,
		PasswordHash: hashPassword(creds.Password),
		Role:         db.UserRoleUser,
	})

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_name_key" {
		return ErrUsernameExists
	}
	return err
}

type Session struct {
	Token     string
	ExpiresAt time.Time
}

func (s *Accounts) Login(ctx context.Context, creds Credentials) (Session, error) {
	if !creds.valid() {
		return Session{}, ErrInvalidParams
	}
	row, err := s.queries.GetUserForLogin(ctx, creds.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrLoginFailed
	}
	if err != nil {
		return Session{}, err
	}
	if !verifyPassword(creds.Password, row.PasswordHash) {
		return Session{}, ErrLoginFailed
	}

	token := uuid.New().String()
	tokenHash := sha256.Sum256([]byte(token))
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	inserted, err := s.queries.AddSession(ctx, db.AddSessionParams{
		TokenHash:    tokenHash[:],
		UserID:       row.ID,
		PasswordHash: row.PasswordHash,
		ExpiresAt: pgtype.Timestamptz{
			Time:  expiresAt,
			Valid: true,
		},
	})

	if err != nil {
		return Session{}, err
	}
	if inserted == 0 {
		return Session{}, ErrLoginFailed
	}

	return Session{Token: token, ExpiresAt: expiresAt}, nil
}

func (s *Accounts) Logout(ctx context.Context, tokenHash []byte) error {
	if len(tokenHash) == 0 {
		return nil
	}
	return s.queries.RemoveSession(ctx, tokenHash)
}

func (s *Accounts) ChangePassword(ctx context.Context, userID int64, tokenHash []byte, currentPassword, newPassword string) error {
	if currentPassword == "" || len(currentPassword) > 1024 || newPassword == "" || len(newPassword) > 1024 {
		return ErrInvalidParams
	}
	currentHash, err := s.queries.GetUserPasswordHash(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrAuthenticationRequired
	}
	if err != nil {
		return err
	}

	if !verifyPassword(currentPassword, currentHash) {
		return ErrIncorrectPassword
	}

	newHash := hashPassword(newPassword)

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		queries := s.queries.WithTx(tx)
		updated, err := queries.UpdatePassword(ctx, db.UpdatePasswordParams{
			ID:           userID,
			PasswordHash: newHash,
			CurrentHash:  currentHash,
			TokenHash:    tokenHash,
		})
		if err != nil {
			return err
		}
		if updated == 0 {
			return ErrSessionChanged
		}
		return queries.RemoveUserSessions(ctx, userID)
	})
	if err != nil {
		return fmt.Errorf("change password transaction: %w", err)
	}
	return nil
}

func (s *Accounts) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.queries.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	users := make([]User, 0, len(rows))

	for _, row := range rows {
		users = append(users, User(row))
	}

	return users, nil
}

func (s *Accounts) UpdateRole(ctx context.Context, actor User, id int64, role db.UserRole) (bool, error) {
	if id <= 0 || (role != db.UserRoleAdmin && role != db.UserRoleUser) {
		return false, ErrInvalidParams
	}
	if role == db.UserRoleUser && actor.ID != id && actor.Role != db.UserRoleOwner {
		return false, ErrDemoteForbidden
	}
	updated, err := s.queries.UpdateUserRole(ctx, db.UpdateUserRoleParams{ID: id, NewRole: role})
	return updated != 0, err
}

func (s *Accounts) Remove(ctx context.Context, name string) (bool, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 || strings.ContainsRune(name, 0) {
		return false, ErrInvalidParams
	}
	deleted, err := s.queries.RemoveUser(ctx, name)
	return deleted != 0, err
}
