package api

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
	"github.com/Miwm64/web_lab3/internal/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	maxBatchSize    = 1000
	defaultPageSize = 50
	maxPageSize     = 200
)

type pointParams struct {
	X *float64 `json:"x"`
	Y *float64 `json:"y"`
	R *float64 `json:"r"`
}

func (p pointParams) valid() bool {
	return p.X != nil && *p.X >= -5 && *p.X <= 3 && *p.X == math.Trunc(*p.X) &&
		p.Y != nil && *p.Y >= -3 && *p.Y <= 3 &&
		p.R != nil && *p.R >= 1 && *p.R <= 4
}

type areaGeometry struct {
	ID              int64     `json:"id"`
	OffsetX         float64   `json:"offsetX"`
	OffsetY         float64   `json:"offsetY"`
	RotationRadians float64   `json:"rotationRadians"`
	PublishedAt     time.Time `json:"publishedAt"`
}

func (a areaGeometry) contains(x, y, r float64) bool {
	x -= a.OffsetX
	y -= a.OffsetY

	sin, cos := math.Sincos(a.RotationRadians)

	return checkHit(
		cos*x+sin*y,
		cos*y-sin*x,
		r,
	)
}

type hitResult struct {
	ID            int64     `json:"id"`
	AreaVersionID int64     `json:"areaVersionId"`
	X             float64   `json:"x"`
	Y             float64   `json:"y"`
	R             float64   `json:"r"`
	IsHit         bool      `json:"isHit"`
	CheckedAt     time.Time `json:"checkedAt"`
}

type batchHitResult struct {
	AreaVersionID int64  `json:"areaVersionId"`
	Results       []bool `json:"results"`
}

type historyParams struct {
	AreaVersionID *int64     `json:"areaVersionId"`
	IsHit         *bool      `json:"isHit"`
	CheckedFrom   *time.Time `json:"checkedFrom"`
	CheckedUntil  *time.Time `json:"checkedUntil"`
	OldestFirst   bool       `json:"oldestFirst"`
	PageSize      int32      `json:"pageSize"`
	PageOffset    int32      `json:"pageOffset"`
}

type historyResult struct {
	Hits       []hitResult `json:"hits"`
	PageSize   int32       `json:"pageSize"`
	PageOffset int32       `json:"pageOffset"`
	HasMore    bool        `json:"hasMore"`
}

func toHitResult(hit db.Hit) hitResult {
	return hitResult{
		ID:            hit.ID,
		AreaVersionID: hit.AreaVersionID,
		X:             hit.X,
		Y:             hit.Y,
		R:             hit.R,
		IsHit:         hit.IsHit,
		CheckedAt:     hit.CheckedAt.Time,
	}
}

func (p *Handler) handleLoadActiveArea(
	ctx context.Context,
) (*areaGeometry, *jsonrpc.Error) {
	area, err := p.queries.GetActiveAreaVersion(ctx)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &jsonrpc.Error{
			Code:    jsonrpc.CodeNoPublishedArea,
			Message: "No published area",
		}
	}

	if err != nil {
		return nil, internalError()
	}

	return &areaGeometry{
		ID:              area.ID,
		OffsetX:         area.OffsetX,
		OffsetY:         area.OffsetY,
		RotationRadians: area.RotationRadians,
		PublishedAt:     area.PublishedAt.Time,
	}, nil
}

func (p *Handler) handleLoadAreaVersion(
	ctx context.Context,
	params json.RawMessage,
) (*areaGeometry, *jsonrpc.Error) {
	var request struct {
		ID int64 `json:"id"`
	}

	if err := json.Unmarshal(params, &request); err != nil ||
		request.ID <= 0 {
		return nil, invalidParams()
	}

	area, err := p.queries.GetAreaVersion(ctx, request.ID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &jsonrpc.Error{
			Code:    jsonrpc.CodeAreaVersionMissing,
			Message: "Area version not found",
		}
	}

	if err != nil {
		return nil, internalError()
	}

	return &areaGeometry{
		ID:              area.ID,
		OffsetX:         area.OffsetX,
		OffsetY:         area.OffsetY,
		RotationRadians: area.RotationRadians,
		PublishedAt:     area.PublishedAt.Time,
	}, nil
}

func (p *Handler) handleCheckHit(
	ctx context.Context,
	userID int64,
	params json.RawMessage,
) (*hitResult, *jsonrpc.Error) {
	var point pointParams

	if err := json.Unmarshal(params, &point); err != nil || !point.valid() {
		return nil, invalidParams()
	}

	area, rpcErr := p.handleLoadActiveArea(ctx)
	if rpcErr != nil {
		return nil, rpcErr
	}

	hit, err := p.queries.AddHit(ctx, db.AddHitParams{
		UserID:        userID,
		AreaVersionID: area.ID,
		X:             *point.X,
		Y:             *point.Y,
		R:             *point.R,
		IsHit:         area.contains(*point.X, *point.Y, *point.R),
	})

	if err != nil {
		return nil, internalError()
	}

	p.hub.NotifyUser(
		userID,
		jsonrpc.NewNotification(websocket.HistoryChanged, nil),
	)

	result := toHitResult(hit)
	return &result, nil
}

func (p *Handler) handleCheckBatchHit(
	ctx context.Context,
	userID int64,
	params json.RawMessage,
) (*batchHitResult, *jsonrpc.Error) {
	var request struct {
		Points []pointParams `json:"points"`
	}

	if err := json.Unmarshal(params, &request); err != nil ||
		len(request.Points) == 0 ||
		len(request.Points) > maxBatchSize {
		return nil, invalidParams()
	}

	for _, point := range request.Points {
		if !point.valid() {
			return nil, invalidParams()
		}
	}

	area, rpcErr := p.handleLoadActiveArea(ctx)
	if rpcErr != nil {
		return nil, rpcErr
	}

	rows := make([]db.AddHitsParams, len(request.Points))
	results := make([]bool, len(request.Points))

	for i, point := range request.Points {
		results[i] = area.contains(
			*point.X,
			*point.Y,
			*point.R,
		)

		rows[i] = db.AddHitsParams{
			UserID:        userID,
			AreaVersionID: area.ID,
			X:             *point.X,
			Y:             *point.Y,
			R:             *point.R,
			IsHit:         results[i],
		}
	}

	count, err := p.queries.AddHits(ctx, rows)
	if err != nil || count != int64(len(rows)) {
		return nil, internalError()
	}

	p.hub.NotifyUser(
		userID,
		jsonrpc.NewNotification(websocket.HistoryChanged, nil),
	)

	return &batchHitResult{
		AreaVersionID: area.ID,
		Results:       results,
	}, nil
}

func (p *Handler) handleGetHistory(
	ctx context.Context,
	userID int64,
	params json.RawMessage,
) (*historyResult, *jsonrpc.Error) {
	request := historyParams{
		PageSize: defaultPageSize,
	}

	if len(params) > 0 {
		if err := json.Unmarshal(params, &request); err != nil {
			return nil, invalidParams()
		}
	}

	if request.PageSize <= 0 ||
		request.PageSize > maxPageSize ||
		request.PageOffset < 0 {
		return nil, invalidParams()
	}

	if request.AreaVersionID != nil &&
		*request.AreaVersionID <= 0 {
		return nil, invalidParams()
	}

	if request.CheckedFrom != nil &&
		request.CheckedUntil != nil &&
		!request.CheckedFrom.Before(*request.CheckedUntil) {
		return nil, invalidParams()
	}

	query := db.ListUserHitsParams{
		UserID:      userID,
		OldestFirst: request.OldestFirst,
		PageSize:    request.PageSize + 1,
		PageOffset:  request.PageOffset,
	}

	if request.AreaVersionID != nil {
		query.AreaVersionID = pgtype.Int8{
			Int64: *request.AreaVersionID,
			Valid: true,
		}
	}

	if request.IsHit != nil {
		query.IsHit = pgtype.Bool{
			Bool:  *request.IsHit,
			Valid: true,
		}
	}

	if request.CheckedFrom != nil {
		query.CheckedFrom = pgtype.Timestamptz{
			Time:  *request.CheckedFrom,
			Valid: true,
		}
	}

	if request.CheckedUntil != nil {
		query.CheckedUntil = pgtype.Timestamptz{
			Time:  *request.CheckedUntil,
			Valid: true,
		}
	}

	hits, err := p.queries.ListUserHits(ctx, query)
	if err != nil {
		return nil, internalError()
	}

	hasMore := len(hits) > int(request.PageSize)
	if hasMore {
		hits = hits[:request.PageSize]
	}

	results := make([]hitResult, len(hits))

	for i, hit := range hits {
		results[i] = toHitResult(hit)
	}

	return &historyResult{
		Hits:       results,
		PageSize:   request.PageSize,
		PageOffset: request.PageOffset,
		HasMore:    hasMore,
	}, nil
}
