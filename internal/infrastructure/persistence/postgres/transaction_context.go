package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type transactionContextKey struct{}

type queryRower interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func queryRow(ctx context.Context, fallback queryRower, sql string, args ...any) pgx.Row {
	if tx, ok := ctx.Value(transactionContextKey{}).(pgx.Tx); ok {
		return tx.QueryRow(ctx, sql, args...)
	}
	return fallback.QueryRow(ctx, sql, args...)
}

func contextWithTransaction(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, transactionContextKey{}, tx)
}
