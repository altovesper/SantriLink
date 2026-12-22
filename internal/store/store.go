// Package store opens the database and runs every request inside a
// transaction that carries the pesantren, the user and their role, so the
// row-level security policies in migrations/00002_rls.sql apply.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/altovesper/santrilink/internal/store/sqlc"
	"github.com/altovesper/santrilink/migrations"
)

// Store holds the pool the app role connects with.
type Store struct {
	Pool *pgxpool.Pool
	// Now, when set, is the locked demo clock passed to app.now.
	Now time.Time
}

// Migrate applies pending migrations as the owner role.
func Migrate(ctx context.Context, ownerURL string) error {
	db, err := sql.Open("pgx", ownerURL)
	if err != nil {
		return err
	}
	defer db.Close()
	goose.SetBaseFS(migrations.FS)
	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.UpContext(ctx, db, ".")
}

var _ = stdlib.GetDefaultDriver

// Open connects with the given URL, which should name santrilink_app.
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database tidak bisa dihubungi: %w", err)
	}
	return &Store{Pool: pool}, nil
}

// Scope is who is asking. A zero UserID is allowed for login lookups.
type Scope struct {
	Pesantren uuid.UUID
	User      uuid.UUID
	Role      string
}

// ErrNoScope stops a query that would run with no pesantren set.
var ErrNoScope = errors.New("store: no pesantren in scope")

// Tx runs fn in one transaction with the scope set for RLS.
func (s *Store) Tx(ctx context.Context, sc Scope, fn func(q *sqlc.Queries, tx pgx.Tx) error) error {
	if sc.Pesantren == uuid.Nil {
		return ErrNoScope
	}
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		user := ""
		if sc.User != uuid.Nil {
			user = sc.User.String()
		}
		now := ""
		if !s.Now.IsZero() {
			now = s.Now.Format(time.RFC3339)
		}
		if _, err := tx.Exec(ctx,
			`select set_config('app.pesantren_id', $1, true), set_config('app.user_id', $2, true),
			        set_config('app.role', $3, true), set_config('app.now', $4, true)`,
			sc.Pesantren.String(), user, sc.Role, now); err != nil {
			return err
		}
		return fn(sqlc.New(tx), tx)
	})
}

// Unscoped runs fn with no tenant: only the security definer lookups
// return anything.
func (s *Store) Unscoped(ctx context.Context, fn func(q *sqlc.Queries) error) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error { return fn(sqlc.New(tx)) })
}

// Clock returns the demo clock when locked, otherwise the real time.
func (s *Store) Clock() time.Time {
	if !s.Now.IsZero() {
		return s.Now
	}
	return time.Now()
}

// Pesantren is the public face of a tenant, found by slug before login.
type Pesantren struct {
	ID       uuid.UUID
	Name     string
	Timezone string
}

// PesantrenBySlug looks a tenant up through the security definer function,
// the only read allowed without a scope.
func (s *Store) PesantrenBySlug(ctx context.Context, slug string) (Pesantren, error) {
	var p Pesantren
	err := s.Pool.QueryRow(ctx, `select id, name, timezone from app_pesantren_by_slug($1)`, slug).
		Scan(&p.ID, &p.Name, &p.Timezone)
	return p, err
}
