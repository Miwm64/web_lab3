package websocket

import (
	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	writeWait  = 10 * time.Second
	pingPeriod = 30 * time.Second
	authWait   = 5 * time.Second
)

type SessionState struct {
	Authenticated bool
	Admin         bool
}

type ValidateSession func(context.Context) (SessionState, error)

func (h *Hub) Serve(
	w http.ResponseWriter,
	r *http.Request,
	userID int64,
	validate ValidateSession,
) {
	if r.Header.Get("Origin") == "" {
		http.Error(w, "Origin required", http.StatusForbidden)
		return
	}

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer func(conn *websocket.Conn) {
		_ = conn.CloseNow()
	}(conn)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	ctx = conn.CloseRead(ctx)

	c := h.register(userID, cancel)
	defer h.unregister(c)

	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case notification := <-c.send:
			state, err := validateWithTimeout(ctx, validate)
			if err != nil || !state.Authenticated {
				return
			}

			if notification.Method == DraftChanged && !state.Admin {
				continue
			}

			writeCtx, cancel := context.WithTimeout(ctx, writeWait)
			err = wsjson.Write(writeCtx, conn, notification)
			cancel()

			if err != nil {
				return
			}

		case <-ticker.C:
			state, err := validateWithTimeout(ctx, validate)
			if err != nil || !state.Authenticated {
				return
			}

			pingCtx, cancel := context.WithTimeout(ctx, writeWait)
			err = conn.Ping(pingCtx)
			cancel()

			if err != nil {
				return
			}
		}
	}
}

func validateWithTimeout(
	ctx context.Context,
	validate ValidateSession,
) (SessionState, error) {
	ctx, cancel := context.WithTimeout(ctx, authWait)
	defer cancel()

	return validate(ctx)
}
