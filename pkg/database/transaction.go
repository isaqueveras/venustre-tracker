// Package database provides database connection pooling and transaction management.
package database

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type transactionDB struct{ 
	tx pgx.Tx
}

// Commit commits the transaction to the database
func (t *transactionDB) Commit() error {
	if t.tx == nil {
		return errors.New("transaction is nil")
	}
	return t.tx.Commit(context.Background())
}

// Rollback rollbacks the transaction from the database
func (t *transactionDB) Rollback() {
	_ = t.tx.Rollback(context.Background())
}

// Exec executes a query without returning any rows.
func (t *transactionDB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return t.tx.Exec(ctx, sql, args...)
}

// QueryRow execute a query that is expected to return at most one row.
func (t *transactionDB) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	return t.tx.QueryRow(ctx, query, args...)
}

// Query executes a query that returns rows, typically a SELECT.
func (t *transactionDB) Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	return t.tx.Query(ctx, query, args...)
}

// Prepare prepares the given query for later execution.
func (t *transactionDB) Prepare(ctx context.Context, name string, sql string) (*pgconn.StatementDescription, error) {
	return t.tx.Prepare(ctx, name, sql)
}

// CopyFrom copys data from the reader to the database.
func (t *transactionDB) CopyFrom(ctx context.Context, tableName pgx.Identifier, columnNames []string, rowSrc pgx.CopyFromSource) (int64, error) {
	return t.tx.CopyFrom(ctx, tableName, columnNames, rowSrc)
}

// SendBatch send a batch of queries to the database.
func (t *transactionDB) SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults {
	return t.tx.SendBatch(ctx, b)
}
