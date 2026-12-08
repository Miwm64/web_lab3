package logging

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgconn"
)

func Failure(ctx context.Context, operation string, err error) {
	level := slog.LevelError
	if errors.Is(err, context.Canceled) || ctx.Err() == context.Canceled {
		level = slog.LevelInfo
	} else if errors.Is(err, context.DeadlineExceeded) {
		level = slog.LevelWarn
	}

	attrs := []slog.Attr{slog.String("operation", operation), slog.String("error", err.Error())}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		attrs = append(attrs, slog.String("sqlstate", pgErr.Code))
		if pgErr.ConstraintName != "" {
			attrs = append(attrs, slog.String("constraint", pgErr.ConstraintName))
		}
	}
	slog.LogAttrs(ctx, level, "operation failed", attrs...)
}
