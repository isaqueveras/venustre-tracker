// Package database provides interfaces and implementations for database connections and transactions.
package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"venustre/config"
)

// Database is the interface for database connections
type Database interface {
	/**
	 * Open opens the database connection
	 *
	 * @ctx represents the context for the operation
	 * @db represents the database configuration
	 *
	 * @err returns an error
	 */
	Open(ctx context.Context, db *config.Database) (err error)

	/**
	 * NewTx returns a new transaction from the database connection
	 *
	 * @ctx represents the context for the operation
	 * @readonly indicates if the transaction should be read-only
	 *
	 * @tx returns a new transaction interface
	 * @err returns an error
	 */
	NewTx(ctx context.Context, readonly bool) (tx pgx.Tx, err error)

	/**
	 * Close closes the database connection
	 */
	Close()
}

// ConnectionPool is the interface for database connection pools
type ConnectionPool interface {
	/**
	 * NewTransaction returns a new transaction from the database connection
	 *
	 * @ctx represents the context for the operation
	 * @readonly indicates if the transaction should be read-only
	 * @database is the name of the database to use

	 * @tx returns a new transaction interface
	 * @err returns an error
	 */
	NewTransaction(ctx context.Context, readonly bool, database ...string) (tx Transaction, err error)

	/**
	 * CloseConnections closes all database connections in the pool.
	 */
	CloseConnections()
}

// Transaction is the interface for database transactions
type Transaction interface {
	/**
	 * Exec executes a query without returning any rows.
	 *
	 * @ctx represents the context for the operation
	 * @sql is the query to execute
	 * @args is the arguments to the query
	 *
	 * @cmd returns a pgconn.CommandTag object
	 * @err returns an error
	 */
	Exec(ctx context.Context, sql string, args ...any) (cmd pgconn.CommandTag, err error)

	/**
	 * QueryRow execute a query that is expected to return at most one row.
	 *
	 * @ctx represents the context for the operation
	 * @sql is the query to execute
	 * @args is the arguments to the query
	 *
	 * @row returns a pgx.Row object
	 */
	QueryRow(ctx context.Context, sql string, args ...any) (row pgx.Row)

	/**
	 * Query executes a query that returns rows, typically a SELECT.
	 *
	 * @ctx represents the context for the operation
	 * @sql is the query to execute
	 * @args is the arguments to the query

	 * @row returns a pgx.Rows object
	 * @err returns an error
	 */
	Query(ctx context.Context, sql string, args ...any) (row pgx.Rows, err error)

	/**
	 * Prepare prepares the given query for later execution.
	 *
	 * if the name is empty, the anonymous prepared statement will be used. This
	 * allows Prepare to also to describe statements without creating a server-side prepared statement.
	 *
	 * @ctx represents the context for the operation
	 * @name is the name of the prepared statement
	 * @sql is the query to prepare
	 *
	 * @statement returns a pgconn.StatementDescription object
	 * @err returns an error
	 */
	Prepare(ctx context.Context, name string, sql string) (statement *pgconn.StatementDescription, err error)

	/**
	 * CopyFrom copys data from the reader to the database.
	 *
	 * requires all values use the binary format. A pgtype.Type that supports the binary format must be registered
	 * for the type of each column. Almost all types implemented by pgx support the binary format.
	 *
	 * @ctx represents the context for the operation
	 * @tableName is the name of the table to copy data to
	 * @columnNames is the names of the columns to copy data to
	 * @rowSrc is the source of the data to copy
	 *
	 * @rowsAffected returns the number of rows affected
	 * @err returns an error
	 */
	CopyFrom(ctx context.Context, tableName pgx.Identifier, columnNames []string, rowSrc pgx.CopyFromSource) (rowsAffected int64, err error)

	/**
	 * SendBatch send a batch of queries to the database.
	 *
	 * @ctx represents the context for the operation
	 * @batch is the batch of queries
	 *
	 * @results returns a pgx.BatchResults object
	 */
	SendBatch(ctx context.Context, batch *pgx.Batch) (results pgx.BatchResults)

	/**
	 * Commit commits the transaction to the database
	 *
	 * @err returns an error
	 */
	Commit() (err error)

	/**
	 * Rollback rollbacks the transaction from the database.
	 *
	 * rolls back the transaction if this is a real transaction or rolls back to the savepoint
	 * if this is a pseudo nested transaction.
	 */
	Rollback()
}
