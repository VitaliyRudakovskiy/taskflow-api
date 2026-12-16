package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/001_init.sql
var migrationsFS embed.FS

const dsn = "file:tasks.db?pragma=busy_timeout(5000)&pragma=journal_mode(WAL)&pragma=foreign_keys(1)"

func Open(ctx context.Context) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	db.SetMaxOpenConns(1)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	if err := runMigrations(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return db, nil
}

func runMigrations(ctx context.Context, db *sql.DB) error {
	migrations, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migration folder: %w", err)
	}

	for _, m := range migrations {
		if m.IsDir() || !strings.HasSuffix(m.Name(), ".sql") {
			continue
		}

		b, err := migrationsFS.ReadFile("migrations/" + m.Name())
		if err != nil {
			return err
		}

		_, err = db.ExecContext(ctx, string(b))
		if err != nil {
			return fmt.Errorf("exec %s: %w", m.Name(), err)
		}

	}

	return nil
}
