// Package postgres provides a connection to a postgres database
package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"venustre/config"
)

// postgres is a connection to a postgres database
type postgres struct {
	pool    *pgxpool.Pool
	timeout int
}

// NewPostgres returns a new connection to a postgres database
func NewPostgres() *postgres {
	return &postgres{}
}

// Open opens the connection to the database
func (p *postgres) Open(ctx context.Context, cfg *config.Database) error {
	config, err := pgxpool.ParseConfig(cfg.String())
	if err != nil {
		return err
	}

	config.MaxConns = int32(cfg.MaxConn)
	config.MaxConnLifetime = time.Minute * 1
	config.ConnConfig.RuntimeParams = map[string]string{
		"application_name": "aomercado",
		"DateStyle":        "ISO",
		"IntervalStyle":    "iso_8601",
		"search_path":      "public",
		"TimeZone":         "America/Fortaleza",
	}

	p.timeout = cfg.TransactionTimeout
	if p.pool, err = pgxpool.NewWithConfig(ctx, config); err != nil {
		return err
	}

	return p.pool.Ping(ctx)
}

// Close closes the connection to the database
func (p *postgres) Close() {
	if p.pool != nil {
		p.pool.Close()
	}
}

// NewTx starts a new transaction in the database
func (p *postgres) NewTx(ctx context.Context, readonly bool) (pgx.Tx, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(p.timeout+1)*time.Second)
	defer cancel()

	opts := pgx.TxOptions{AccessMode: pgx.ReadWrite}
	if readonly {
		opts.AccessMode = pgx.ReadOnly
	}

	return p.pool.BeginTx(ctx, opts)
}
