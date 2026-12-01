package api

import (
	"context"
	"encoding/csv"
	"net/http"
	"strconv"
	"time"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/jackc/pgx/v5"
)

const csvBatchSize = 1000

func (p *Handler) HandleCSVExport(w http.ResponseWriter, r *http.Request) {
	user, _, rpcErr := p.authenticate(r)
	if rpcErr != nil {
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	if user == nil {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	ctx := r.Context()

	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}
	defer func(tx pgx.Tx, ctx context.Context) {
		_ = tx.Rollback(ctx)
	}(tx, ctx)

	queries := p.queries.WithTx(tx)

	query := db.ListUserHitsParams{
		UserID:      user.ID,
		PageSize:    csvBatchSize,
		OldestFirst: false,
	}

	hits, err := queries.ListUserHits(ctx, query)
	if err != nil {
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="history.csv"`)
	w.Header().Set("Cache-Control", "no-store")

	writer := csv.NewWriter(w)

	if err := writer.Write([]string{
		"id",
		"area_version_id",
		"x",
		"y",
		"r",
		"is_hit",
		"checked_at",
	}); err != nil {
		panic(http.ErrAbortHandler)
	}

	for {
		for _, hit := range hits {
			err := writer.Write([]string{
				strconv.FormatInt(hit.ID, 10),
				strconv.FormatInt(hit.AreaVersionID, 10),
				strconv.FormatFloat(hit.X, 'f', -1, 64),
				strconv.FormatFloat(hit.Y, 'f', -1, 64),
				strconv.FormatFloat(hit.R, 'f', -1, 64),
				strconv.FormatBool(hit.IsHit),
				hit.CheckedAt.Time.UTC().Format(time.RFC3339Nano),
			})
			if err != nil {
				panic(http.ErrAbortHandler)
			}
		}

		writer.Flush()
		if writer.Error() != nil {
			panic(http.ErrAbortHandler)
		}

		if err := http.NewResponseController(w).Flush(); err != nil {
			panic(http.ErrAbortHandler)
		}

		if len(hits) < csvBatchSize {
			break
		}

		query.PageOffset += csvBatchSize

		hits, err = queries.ListUserHits(ctx, query)
		if err != nil {
			panic(http.ErrAbortHandler)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		panic(http.ErrAbortHandler)
	}
}
