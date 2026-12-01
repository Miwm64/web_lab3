package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/jackc/pgx/v5"
)

type areaDraft struct {
	Revision        int64   `json:"revision"`
	OffsetX         float64 `json:"offsetX"`
	OffsetY         float64 `json:"offsetY"`
	RotationRadians float64 `json:"rotationRadians"`
}

func (p *Handler) handleGetAreaDraft(r *http.Request) (areaDraft, *jsonrpc.Error) {
	if _, rpcErr := p.requireAdmin(r); rpcErr != nil {
		return areaDraft{}, rpcErr
	}
	draft, err := p.queries.GetLatestAreaDraft(r.Context())
	if err != nil {
		return areaDraft{}, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	return areaDraft(draft), nil
}

func (p *Handler) handleSaveAreaDraft(r *http.Request, params json.RawMessage) (areaDraft, *jsonrpc.Error) {
	if _, rpcErr := p.requireAdmin(r); rpcErr != nil {
		return areaDraft{}, rpcErr
	}
	var edit struct {
		ExpectedRevision int64    `json:"expectedRevision"`
		OffsetX          *float64 `json:"offsetX"`
		OffsetY          *float64 `json:"offsetY"`
		RotationRadians  *float64 `json:"rotationRadians"`
	}
	if err := json.Unmarshal(params, &edit); err != nil || edit.ExpectedRevision <= 0 ||
		edit.OffsetX == nil || edit.OffsetY == nil || edit.RotationRadians == nil {
		return areaDraft{}, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Invalid params"}
	}
	draft, err := p.queries.SaveAreaDraft(r.Context(), db.SaveAreaDraftParams{
		ExpectedRevision: edit.ExpectedRevision,
		OffsetX:          *edit.OffsetX, OffsetY: *edit.OffsetY, RotationRadians: *edit.RotationRadians,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return areaDraft{}, &jsonrpc.Error{Code: jsonrpc.CodeStaleAreaDraft, Message: "Area draft changed. Reload before saving."}
	}
	if err != nil {
		return areaDraft{}, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	return areaDraft(draft), nil
}

type publishedArea struct {
	ID              int64     `json:"id"`
	Revision        int64     `json:"revision"`
	OffsetX         float64   `json:"offsetX"`
	OffsetY         float64   `json:"offsetY"`
	RotationRadians float64   `json:"rotationRadians"`
	PublishedAt     time.Time `json:"publishedAt"`
}

func (p *Handler) handlePublishAreaDraft(r *http.Request, params json.RawMessage) (publishedArea, *jsonrpc.Error) {
	if _, rpcErr := p.requireAdmin(r); rpcErr != nil {
		return publishedArea{}, rpcErr
	}
	var target struct {
		Revision int64 `json:"revision"`
	}
	if err := json.Unmarshal(params, &target); err != nil || target.Revision <= 0 {
		return publishedArea{}, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Invalid params"}
	}
	ctx := r.Context()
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
		return publishedArea{}, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "Unknown draft revision"}
	}
	if err != nil {
		return publishedArea{}, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "Internal error"}
	}
	return publishedArea{
		ID: version.ID, Revision: target.Revision, PublishedAt: version.PublishedAt.Time,
		OffsetX: version.OffsetX, OffsetY: version.OffsetY, RotationRadians: version.RotationRadians,
	}, nil
}
