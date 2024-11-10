package database

import (
	"context"
	"fmt"
	"time"

	"github.com/s1lentmol/grpc-chat/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresDatabase implements the Database interface for PostgreSQL using pgxpool.
type PostgresDatabase struct {
	pool *pgxpool.Pool
}

// NewPostgresDatabase creates a new PostgresDatabase instance with the provided configuration.
// It establishes a connection pool to the PostgreSQL database and verifies its availability.
func NewPostgresDatabase(ctx context.Context, cfg config.Database) (*PostgresDatabase, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	// Configure connection pool
	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolConfig.HealthCheckPeriod = cfg.HealthCheckPeriod

	// Create connection pool
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Verify connection
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresDatabase{
		pool: pool,
	}, nil
}

// ExecContext executes a query that doesn't return rows
func (pdb *PostgresDatabase) ExecContext(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	return pdb.pool.Exec(ctx, query, args...)
}

// QueryRowContext executes a query that returns at most one row
func (pdb *PostgresDatabase) QueryRowContext(ctx context.Context, query string, args ...any) pgx.Row {
	return pdb.pool.QueryRow(ctx, query, args...)
}

// QueryContext executes a query that returns rows
func (pdb *PostgresDatabase) QueryContext(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	return pdb.pool.Query(ctx, query, args...)
}

// BeginTx begins a new transaction
func (pdb *PostgresDatabase) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return pdb.pool.Begin(ctx)
}

// Pool returns the underlying pgxpool.Pool for advanced usage
func (pdb *PostgresDatabase) Pool() *pgxpool.Pool {
	return pdb.pool
}

// Close closes all connections in the pool
func (pdb *PostgresDatabase) Close() {
	pdb.pool.Close()
}

// Ping verifies a connection to the database is still alive
func (pdb *PostgresDatabase) Ping(ctx context.Context) error {
	return pdb.pool.Ping(ctx)
}

// Stats returns connection pool statistics
func (pdb *PostgresDatabase) Stats() *pgxpool.Stat {
	return pdb.pool.Stat()
}
