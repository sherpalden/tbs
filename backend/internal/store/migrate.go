package store

import (
	"context"
	"fmt"
	"io/fs"
	"sort"

	"github.com/sherpalden/tbs/backend/migrations"
)

// migrationLockID is an arbitrary application-specific key for the advisory lock
// that serializes migrations across instances.
const migrationLockID = 827_413

// Migrate applies any not-yet-applied SQL migrations in filename order, each
// exactly once, tracked in a schema_migrations table. It's intentionally tiny:
// enough for this project without pulling in a migration framework.
//
// Migrations are applied on server startup so a fresh `docker compose up` comes
// up with the schema and seed data already in place.
//
// A session advisory lock serializes concurrent instances: the README's
// deployment model boots several stateless API instances at once, and they'd
// otherwise race to apply the same migration. The lock lives on one dedicated
// connection (so the matching unlock runs on the same session); other instances
// block here, then find everything already applied.
func Migrate(ctx context.Context, s *Store) error {
	conn, err := s.Pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, migrationLockID); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}
	// Unlock on a background context so it still runs if ctx is cancelled; the
	// lock would otherwise linger on the pooled connection.
	defer conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, migrationLockID)

	if _, err := s.Pool.Exec(ctx,
		`CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	files, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)

	for _, name := range files {
		var exists bool
		if err := s.Pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`, name,
		).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}

		sqlBytes, err := migrations.FS.ReadFile(name)
		if err != nil {
			return err
		}

		// Each migration file runs in its own transaction: all-or-nothing.
		if err := s.WithTx(ctx, func(q Querier) error {
			// Exec with no args uses pgx's simple protocol, which allows the
			// multiple statements a migration file contains.
			if _, err := q.Exec(ctx, string(sqlBytes)); err != nil {
				return fmt.Errorf("apply %s: %w", name, err)
			}
			_, err := q.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, name)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}
