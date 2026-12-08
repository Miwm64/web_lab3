package api

import (
	"context"
	"net/http"

	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/internal/logging"
	"github.com/Miwm64/web_lab3/internal/websocket"
)

func (p *Handler) HandleWebSocket(
	w http.ResponseWriter,
	r *http.Request,
) {
	user, tokenHash, err := p.authenticate(r)

	if err != nil {
		logging.Failure(r.Context(), "authenticate websocket", err)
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

			if err != nil {
				logging.Failure(ctx, "revalidate websocket session", err)
				return websocket.SessionState{}, err
			}
			if current == nil {
				return websocket.SessionState{}, nil
			}

			return websocket.SessionState{
				Authenticated: current.ID == user.ID,
				Admin:         auth.IsAdmin(current.Role),
			}, nil
		},
	)
}
