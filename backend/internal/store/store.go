// Package store is the PostgreSQL layer (pgx, hand-written SQL).
// Transactions for checkout/cancel/status live here next to the SQL;
// business rules they enforce come from the domain packages.
package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	Pool *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{Pool: pool}, nil
}

// FindMigrationsDir resolves MIGRATIONS_DIR, ./migrations,
// backend/migrations, or migrations next to the binary.
func FindMigrationsDir(configured string) (string, error) {
	candidates := []string{}
	if configured != "" {
		candidates = append(candidates, configured)
	}
	candidates = append(candidates, "migrations", "backend/migrations")
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates, filepath.Join(dir, "migrations"), filepath.Join(dir, "..", "migrations"))
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return c, nil
		}
	}
	return "", fmt.Errorf("migrations directory not found (tried %v); set MIGRATIONS_DIR", candidates)
}

// Migrate applies goose-format migration files that have not run yet.
func (s *Store) Migrate(ctx context.Context, dir string) error {
	if _, err := s.Pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	files := []string{}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	for _, name := range files {
		var done bool
		err := s.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, name).Scan(&done)
		if err != nil {
			return err
		}
		if done {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		up := gooseUp(string(raw))
		tx, err := s.Pool.Begin(ctx)
		if err != nil {
			return err
		}
		for _, stmt := range splitStatements(up) {
			if _, err := tx.Exec(ctx, stmt); err != nil {
				_ = tx.Rollback(ctx)
				return fmt.Errorf("migration %s: %w", name, err)
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES($1)`, name); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

func gooseUp(content string) string {
	var b strings.Builder
	inUp := false
	sawMarker := false
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "-- +goose Up") {
			inUp, sawMarker = true, true
			continue
		}
		if strings.HasPrefix(trimmed, "-- +goose Down") {
			inUp = false
			continue
		}
		if inUp || !sawMarker {
			b.WriteString(line + "\n")
		}
	}
	return b.String()
}

func splitStatements(sql string) []string {
	out := []string{}
	for _, part := range strings.Split(sql, ";\n") {
		// strip comment-only lines
		lines := []string{}
		for _, l := range strings.Split(part, "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), "--") {
				continue
			}
			lines = append(lines, l)
		}
		stmt := strings.TrimSpace(strings.Join(lines, "\n"))
		stmt = strings.TrimSuffix(stmt, ";")
		if stmt != "" {
			out = append(out, stmt)
		}
	}
	return out
}

func (s *Store) Audit(ctx context.Context, actorID *int64, actorEmail, action, entity, entityID, reason string, details string) {
	if details == "" {
		details = "{}"
	}
	_, _ = s.Pool.Exec(ctx, `INSERT INTO audit_logs(actor_id, actor_email, action, entity, entity_id, details, reason)
		VALUES($1,$2,$3,$4,$5,$6::jsonb,$7)`, actorID, actorEmail, action, entity, entityID, details, reason)
}
