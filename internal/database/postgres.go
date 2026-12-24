// database package owns postgres connection management and embedded schema migrations. Domain repositories i implemented separately under internal/repository
package database

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

const (
	migrationLockID int64 = 728194221
)

// postgres wrapping a pgx connection pool
type Postgres struct {
	pool *pgxpool.Pool
}

// open connects to postgres, verifies connectivity, and applies pending embedded migrations before returning database handle
func Open(ctx context.Context, databaseURL string) (*Postgres, error) {
	if strings.TrimSpace(databaseURL) == "" {
		return nil, fmt.Errorf("DATABASE_URL is empty")
	}
	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse PostgreSQL connection URL: %w", err)
	}
	poolConfig.MaxConns = 10
	poolConfig.MinConns = 1
	poolConfig.MaxConnLifetime = 30 * time.Minute
	poolConfig.MaxConnIdleTime = 5 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL connection pool: %w", err)
	}
	db := &Postgres{pool: pool}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	if err := db.ApplyMigrations(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("apply PostgreSQL migrations: %w", err)
	}
	return db, nil
}

// pool exposes underlying pool to repository implementations
func (p *Postgres) Pool() *pgxpool.Pool {
	if p == nil {
		return nil
	}
	return p.pool
}

// ping verifies that postgre is reachable
func (p *Postgres) Ping(ctx context.Context) error {
	if p == nil || p.pool == nil {
		return fmt.Errorf("PostgreSQL pool is not initialized")
	}
	return p.pool.Ping(ctx)
}

// close releases all connections owned by pool
func (p *Postgres) Close() {
	if p != nil && p.pool != nil {
		p.pool.Close()
	}
}

// below func creating migration tracking table and applies each sql migration only one time
// A postgres advisory lock prevents cpo and emspprocesses from applying same migration concurrently
// each migration and its tracking row insert share one transaction, so a failed migration happens again next startup instead of being marked as applied
func (p *Postgres) ApplyMigrations(ctx context.Context) error {
	if p == nil || p.pool == nil {
		return fmt.Errorf("PostgreSQL pool is not initialized")
	}
	conn, err := p.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire PostgreSQL connection for migrations: %w", err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", migrationLockID); err != nil {
		return fmt.Errorf("acquire migration advisory lock: %w", err)
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = conn.Exec(unlockCtx, "SELECT pg_advisory_unlock($1)", migrationLockID)
	}()
	createTrackingTable := `CREATE TABLE IF NOT EXISTS ocpi_schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`
	if _, err := conn.Exec(ctx, createTrackingTable); err != nil {
		return fmt.Errorf("create migration tracking table: %w", err)
	}
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("read embedded migrations: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		if err := applyMigration(ctx, conn, entry.Name()); err != nil {
			return err
		}
	}
	return nil
}

// applyMigration func is skippimg recorded files and applying one unrecorded file in atomic transacti
func applyMigration(ctx context.Context, conn *pgxpool.Conn, name string) error {
	var applied bool
	if err := conn.QueryRow(ctx,
		"SELECT EXISTS (SELECT 1 FROM ocpi_schema_migrations WHERE version = $1)", name,
	).Scan(&applied); err != nil {
		return fmt.Errorf("check migration %s: %w", name, err)
	}
	if applied {
		return nil
	}
	contents, err := migrationFiles.ReadFile("migrations/" + name)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", name, err)
	}
	statements := splitSQLStatements(string(contents))
	if len(statements) == 0 {
		return fmt.Errorf("migration %s contains no SQL statements", name)
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", name, err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	for index, statement := range statements {
		if _, err := tx.Exec(ctx, statement); err != nil {
			return fmt.Errorf("execute statement %d in migration %s: %w", index+1, name, err)
		}
	}
	if _, err := tx.Exec(ctx,
		"INSERT INTO ocpi_schema_migrations (version) VALUES ($1)", name,
	); err != nil {
		return fmt.Errorf("record migration %s: %w", name, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration %s: %w", name, err)
	}
	return nil
}

// splitSQLStatements i made small. Becoz project migrations contain plain ddl and dml statements and do not use procedural blocks or semicolons in strings
func splitSQLStatements(source string) []string {
	parts := strings.Split(source, ";")
	statements := make([]string, 0, len(parts))
	for _, part := range parts {
		statement := strings.TrimSpace(part)
		if statement != "" {
			statements = append(statements, statement)
		}
	}
	return statements
}
