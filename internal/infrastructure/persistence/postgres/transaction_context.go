package postgres

import (
	"context"
	"errors"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type transactionContextKey struct{}
type afterCommitContextKey struct{}

type queryRower interface { QueryRow(context.Context, string, ...any) pgx.Row }
type queryer interface { Query(context.Context, string, ...any) (pgx.Rows, error) }
type execer interface { Exec(context.Context, string, ...any) (pgconn.CommandTag, error) }
type transactionExecutor interface { queryRower; queryer; execer }

type afterCommitCallbacks struct {
	mu sync.Mutex
	callbacks []func()
}

func executorFromContext(ctx context.Context, fallback transactionExecutor) transactionExecutor {
	if tx, ok := ctx.Value(transactionContextKey{}).(pgx.Tx); ok { return tx }
	return fallback
}

func IsInTransaction(ctx context.Context) bool {
	_, ok := ctx.Value(transactionContextKey{}).(pgx.Tx)
	return ok
}

// transactionFromContext returns the transaction already owned by the caller.
// It must not be committed by a nested repository operation.
func transactionFromContext(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(transactionContextKey{}).(pgx.Tx)
	return tx, ok
}

// AfterCommit schedules cache/index side effects only after the outer transaction commits.
// It returns false when ctx is not backed by a transaction.
func AfterCommit(ctx context.Context, callback func()) bool {
	if callback == nil { return IsInTransaction(ctx) }
	state, ok := ctx.Value(afterCommitContextKey{}).(*afterCommitCallbacks)
	if !ok { return false }
	state.mu.Lock()
	state.callbacks = append(state.callbacks, callback)
	state.mu.Unlock()
	return true
}

func runAfterCommit(state *afterCommitCallbacks) {
	if state == nil { return }
	state.mu.Lock()
	callbacks := append([]func(){}, state.callbacks...)
	state.callbacks = nil
	state.mu.Unlock()
	for _, callback := range callbacks {
		func() { defer func() { _ = recover() }(); callback() }()
	}
}

func queryRow(ctx context.Context, fallback queryRower, sql string, args ...any) pgx.Row {
	if tx, ok := ctx.Value(transactionContextKey{}).(pgx.Tx); ok { return tx.QueryRow(ctx, sql, args...) }
	return fallback.QueryRow(ctx, sql, args...)
}
func query(ctx context.Context, fallback queryer, sql string, args ...any) (pgx.Rows, error) {
	if tx, ok := ctx.Value(transactionContextKey{}).(pgx.Tx); ok { return tx.Query(ctx, sql, args...) }
	return fallback.Query(ctx, sql, args...)
}
func exec(ctx context.Context, fallback execer, sql string, args ...any) (pgconn.CommandTag, error) {
	if tx, ok := ctx.Value(transactionContextKey{}).(pgx.Tx); ok { return tx.Exec(ctx, sql, args...) }
	return fallback.Exec(ctx, sql, args...)
}
func contextWithTransaction(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, transactionContextKey{}, tx)
}

// RunInTransaction executes fn with a context whose PostgreSQL operations share
// one transaction. Nested callers reuse the existing transaction and callback queue.
func (db *Database) RunInTransaction(ctx context.Context, fn func(context.Context) error) error {
	if fn == nil { return nil }
	if IsInTransaction(ctx) { return fn(ctx) }
	tx, err := db.pool.Begin(ctx)
	if err != nil { return err }
	defer func() { _ = tx.Rollback(ctx) }()
	state := &afterCommitCallbacks{}
	txCtx := context.WithValue(contextWithTransaction(ctx, tx), afterCommitContextKey{}, state)
	if err := fn(txCtx); err != nil { return err }
	if err := tx.Commit(ctx); err != nil { return err }
	runAfterCommit(state)
	return nil
}

// RunInCharacterTransaction serializes balance-changing operations for one
// character by locking the canonical character row for the lifetime of the
// shared transaction. Nested calls reuse the outer transaction and lock.
func (db *Database) RunInCharacterTransaction(ctx context.Context, characterID int64, fn func(context.Context) error) error {
	if characterID <= 0 { return errors.New("invalid character id") }
	return db.RunInTransaction(ctx, func(txCtx context.Context) error {
		var lockedID int64
		if err := queryRow(txCtx, db.pool,
			"select id from player.characters where id = $1 for update", characterID,
		).Scan(&lockedID); err != nil {
			return err
		}
		return fn(txCtx)
	})
}

var _ transactionExecutor = (*pgxpool.Pool)(nil)
var _ transactionExecutor = (pgx.Tx)(nil)
