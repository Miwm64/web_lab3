package api

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/Miwm64/web_lab3/internal/websocket"
	"github.com/jackc/pgx/v5"
)

type areaDraft struct {
	Revision        int64   `json:"revision"`
	OffsetX         float64 `json:"offsetX"`
	OffsetY         float64 `json:"offsetY"`
	RotationRadians float64 `json:"rotationRadians"`
}

type publishedArea struct {
	ID              int64     `json:"id"`
	Revision        int64     `json:"revision"`
	OffsetX         float64   `json:"offsetX"`
	OffsetY         float64   `json:"offsetY"`
	RotationRadians float64   `json:"rotationRadians"`
	PublishedAt     time.Time `json:"publishedAt"`
}

func (p *Handler) handleGetAreaDraft(
	ctx context.Context,
) (areaDraft, *jsonrpc.Error) {
	draft, err := p.queries.GetLatestAreaDraft(ctx)
	if err != nil {
		return areaDraft{}, internalError()
	}

	return areaDraft(draft), nil
}

func (p *Handler) handleSaveAreaDraft(
	ctx context.Context,
	params json.RawMessage,
) (areaDraft, *jsonrpc.Error) {
	var edit struct {
		ExpectedRevision int64    `json:"expectedRevision"`
		OffsetX          *float64 `json:"offsetX"`
		OffsetY          *float64 `json:"offsetY"`
		RotationRadians  *float64 `json:"rotationRadians"`
	}

	if err := json.Unmarshal(params, &edit); err != nil ||
		edit.ExpectedRevision <= 0 ||
		edit.OffsetX == nil ||
		edit.OffsetY == nil ||
		edit.RotationRadians == nil {
		return areaDraft{}, invalidParams()
	}

	draft, err := p.queries.SaveAreaDraft(ctx, db.SaveAreaDraftParams{
		ExpectedRevision: edit.ExpectedRevision,
		OffsetX:          *edit.OffsetX,
		OffsetY:          *edit.OffsetY,
		RotationRadians:  *edit.RotationRadians,
	})

	if errors.Is(err, pgx.ErrNoRows) {
		return areaDraft{}, &jsonrpc.Error{
			Code:    jsonrpc.CodeStaleAreaDraft,
			Message: "Area draft changed. Reload before saving.",
		}
	}

	if err != nil {
		return areaDraft{}, internalError()
	}

	p.hub.NotifyAdmins(
		jsonrpc.NewNotification(
			websocket.DraftChanged,
			map[string]int64{
				"revision": draft.Revision,
			},
		),
	)

	return areaDraft(draft), nil
}

func (p *Handler) handlePublishAreaDraft(
	ctx context.Context,
	params json.RawMessage,
) (publishedArea, *jsonrpc.Error) {
	var target struct {
		Revision int64 `json:"revision"`
	}

	if err := json.Unmarshal(params, &target); err != nil ||
		target.Revision <= 0 {
		return publishedArea{}, invalidParams()
	}

	var version db.PublishAreaDraftRow

	err := pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		queries := p.queries.WithTx(tx)

		if err := queries.LockAreaPublications(ctx); err != nil {
			return err
		}

		var err error
		version, err = queries.PublishAreaDraft(ctx, target.Revision)
		return err
	})

	if errors.Is(err, pgx.ErrNoRows) {
		return publishedArea{}, &jsonrpc.Error{
			Code:    jsonrpc.CodeInvalidParams,
			Message: "Unknown draft revision",
		}
	}

	if err != nil {
		return publishedArea{}, internalError()
	}

	p.hub.NotifyAll(
		jsonrpc.NewNotification(
			websocket.ActiveAreaChanged,
			map[string]int64{
				"versionId": version.ID,
			},
		),
	)

	return publishedArea{
		ID:              version.ID,
		Revision:        target.Revision,
		OffsetX:         version.OffsetX,
		OffsetY:         version.OffsetY,
		RotationRadians: version.RotationRadians,
		PublishedAt:     version.PublishedAt.Time,
	}, nil
}
