package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/Miwm64/web_lab3/internal/api"
	"github.com/Miwm64/web_lab3/internal/csrf"
	"github.com/Miwm64/web_lab3/internal/frontend"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	csrfProtection, err := csrf.New([]byte(os.Getenv("CSRF_SECRET")))
	if err != nil {
		return err
	}

	handler, cleanup, err := createHandler(context.Background())
	if err != nil {
		return err
	}
	defer cleanup()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(http.NewCrossOriginProtection().Handler)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/index.html")
	})

	assets := http.FileServer(http.Dir("web/static"))
	frontend.RegisterRoutes(r)
	r.Handle("/static/*", http.StripPrefix("/static/", assets))
	r.Get("/ws", handler.HandleWebSocket)

	r.Get("/api/csrf", csrfProtection.HandleToken)
	r.Get("/api/history/export", handler.HandleCSVExport)

	r.With(csrfProtection.Handler).Post("/api", handler.HandleAPI)

	return http.ListenAndServe(":4000", r)
}

func createHandler(ctx context.Context) (*api.Handler, func(), error) {
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, nil, err
	}

	if err := migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, nil, err
	}

	return api.New(pool), pool.Close, nil
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	db := stdlib.OpenDBFromPool(pool)
	defer func(db *sql.DB) {
		_ = db.Close()
	}(db)

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	const dir = "db/migrations"
	raw, set := os.LookupEnv("MIGRATION_TARGET")
	if !set {
		return goose.UpContext(ctx, db, dir)
	}

	target, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || target < 0 {
		return fmt.Errorf("invalid MIGRATION_TARGET %q: expected a non-negative integer", raw)
	}

	current, err := goose.GetDBVersionContext(ctx, db)
	if err != nil {
		return err
	}

	switch {
	case current < target:
		return goose.UpToContext(ctx, db, dir, target)
	case current > target:
		return goose.DownToContext(ctx, db, dir, target)
	default:
		return nil
	}
}
