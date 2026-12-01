package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/websocket"
	"github.com/jackc/pgx/v5"
)

func (p *Handler) HandleWebSocket(
	w http.ResponseWriter,
	r *http.Request,
) {
	user, tokenHash, rpcErr := p.authenticate(r)

	if rpcErr != nil {
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	if user == nil {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	p.hub.Serve(w, r, user.ID,
		func(ctx context.Context) (websocket.SessionState, error) {
			current, err := p.queries.GetUserForSession(ctx, tokenHash)

			if errors.Is(err, pgx.ErrNoRows) {
				return websocket.SessionState{}, nil
			}

			if err != nil {
				return websocket.SessionState{}, err
			}

			return websocket.SessionState{
				Authenticated: current.ID == user.ID,
				Admin: current.Role == db.UserRoleAdmin ||
					current.Role == db.UserRoleOwner,
			}, nil
		},
	)
}
