package backup

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"filippo.io/age"
)

const dir = "/backups"
const keyPath = "/backup-key/identity"

func identity(create bool) (*age.X25519Identity, error) {
	b, e := os.ReadFile(keyPath)
	if os.IsNotExist(e) && create {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			return nil, errors.New("restore original backup key before continuing")
		}
		k, err := age.GenerateX25519Identity()
		if err != nil {
			return nil, err
		}
		f, err := os.OpenFile(keyPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return nil, err
		}
		_, err = f.WriteString(k.String() + "\n")
		if err == nil {
			err = f.Sync()
		}
		f.Close()
		return k, err
	}
	if e != nil {
		return nil, e
	}
	return age.ParseX25519Identity(strings.TrimSpace(string(b)))
}

func pg(ctx context.Context, in io.Reader, out io.Writer, tool string, args ...string) error {
	p, e := os.ReadFile(os.Getenv("RSSPARROW_DB_PASSWORD_FILE"))
	if e != nil {
		return e
	}
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+strings.TrimSpace(string(p)))
	cmd.Stdin = in
	cmd.Stdout = out
	return cmd.Run()
}

func archive(ctx context.Context, key *age.X25519Identity, path string) (int64, error) {
	f, e := os.CreateTemp(dir, ".incomplete-")
	if e != nil {
		return 0, e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	w, e := age.Encrypt(f, key.Recipient())
	if e != nil {
		return 0, e
	}
	if e = pg(ctx, nil, w, "pg_dump", "-Fc", "--no-owner", "--no-acl", "--exclude-table-data=public.access_links", "--exclude-table-data=public.request_limits", "--exclude-table-data=public.sessions", "--exclude-table-data=public.push_devices", "--exclude-table-data=public.push_queue", "--exclude-table-data=public.auth_steps", "--exclude-table-data=public.login_attempts", "--exclude-table-data=public.sharing_flows", "--exclude-table-data=public.ai_cache", "--exclude-table-data=public.search_vectors", "--exclude-table-data=public.search_jobs", "--exclude-table-data=public.article_extracts", "--exclude-table-data=public.backup_runs", "--exclude-table-data=public.backup_plan"); e != nil {
		return 0, e
	}
	if e = w.Close(); e != nil {
		return 0, e
	}
	if e = f.Sync(); e != nil {
		return 0, e
	}
	if e = verify(f, key); e != nil {
		return 0, e
	}
	info, e := f.Stat()
	if e != nil {
		return 0, e
	}
	return info.Size(), os.Rename(f.Name(), path)
}
func verify(f *os.File, k *age.X25519Identity) error {
	if _, e := f.Seek(0, 0); e != nil {
		return e
	}
	r, e := age.Decrypt(f, k)
	if e != nil {
		return e
	}
	var header [5]byte
	if _, e = io.ReadFull(r, header[:]); e != nil || string(header[:]) != "PGDMP" {
		return errors.New("invalid database archive")
	}
	_, e = io.Copy(io.Discard, r)
	return e
}

func Restore(ctx context.Context, db *sql.DB, name string, apply bool) error {
	if filepath.Base(name) != name || !strings.HasSuffix(name, ".age") {
		return errors.New("invalid filename")
	}
	k, e := identity(false)
	if e != nil {
		return e
	}
	f, e := os.Open(filepath.Join(dir, name))
	if e != nil {
		return e
	}
	defer f.Close()
	if e = verify(f, k); e != nil {
		return e
	}
	if _, e = f.Seek(0, 0); e != nil {
		return e
	}
	r, e := age.Decrypt(f, k)
	if e != nil {
		return e
	}
	if !apply {
		return pg(ctx, r, os.Stdout, "pg_restore", "--list")
	}
	var empty bool
	if err := db.QueryRowContext(ctx, "SELECT current_database()=$1 AND NOT EXISTS(SELECT FROM pg_class WHERE relnamespace='public'::regnamespace)", os.Getenv("PGDATABASE")).Scan(&empty); err != nil || !empty {
		return errors.New("restore needs an empty destination database")
	}
	if e = pg(ctx, r, nil, "pg_restore", "--no-owner", "--no-acl", "--single-transaction", "--exit-on-error", "--dbname", os.Getenv("PGDATABASE")); e != nil {
		return e
	}
	var users, feeds, articles int64
	if e = db.QueryRowContext(ctx, "SELECT (SELECT count(*) FROM users),(SELECT count(*) FROM feeds),(SELECT count(*) FROM articles)").Scan(&users, &feeds, &articles); e != nil {
		return e
	}
	fmt.Printf("Restored %d accounts, %d subscriptions, %d articles. Verify counts before cutover.\n", users, feeds, articles)
	_, e = db.ExecContext(ctx, "INSERT INTO backup_plan(id) VALUES(1) ON CONFLICT DO NOTHING")
	return e
}

func tick(ctx context.Context, db *sql.DB, k *age.X25519Identity) error {
	conn, e := db.Conn(ctx)
	if e != nil {
		return e
	}
	defer conn.Close()
	var locked bool
	if e = conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock(318130)").Scan(&locked); e != nil || !locked {
		return e
	}
	defer conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock(318130)")
	if _, e = conn.ExecContext(ctx, "UPDATE backup_plan SET heartbeat=now(); UPDATE backup_runs SET status='failed',finished=now() WHERE status='running'"); e != nil {
		return e
	}
	var keep int
	e = conn.QueryRowContext(ctx, "UPDATE backup_plan SET requested=false,due=CASE WHEN hours>0 AND due<=now() THEN now()+make_interval(hours=>hours) ELSE due END WHERE requested OR (hours>0 AND due<=now()) RETURNING retain").Scan(&keep)
	if e == sql.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	var v int
	if e = conn.QueryRowContext(ctx, "SELECT max(version) FROM schema_versions").Scan(&v); e != nil {
		return e
	}
	name := fmt.Sprintf("rssparrow-%s-v%d-%s.dump.age", time.Now().UTC().Format("20060102-150405"), v, rand.Text())
	if _, e = conn.ExecContext(ctx, "INSERT INTO backup_runs(status,filename,schema_version) VALUES('running',$1,$2)", name, v); e != nil {
		return e
	}
	timeout, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	n, err := archive(timeout, k, filepath.Join(dir, name))
	state := "verified"
	if err != nil {
		state = "failed"
	}
	if _, e = conn.ExecContext(ctx, "UPDATE backup_runs SET status=$2,bytes=$3,finished=now() WHERE filename=$1", name, state, n); e != nil {
		return e
	}
	if err != nil {
		return err
	}
	rows, e := conn.QueryContext(ctx, "SELECT filename FROM backup_runs WHERE status='verified' ORDER BY id DESC OFFSET $1", keep)
	if e != nil {
		return e
	}
	var old []string
	for rows.Next() {
		var file string
		if e = rows.Scan(&file); e != nil {
			rows.Close()
			return e
		}
		old = append(old, file)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	for _, file := range old {
		if filepath.Base(file) != file || !strings.HasPrefix(file, "rssparrow-") || !strings.HasSuffix(file, ".dump.age") {
			continue
		}
		if e = os.Remove(filepath.Join(dir, file)); e == nil || os.IsNotExist(e) {
			if _, e = conn.ExecContext(ctx, "UPDATE backup_runs SET status='rotated' WHERE filename=$1", file); e != nil {
				return e
			}
		}
	}
	return nil
}
func Run(ctx context.Context, db *sql.DB) error {
	k, e := identity(true)
	if e != nil {
		return e
	}
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		if e = tick(ctx, db, k); e != nil && ctx.Err() == nil {
			log.Print("backup processing failed")
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}
