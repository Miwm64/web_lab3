package api

import (
	"context"
	"net/http"

	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/internal/websocket"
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

	p.Hub.Serve(w, r, user.ID,
		func(ctx context.Context) (websocket.SessionState, error) {
			current, err := p.Sessions.Lookup(ctx, tokenHash)

			if err != nil || current == nil {
				return websocket.SessionState{}, err
			}

			return websocket.SessionState{
				Authenticated: current.ID == user.ID,
				Admin:         auth.IsAdmin(current.Role),
			}, nil
		},
	)
}
