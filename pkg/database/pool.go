// Package database provides database connection pooling and transaction management.
package database

import (
	"context"
	"errors"

	"venustre/config"
	"venustre/pkg/database/postgres"
)

const roSuffix = "_ro"

type poolDatabase struct {
	pool map[string]Database
}

// NewConnectionPool creates a new connection pool with the given databases
func NewConnectionPool(databases ...config.Database) ConnectionPool {
	pool := make(map[string]Database)

	if len(databases) == 1 {
		databaseRO := databases[0]
		databaseRO.ReadOnly = true
		databases = append(databases, databaseRO)
	}

	for _, db := range databases {
		name := db.Nick
		if db.ReadOnly {
			name += roSuffix
		}

		pool[name] = postgres.NewPostgres()
		if err := pool[name].Open(context.Background(), &db); err != nil {
			panic(err)
		}
	}

	return &poolDatabase{pool: pool}
}

// CloseConnections closes all connections in the pool
func (p *poolDatabase) CloseConnections() {
	for _, db := range p.pool {
		db.Close()
	}
}

// NewTransaction starts a new transaction in the database
func (p *poolDatabase) NewTransaction(ctx context.Context, readonly bool, database ...string) (Transaction, error) {
	databaseName := "default"
	if len(database) > 0 {
		databaseName = database[0]
	}

	if readonly {
		databaseName += roSuffix
	}

	conn, ok := p.pool[databaseName]
	if !ok {
		return nil, errors.New("database not found: " + databaseName)
	}

	tx, err := conn.NewTx(ctx, readonly)
	if err != nil {
		return nil, err
	}

	return &transactionDB{tx: tx}, nil
}
