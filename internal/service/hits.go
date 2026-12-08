package service

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Hits struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewHits(pool *pgxpool.Pool) *Hits {
	return &Hits{pool: pool, queries: db.New(pool)}
}

const (
	maxBatchSize    = 500
	DefaultPageSize = 50
	maxPageSize     = 200
)

type Point struct {
	X *float64 `json:"x"`
	Y *float64 `json:"y"`
	R *float64 `json:"r"`
}

type PointCheck struct {
	Point
	ExpectedAreaVersionID *int64 `json:"expectedAreaVersionId,omitempty"`
}

var ErrAreaChanged = errors.New("active area version changed")

func (p Point) valid() bool {
	return p.X != nil && *p.X >= -5 && *p.X <= 3 && *p.X == math.Trunc(*p.X) &&
		p.Y != nil && *p.Y >= -3 && *p.Y <= 3 &&
		p.R != nil && *p.R >= 1 && *p.R <= 4
}

type Hit struct {
	ID            int64     `json:"id"`
	AreaVersionID int64     `json:"areaVersionId"`
	X             float64   `json:"x"`
	Y             float64   `json:"y"`
	R             float64   `json:"r"`
	IsHit         bool      `json:"isHit"`
	CheckedAt     time.Time `json:"checkedAt"`
}

type BatchResult struct {
	AreaVersionID int64  `json:"areaVersionId"`
	Results       []bool `json:"results"`
}

type HistoryFilter struct {
	AreaVersionID *int64     `json:"areaVersionId"`
	IsHit         *bool      `json:"isHit"`
	CheckedFrom   *time.Time `json:"checkedFrom"`
	CheckedUntil  *time.Time `json:"checkedUntil"`
	OldestFirst   bool       `json:"oldestFirst"`
	PageSize      int32      `json:"pageSize"`
	PageOffset    int32      `json:"pageOffset"`
}

type HistoryPage struct {
	Hits       []Hit `json:"hits"`
	PageSize   int32 `json:"pageSize"`
	PageOffset int32 `json:"pageOffset"`
	HasMore    bool  `json:"hasMore"`
}

func toHitResult(hit db.Hit) Hit {
	return Hit{
		ID:            hit.ID,
		AreaVersionID: hit.AreaVersionID,
		X:             hit.X,
		Y:             hit.Y,
		R:             hit.R,
		IsHit:         hit.IsHit,
		CheckedAt:     hit.CheckedAt.Time,
	}
}

func (s *Hits) Check(ctx context.Context, userID int64, key string, point PointCheck) (*Hit, bool, error) {
	return recordHitRequest(ctx, s, userID, key, "checkHit", point, func(q *db.Queries) (*Hit, error) {
		return checkPoint(ctx, q, userID, point)
	})
}

func checkPoint(ctx context.Context, q *db.Queries, userID int64, point PointCheck) (*Hit, error) {
	expected := point.ExpectedAreaVersionID
	if !point.valid() || (expected != nil && *expected <= 0) {
		return nil, ErrInvalidParams
	}
	area, err := activeArea(ctx, q)
	if err != nil {
		return nil, err
	}
	if expected != nil && *expected != area.ID {
		return nil, ErrAreaChanged
	}

	hit, err := q.AddHit(ctx, db.AddHitParams{
		UserID:        userID,
		AreaVersionID: area.ID,
		X:             *point.X,
		Y:             *point.Y,
		R:             *point.R,
		IsHit:         area.Contains(*point.X, *point.Y, *point.R),
	})

	if err != nil {
		return nil, err
	}

	result := toHitResult(hit)
	return &result, nil
}

func (s *Hits) CheckBatch(ctx context.Context, userID int64, key string, points []Point) (*BatchResult, bool, error) {
	return recordHitRequest(ctx, s, userID, key, "checkBatchHit", points, func(q *db.Queries) (*BatchResult, error) {
		return checkPoints(ctx, q, userID, points)
	})
}

func checkPoints(ctx context.Context, q *db.Queries, userID int64, points []Point) (*BatchResult, error) {
	if len(points) == 0 || len(points) > maxBatchSize {
		return nil, ErrInvalidParams
	}

	for _, point := range points {
		if !point.valid() {
			return nil, ErrInvalidParams
		}
	}

	area, err := activeArea(ctx, q)
	if err != nil {
		return nil, err
	}

	rows := make([]db.AddHitsParams, len(points))
	results := make([]bool, len(points))

	for i, point := range points {
		results[i] = area.Contains(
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

	count, err := q.AddHits(ctx, rows)
	if err != nil {
		return nil, err
	}
	if count != int64(len(rows)) {
		return nil, errors.New("incomplete hit batch")
	}

	return &BatchResult{
		AreaVersionID: area.ID,
		Results:       results,
	}, nil
}

func (s *Hits) History(ctx context.Context, userID int64, request HistoryFilter) (*HistoryPage, error) {
	if request.PageSize <= 0 ||
		request.PageSize > maxPageSize ||
		request.PageOffset < 0 {
		return nil, ErrInvalidParams
	}

	if request.AreaVersionID != nil &&
		*request.AreaVersionID <= 0 {
		return nil, ErrInvalidParams
	}

	if request.CheckedFrom != nil &&
		request.CheckedUntil != nil &&
		!request.CheckedFrom.Before(*request.CheckedUntil) {
		return nil, ErrInvalidParams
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

	hits, err := s.queries.ListUserHits(ctx, query)
	if err != nil {
		return nil, err
	}

	hasMore := len(hits) > int(request.PageSize)
	if hasMore {
		hits = hits[:request.PageSize]
	}

	results := make([]Hit, len(hits))

	for i, hit := range hits {
		results[i] = toHitResult(hit)
	}

	return &HistoryPage{
		Hits:       results,
		PageSize:   request.PageSize,
		PageOffset: request.PageOffset,
		HasMore:    hasMore,
	}, nil
}

// ExportHistory reads every page from the same snapshot, including an empty first page.
func (s *Hits) ExportHistory(ctx context.Context, userID int64, writePage func([]db.Hit) error) error {
	const pageSize = 1000
	return pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		queries := s.queries.WithTx(tx)
		query := db.ListUserHitsParams{UserID: userID, PageSize: pageSize}
		for {
			hits, err := queries.ListUserHits(ctx, query)
			if err != nil {
				return err
			}
			if err := writePage(hits); err != nil {
				return err
			}
			if len(hits) < pageSize {
				return nil
			}
			query.PageOffset += pageSize
		}
	})
}
