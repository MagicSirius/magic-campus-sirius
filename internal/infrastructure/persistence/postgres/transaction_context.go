package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type transactionContextKey struct{}

type queryRower interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

type execer interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

type transactionExecutor interface {
	queryRower
	queryer
	execer
}

func executorFromContext(ctx context.Context, fallback transactionExecutor) transactionExecutor {
	if tx, ok := ctx.Value(transactionContextKey{}).(pgx.Tx); ok {
		return tx
	}
	return fallback
}

func queryRow(ctx context.Context, fallback queryRower, sql string, args ...any) pgx.Row {
	if tx, ok := ctx.Value(transactionContextKey{}).(pgx.Tx); ok {
		return tx.QueryRow(ctx, sql, args...)
	}
	return fallback.QueryRow(ctx, sql, args...)
}

func query(ctx context.Context, fallback queryer, sql string, args ...any) (pgx.Rows, error) {
	if tx, ok := ctx.Value(transactionContextKey{}).(pgx.Tx); ok {
		return tx.Query(ctx, sql, args...)
	}
	return fallback.Query(ctx, sql, args...)
}

func exec(ctx context.Context, fallback execer, sql string, args ...any) (pgconn.CommandTag, error) {
	if tx, ok := ctx.Value(transactionContextKey{}).(pgx.Tx); ok {
		return tx.Exec(ctx, sql, args...)
	}
	return fallback.Exec(ctx, sql, args...)
}

func contextWithTransaction(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, transactionContextKey{}, tx)
}

// RunInTransaction executes fn with a context whose PostgreSQL operations share
// one transaction. Nested callers reuse the existing transaction.
func (db *Database) RunInTransaction(ctx context.Context, fn func(context.Context) error) error {
	if fn == nil {
		return nil
	}
	if _, ok := ctx.Value(transactionContextKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(contextWithTransaction(ctx, tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}

// Compile-time guard: pgxpool.Pool and pgx.Tx expose the executor operations.
var _ transactionExecutor = (*pgxpool.Pool)(nil)
var _ transactionExecutor = (pgx.Tx)(nil)
