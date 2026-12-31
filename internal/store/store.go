package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

//go:embed *.sql
var migrations embed.FS

func Open(ctx context.Context) (*sql.DB, error) {
	raw, err := os.ReadFile(os.Getenv("RSSPARROW_DB_PASSWORD_FILE"))
	if err != nil || len(strings.TrimSpace(string(raw))) == 0 {
		return nil, errors.New("database password file unavailable")
	}
	u := url.URL{Scheme: "postgres", Host: net.JoinHostPort(os.Getenv("PGHOST"), os.Getenv("PGPORT")), Path: "/" + os.Getenv("PGDATABASE"), User: url.UserPassword(os.Getenv("PGUSER"), strings.TrimSpace(string(raw)))}
	q := url.Values{"connect_timeout": {"5"}, "sslmode": {os.Getenv("PGSSLMODE")}, "application_name": {"rssparrow"}}
	u.RawQuery = q.Encode()
	db, err := sql.Open("postgres", u.String())
	if err != nil {
		return nil, errors.New("database configuration invalid")
	}
	db.SetMaxOpenConns(12)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, errors.New("database unavailable")
	}
	return db, nil
}

func Migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(61732461)"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_versions(version int PRIMARY KEY)"); err != nil {
		return err
	}
	var version int
	if err = tx.QueryRowContext(ctx, "SELECT coalesce(max(version),0) FROM schema_versions").Scan(&version); err != nil {
		return err
	}
	files, err := migrations.ReadDir(".")
	if err != nil {
		return err
	}
	if version > len(files) {
		return errors.New("schema newer than binary")
	}
	for i, file := range files {
		if file.Name() != fmt.Sprintf("%03d.sql", i+1) {
			return errors.New("migration gap")
		}
		if i < version {
			continue
		}
		script, err := migrations.ReadFile(file.Name())
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, string(script)); err != nil {
			return fmt.Errorf("%s: %w", file.Name(), err)
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO schema_versions VALUES($1)", i+1); err != nil {
			return err
		}
	}
	return tx.Commit()
}
