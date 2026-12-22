package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidParams      = errors.New("invalid params")
	ErrNoPublishedArea    = errors.New("no published area")
	ErrAreaVersionMissing = errors.New("area version not found")
	ErrStaleDraft         = errors.New("area draft changed")
	ErrUnknownDraft       = errors.New("unknown draft revision")
)

type Areas struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewAreas(pool *pgxpool.Pool) *Areas {
	return &Areas{pool: pool, queries: db.New(pool)}
}

func (s *Areas) Active(ctx context.Context) (*Area, error) {
	return activeArea(ctx, s.queries)
}

func (s *Areas) List(ctx context.Context) ([]Area, error) {
	rows, err := s.queries.ListAreaVersions(ctx)
	if err != nil {
		return nil, err
	}

	areas := make([]Area, len(rows))
	for i, row := range rows {
		areas[i] = Area{
			ID:              row.ID,
			OffsetX:         row.OffsetX,
			OffsetY:         row.OffsetY,
			RotationRadians: row.RotationRadians,
			PublishedAt:     row.PublishedAt.Time,
		}
	}
	return areas, nil
}

func activeArea(ctx context.Context, queries *db.Queries) (*Area, error) {
	area, err := queries.GetActiveAreaVersion(ctx)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNoPublishedArea
	}

	if err != nil {
		return nil, err
	}

	return &Area{
		ID:              area.ID,
		OffsetX:         area.OffsetX,
		OffsetY:         area.OffsetY,
		RotationRadians: area.RotationRadians,
		PublishedAt:     area.PublishedAt.Time,
	}, nil
}

func (s *Areas) Version(ctx context.Context, id int64) (*Area, error) {
	if id <= 0 {
		return nil, ErrInvalidParams
	}
	area, err := s.queries.GetAreaVersion(ctx, id)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrAreaVersionMissing
	}

	if err != nil {
		return nil, err
	}

	return &Area{
		ID:              area.ID,
		OffsetX:         area.OffsetX,
		OffsetY:         area.OffsetY,
		RotationRadians: area.RotationRadians,
		PublishedAt:     area.PublishedAt.Time,
	}, nil
}

type Draft struct {
	Revision        int64   `json:"revision"`
	OffsetX         float64 `json:"offsetX"`
	OffsetY         float64 `json:"offsetY"`
	RotationRadians float64 `json:"rotationRadians"`
}

type PublishedArea struct {
	ID              int64     `json:"id"`
	Revision        int64     `json:"revision"`
	OffsetX         float64   `json:"offsetX"`
	OffsetY         float64   `json:"offsetY"`
	RotationRadians float64   `json:"rotationRadians"`
	PublishedAt     time.Time `json:"publishedAt"`
}

func (s *Areas) Draft(ctx context.Context) (Draft, error) {
	draft, err := s.queries.GetLatestAreaDraft(ctx)
	if err != nil {
		return Draft{}, err
	}

	return Draft(draft), nil
}

type DraftEdit struct {
	ExpectedRevision int64    `json:"expectedRevision"`
	OffsetX          *float64 `json:"offsetX"`
	OffsetY          *float64 `json:"offsetY"`
	RotationRadians  *float64 `json:"rotationRadians"`
}

func (s *Areas) SaveDraft(ctx context.Context, edit DraftEdit) (Draft, error) {
	if edit.ExpectedRevision <= 0 ||
		edit.OffsetX == nil ||
		edit.OffsetY == nil ||
		edit.RotationRadians == nil {
		return Draft{}, ErrInvalidParams
	}

	draft, err := s.queries.SaveAreaDraft(ctx, db.SaveAreaDraftParams{
		ExpectedRevision: edit.ExpectedRevision,
		OffsetX:          *edit.OffsetX,
		OffsetY:          *edit.OffsetY,
		RotationRadians:  *edit.RotationRadians,
	})

	if errors.Is(err, pgx.ErrNoRows) {
		return Draft{}, ErrStaleDraft
	}

	if err != nil {
		return Draft{}, err
	}

	return Draft(draft), nil
}

func (s *Areas) PublishDraft(ctx context.Context, revision int64) (PublishedArea, error) {
	if revision <= 0 {
		return PublishedArea{}, ErrInvalidParams
	}
	var version db.PublishAreaDraftRow

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		queries := s.queries.WithTx(tx)

		if err := queries.LockAreaPublications(ctx); err != nil {
			return err
		}

		var err error
		version, err = queries.PublishAreaDraft(ctx, revision)
		return err
	})

	if errors.Is(err, pgx.ErrNoRows) {
		return PublishedArea{}, ErrUnknownDraft
	}

	if err != nil {
		return PublishedArea{}, fmt.Errorf("publish draft transaction: %w", err)
	}

	return PublishedArea{
		ID:              version.ID,
		Revision:        revision,
		OffsetX:         version.OffsetX,
		OffsetY:         version.OffsetY,
		RotationRadians: version.RotationRadians,
		PublishedAt:     version.PublishedAt.Time,
	}, nil
}
