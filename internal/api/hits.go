package api

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"time"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/jsonrpc"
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
	return p.X != nil && p.Y != nil &&
		p.R != nil && *p.R > 0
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

func hitInternalError() *jsonrpc.Error {
	return &jsonrpc.Error{
		Code:    jsonrpc.CodeInternalError,
		Message: "Internal error",
	}
}

func hitInvalidParams() *jsonrpc.Error {
	return &jsonrpc.Error{
		Code:    jsonrpc.CodeInvalidParams,
		Message: "Invalid params",
	}
}

func (p *Handler) requireHitUser(
	r *http.Request,
) (int64, *jsonrpc.Error) {
	user, err := p.userForRequest(r)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, &jsonrpc.Error{
			Code:    jsonrpc.CodeAuthenticationRequired,
			Message: "Authentication required",
		}
	}

	if err != nil {
		return 0, hitInternalError()
	}

	return user.ID, nil
}

func (p *Handler) activeArea(
	r *http.Request,
) (*areaGeometry, *jsonrpc.Error) {
	area, err := p.queries.GetActiveAreaVersion(r.Context())

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &jsonrpc.Error{
			Code:    -32020,
			Message: "No published area",
		}
	}

	if err != nil {
		return nil, hitInternalError()
	}

	return &areaGeometry{
		ID:              area.ID,
		OffsetX:         area.OffsetX,
		OffsetY:         area.OffsetY,
		RotationRadians: area.RotationRadians,
		PublishedAt:     area.PublishedAt.Time,
	}, nil
}

func (p *Handler) handleLoadActiveArea(
	r *http.Request,
) (*areaGeometry, *jsonrpc.Error) {
	if _, rpcErr := p.requireHitUser(r); rpcErr != nil {
		return nil, rpcErr
	}

	return p.activeArea(r)
}

func (p *Handler) handleLoadAreaVersion(
	r *http.Request,
	params json.RawMessage,
) (*areaGeometry, *jsonrpc.Error) {
	if _, rpcErr := p.requireHitUser(r); rpcErr != nil {
		return nil, rpcErr
	}

	var request struct {
		ID int64 `json:"id"`
	}

	if err := json.Unmarshal(params, &request); err != nil ||
		request.ID <= 0 {
		return nil, hitInvalidParams()
	}

	area, err := p.queries.GetAreaVersion(
		r.Context(),
		request.ID,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &jsonrpc.Error{
			Code:    -32021,
			Message: "Area version not found",
		}
	}

	if err != nil {
		return nil, hitInternalError()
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
	r *http.Request,
	params json.RawMessage,
) (*hitResult, *jsonrpc.Error) {
	userID, rpcErr := p.requireHitUser(r)
	if rpcErr != nil {
		return nil, rpcErr
	}

	var point pointParams
	if err := json.Unmarshal(params, &point); err != nil ||
		!point.valid() {
		return nil, hitInvalidParams()
	}

	area, rpcErr := p.activeArea(r)
	if rpcErr != nil {
		return nil, rpcErr
	}

	hit, err := p.queries.AddHit(r.Context(), db.AddHitParams{
		UserID:        userID,
		AreaVersionID: area.ID,
		X:             *point.X,
		Y:             *point.Y,
		R:             *point.R,
		IsHit:         area.contains(*point.X, *point.Y, *point.R),
	})

	if err != nil {
		return nil, hitInternalError()
	}

	result := toHitResult(hit)
	return &result, nil
}

type batchHitResult struct {
	AreaVersionID int64  `json:"areaVersionId"`
	Results       []bool `json:"results"`
}

func (p *Handler) handleCheckBatchHit(
	r *http.Request,
	params json.RawMessage,
) (*batchHitResult, *jsonrpc.Error) {
	userID, rpcErr := p.requireHitUser(r)
	if rpcErr != nil {
		return nil, rpcErr
	}

	var request struct {
		Points []pointParams `json:"points"`
	}

	if err := json.Unmarshal(params, &request); err != nil ||
		len(request.Points) == 0 ||
		len(request.Points) > maxBatchSize {
		return nil, hitInvalidParams()
	}

	for _, point := range request.Points {
		if !point.valid() {
			return nil, hitInvalidParams()
		}
	}

	area, rpcErr := p.activeArea(r)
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

	count, err := p.queries.AddHits(r.Context(), rows)
	if err != nil || count != int64(len(rows)) {
		return nil, hitInternalError()
	}

	return &batchHitResult{
		AreaVersionID: area.ID,
		Results:       results,
	}, nil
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

func (p *Handler) handleGetHistory(
	r *http.Request,
	params json.RawMessage,
) (*historyResult, *jsonrpc.Error) {
	userID, rpcErr := p.requireHitUser(r)
	if rpcErr != nil {
		return nil, rpcErr
	}

	request := historyParams{
		PageSize: defaultPageSize,
	}

	if len(params) > 0 {
		if err := json.Unmarshal(params, &request); err != nil {
			return nil, hitInvalidParams()
		}
	}

	if request.PageSize <= 0 ||
		request.PageSize > maxPageSize ||
		request.PageOffset < 0 {
		return nil, hitInvalidParams()
	}

	if request.AreaVersionID != nil &&
		*request.AreaVersionID <= 0 {
		return nil, hitInvalidParams()
	}

	if request.CheckedFrom != nil &&
		request.CheckedUntil != nil &&
		!request.CheckedFrom.Before(*request.CheckedUntil) {
		return nil, hitInvalidParams()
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

	hits, err := p.queries.ListUserHits(r.Context(), query)
	if err != nil {
		return nil, hitInternalError()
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
