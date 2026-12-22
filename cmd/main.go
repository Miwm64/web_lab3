package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Miwm64/web_lab3/internal/api"
	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/internal/csrf"
	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/frontend"
	"github.com/Miwm64/web_lab3/internal/proxy"
	"github.com/Miwm64/web_lab3/internal/service"
	"github.com/Miwm64/web_lab3/internal/websocket"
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	csrfProtection, err := csrf.New([]byte(os.Getenv("CSRF_SECRET")))
	if err != nil {
		return err
	}

	pool, err := openDatabase(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()

	sessions := auth.NewSessions(db.New(pool))
	areas := service.NewAreas(pool)
	handler := &api.Handler{
		Accounts: service.NewAccounts(pool),
		Areas:    areas,
		Hits:     service.NewHits(pool),
		Sessions: sessions,
		Hub:      websocket.NewHub(),
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(http.NewCrossOriginProtection().Handler)

	assets := http.FileServer(http.Dir("web/static"))
	frontend.RegisterRoutes(r, sessions)
	r.Handle("/static/*", http.StripPrefix("/static/", assets))
	r.Get("/ws", handler.HandleWebSocket)

	r.Mount("/api", handler.Controller(csrfProtection))

	if token := os.Getenv("LAB4_GATEWAY_TOKEN"); token != "" {
		gateway, err := proxy.NewLab4(os.Getenv("LAB4_URL"), token)
		if err != nil {
			return err
		}
		lab4 := r.With(sessions.RequireSession(false), csrfProtection.FormHandler)
		home := func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/lab4/reports", http.StatusSeeOther)
		}
		lab4.Get("/lab4", home)
		lab4.Get("/lab4/", home)
		lab4.Handle("/lab4/*", gateway)
	}

	server := &http.Server{
		Addr:              ":4000",
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	servers := []*http.Server{server}
	if token := os.Getenv("LAB3_INTERNAL_TOKEN"); token != "" {
		private := &http.Server{
			Addr:              ":4001",
			Handler:           http.TimeoutHandler(api.PrivateAreaRouter(areas, token), 5*time.Second, "Area API timed out"),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      15 * time.Second,
			IdleTimeout:       60 * time.Second,
		}
		servers = append(servers, private)
	}

	return serve(ctx, servers)
}

func serve(ctx context.Context, servers []*http.Server) error {
	serveErrors := make(chan error, len(servers))
	for _, server := range servers {
		go func() {
			err := server.ListenAndServe()
			if !errors.Is(err, http.ErrServerClosed) {
				serveErrors <- fmt.Errorf("listen %s: %w", server.Addr, err)
			}
		}()
	}

	var err error
	select {
	case err = <-serveErrors:
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	shutdownErrors := make(chan error, len(servers))
	for _, server := range servers {
		go func() {
			shutdownErr := server.Shutdown(shutdownCtx)
			if shutdownErr != nil {
				shutdownErr = errors.Join(shutdownErr, server.Close())
			}
			shutdownErrors <- shutdownErr
		}()
	}
	for range servers {
		err = errors.Join(err, <-shutdownErrors)
	}
	return err
}

func openDatabase(ctx context.Context) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	if err := migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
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
