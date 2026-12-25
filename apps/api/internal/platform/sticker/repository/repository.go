// Package repository is the sticker domain's data access. The queries are SQL
// files under queries/, compiled to Go in db/ by sqlc; what is written by hand
// here is only what one statement cannot say -- the transactions, and the
// shapes a caller wants a result set folded into.
package repository

import (
	"context"
	"errors"
	"slices"
	"strings"

	"kun-galgame-sticker-api/internal/platform/sticker/repository/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// ErrNotFound is what a single-row query answers when there is no row.
	ErrNotFound        = pgx.ErrNoRows
	ErrStickerLimit    = errors.New("sticker limit reached")
	ErrReorderMismatch = errors.New("reorder list does not match the pack")
)

// Repository embeds the generated queries, so a caller reaches a plain
// statement directly and only the composed operations below are methods of its
// own.
type Repository struct {
	*db.Queries
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{Queries: db.New(pool), pool: pool}
}

func (r *Repository) inTx(ctx context.Context, fn func(*db.Queries) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error { return fn(r.WithTx(tx)) })
}

// Contains builds the ILIKE pattern for a substring match, and nil -- no
// filter -- for an empty query.
func Contains(query string) *string {
	if query == "" {
		return nil
	}
	pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(query) + "%"
	return &pattern
}

// OrNull turns a filter's zero value into the NULL that means "not filtered".
func OrNull[T comparable](value T) *T {
	var zero T
	if value == zero {
		return nil
	}
	return &value
}

func sameMembers[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	seen := make(map[T]bool, len(a))
	for _, item := range a {
		seen[item] = true
	}
	return len(seen) == len(a) && !slices.ContainsFunc(b, func(item T) bool {
		known := seen[item]
		delete(seen, item)
		return !known
	})
}
