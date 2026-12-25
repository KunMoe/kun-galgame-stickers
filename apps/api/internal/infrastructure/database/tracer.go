package database

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const slowQuery = 200 * time.Millisecond

// queryTracer is the only place a database error's cause is recorded: the
// services answer callers with "failed to load pack" and nothing more. It logs
// the statement, never its arguments, which carry user text.
type queryTracer struct{}

type tracedQuery struct {
	name  string
	start time.Time
}

type tracerKey struct{}

func (queryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, tracerKey{}, tracedQuery{name: queryName(data.SQL), start: time.Now()})
}

func (queryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	query, ok := ctx.Value(tracerKey{}).(tracedQuery)
	if !ok {
		return
	}
	elapsed := time.Since(query.start)
	switch {
	case errors.Is(data.Err, context.Canceled):
		// The caller went away; that is not a fault of the query.
	case data.Err != nil:
		slog.Error("query failed", "query", query.name, "elapsed", elapsed.String(), "error", data.Err)
	case elapsed > slowQuery:
		slog.Warn("slow query", "query", query.name, "elapsed", elapsed.String())
	default:
		slog.Debug("query", "query", query.name, "elapsed", elapsed.String(), "tag", data.CommandTag.String())
	}
}

// queryName reads the `-- name: GetPack :one` line sqlc leads every statement
// with, and falls back to the statement itself for the ones pgx issues.
func queryName(sql string) string {
	rest, found := strings.CutPrefix(sql, "-- name: ")
	if !found {
		return sql
	}
	name, _, _ := strings.Cut(rest, " ")
	return name
}
