package main

import (
	"bufio"
	"context"
	"errors"
	"github.com/eichhorn/rssparrow/internal/backup"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/eichhorn/rssparrow/internal/feeds"
	"github.com/eichhorn/rssparrow/internal/release"
	"github.com/eichhorn/rssparrow/internal/store"
	"github.com/eichhorn/rssparrow/internal/web"
)

func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if len(os.Args) < 2 {
		return errors.New("expected migrate, serve, worker, user or health")
	}
	command := os.Args[1]
	if command == "browser-gateway" {
		srv := http.Server{Addr: ":3128", Handler: http.HandlerFunc(feeds.BrowserGateway), ReadHeaderTimeout: 5 * time.Second, MaxHeaderBytes: 8192}
		return srv.ListenAndServe()
	}
	if command == "health" {
		cl := http.Client{Timeout: 3 * time.Second}
		resp, err := cl.Get("http://127.0.0.1:8080/healthz")
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return errors.New("not ready")
		}
		return nil
	}
	if release.Channel() == "demo" {
		if os.Getenv("PGDATABASE") != "rssparrow_demo" || (command != "serve" && command != "migrate") {
			return errors.New("demo requires an isolated database and restricted commands")
		}
	} else if os.Getenv("PGDATABASE") == "rssparrow_demo" {
		return errors.New("demo database requires demo image")
	}
	db, err := store.Open(ctx)
	if err != nil {
		return err
	}
	defer db.Close()
	switch command {
	case "smtp-check":
		if len(os.Args) > 3 || (len(os.Args) == 3 && os.Args[2] != "--fix-465") {
			return errors.New("usage: smtp-check [--fix-465]")
		}
		return web.CheckSMTP(ctx, db, len(os.Args) == 3)
	case "backup":
		return backup.Run(ctx, db)
	case "restore", "inspect":
		if len(os.Args) != 3 {
			return errors.New("specify one backup filename")
		}
		return backup.Restore(ctx, db, os.Args[2], command == "restore")
	case "migrate":
		return store.Migrate(ctx, db)
	case "worker":
		n, err := strconv.Atoi(os.Getenv("RSSPARROW_WORKERS"))
		if err != nil || n < 1 || n > 16 {
			return errors.New("RSSPARROW_WORKERS must be 1-16")
		}
		store.Work(ctx, db, n)
		return nil
	case "user":
		if len(os.Args) != 4 {
			return errors.New("usage: rssparrow user LOGIN Admin|User (password on stdin)")
		}
		scan := bufio.NewScanner(os.Stdin)
		if !scan.Scan() {
			return errors.New("password missing")
		}
		return web.AddUser(ctx, db, strings.ToLower(os.Args[2]), os.Args[3], scan.Bytes())
	case "serve":
		if release.Channel() == "demo" {
			if err := web.StartDemo(ctx, db); err != nil {
				return err
			}
		}
		handler, err := web.New(db, os.Getenv("RSSPARROW_ORIGIN"))
		if err != nil {
			return err
		}
		if release.Channel() != "demo" {
			go web.ScheduleWorkflows(ctx, db, os.Getenv("RSSPARROW_ORIGIN"))
			go web.PollInboxes(ctx, db)
			go web.ScheduleInstapaper(ctx, db)
			go web.ScheduleIndex(ctx, db)
			go web.SchedulePush(ctx, db, os.Getenv("RSSPARROW_ORIGIN"))
		}
		server := http.Server{Addr: ":8080", Handler: handler, ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout: 15 * time.Second, WriteTimeout: 40 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32768}
		go func() {
			<-ctx.Done()
			stop, done := context.WithTimeout(context.Background(), 10*time.Second)
			defer done()
			_ = server.Shutdown(stop)
		}()
		err = server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
	return errors.New("unknown command")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
