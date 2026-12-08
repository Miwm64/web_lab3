package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/jackc/pgx/v5"
)

var ErrIdempotencyConflict = errors.New("idempotency key used for a different request")

func recordHitRequest[T any](ctx context.Context, hits *Hits, userID int64, key, method string,
	params any, write func(*db.Queries) (*T, error),
) (*T, bool, error) {
	if key == "" {
		result, err := write(hits.queries)
		return result, err == nil, err
	}
	if len(key) > 255 {
		return nil, false, ErrInvalidParams
	}

	payload, err := json.Marshal(struct {
		Method string
		Params any
	}{method, params})
	if err != nil {
		return nil, false, ErrInvalidParams
	}
	hash := sha256.Sum256(payload)
	var result *T
	var created bool
	err = pgx.BeginTxFunc(ctx, hits.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		q := hits.queries.WithTx(tx)
		inserted, err := q.ReserveHitRequest(ctx, db.ReserveHitRequestParams{
			UserID: userID, Key: key, RequestHash: hash[:],
		})
		if err != nil {
			return err
		}
		if inserted == 0 {
			prior, err := q.GetHitRequest(ctx, db.GetHitRequestParams{UserID: userID, Key: key})
			if err != nil {
				return err
			}
			if !bytes.Equal(prior.RequestHash, hash[:]) {
				return ErrIdempotencyConflict
			}
			return json.Unmarshal(prior.Response, &result)
		}

		result, err = write(q)
		if err != nil {
			return err
		}
		response, err := json.Marshal(result)
		if err != nil {
			return err
		}
		created = true
		return q.CompleteHitRequest(ctx, db.CompleteHitRequestParams{
			UserID: userID, Key: key, Response: response,
		})
	})
	if err != nil {
		return nil, false, fmt.Errorf("record hit transaction: %w", err)
	}
	return result, created, nil
}
