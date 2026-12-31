package web

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"log"
	"time"

	"github.com/eichhorn/rssparrow/internal/release"
)

//go:embed demo_seed.sql
var demoSeed string

// Only the dedicated Compose bootstrap creates this marker. Never infer
// consent to reset from a hostname, URL prefix or a guest login alone.
func resetDemo(ctx context.Context, db *sql.DB, verifier []byte) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var owner sql.NullInt64
	var due bool
	err = tx.QueryRowContext(ctx, `SELECT guest_id, next_reset<=now() FROM public.demo_scope
 WHERE singleton AND current_database()='rssparrow_demo' FOR UPDATE`).Scan(&owner, &due)
	if err != nil {
		return err
	}
	if !due && owner.Valid {
		return nil
	}
	var clean bool
	err = tx.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT FROM users WHERE id IS DISTINCT FROM $1::bigint OR role<>'User' OR login<>'guest')`, owner).Scan(&clean)
	if err != nil {
		return err
	}
	if !clean {
		return errors.New("refusing to reset non-demo users")
	}
	if owner.Valid {
		res, e := tx.ExecContext(ctx, "DELETE FROM users WHERE id=$1 AND role='User' AND login='guest'", owner.Int64)
		if e != nil {
			return e
		}
		if n, e := res.RowsAffected(); e != nil || n != 1 {
			return errors.New("unexpected demo guest")
		}
	}
	if _, err = tx.ExecContext(ctx, demoSeed, verifier); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE settings SET setup_closed=true,signup=false WHERE id=1;
 UPDATE public.demo_scope SET guest_id=(SELECT id FROM users WHERE login='guest'),next_reset=now()+interval '24 hours'`); err != nil {
		return err
	}
	return tx.Commit()
}

func StartDemo(ctx context.Context, db *sql.DB) error {
	if release.Channel() != "demo" {
		return errors.New("demo image required")
	}
	p, e := initialValue("RSSPARROW_GUEST_PASSWORD")
	if e != nil || !validNewPassword(p) {
		return errors.New("demo requires a guest password file")
	}
	verifier, e := hashPassword([]byte(p))
	if e != nil {
		return e
	}
	if e = resetDemo(ctx, db, verifier); e != nil {
		return e
	}
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := resetDemo(ctx, db, verifier); err != nil {
					log.Print("demo reset failed, retrying in one minute")
				}
			}
		}
	}()
	return nil
}
