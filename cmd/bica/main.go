// Command bica keeps each day's digest of the news, which populators send
// it section by section, and shows it on its web page.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // Honors TZ in images without a time zone database.

	"golang.org/x/sync/errgroup"

	"github.com/rrvieira/bica/internal/config"
	"github.com/rrvieira/bica/internal/desk"
	"github.com/rrvieira/bica/internal/janitor"
	"github.com/rrvieira/bica/internal/media"
	"github.com/rrvieira/bica/internal/server"
	"github.com/rrvieira/bica/internal/store"
	"github.com/rrvieira/bica/web"
)

const (
	listenAddress = ":7883"
	// fetchTimeout bounds the fetching of a file: a story's video is a few
	// MB, a long one on X up to media.MaxSize, which the NAS fetched at some
	// 44 MB/s from a fast server (2026-12-04), but a CDN may give one
	// connection less.
	fetchTimeout    = 5 * time.Minute
	shutdownTimeout = 10 * time.Second
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "check that the running bica is healthy and exit")
	flag.Parse()
	if *healthcheck {
		os.Exit(probe())
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := listenAndRun(ctx)
	stop()
	if err != nil {
		fmt.Fprintf(os.Stderr, "bica: %v\n", err)
		os.Exit(1)
	}
}

func listenAndRun(ctx context.Context) error {
	ln, err := net.Listen("tcp", listenAddress)
	if err != nil {
		return err
	}
	return run(ctx, os.Getenv, os.Stdout, ln, http.DefaultTransport, web.Assets(), time.Now)
}

// probe asks the bica running on this host for its health and returns the
// process exit code, so that the binary does the container's health check:
// the image has no curl.
func probe() int {
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://127.0.0.1" + listenAddress + "/api/health")
	if err != nil {
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

// run runs bica until ctx is done. It reads its configuration with getenv,
// logs to stdout, serves on ln, which it closes, the web UI in assets,
// fetches files through transport, and tells the time with now.
func run(ctx context.Context, getenv func(string) string, stdout io.Writer, ln net.Listener, transport http.RoundTripper, assets fs.FS, now func() time.Time) error {
	defer ln.Close()

	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewTextHandler(stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	logger.Info("bica is booting")

	db, err := store.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("closing database", "error", err)
		}
	}()
	lib, err := media.Open(cfg.MediaPath, &http.Client{Timeout: fetchTimeout, Transport: transport}, logger)
	if err != nil {
		return err
	}

	l := &live{store: db, logger: logger}
	j := janitor.New(db, lib, l.retentionDays, now, logger)
	l.janitor = j
	if err := l.load(ctx); err != nil {
		return err
	}

	handler, err := server.New(server.Services{
		Desk:     &desk.Desk{Store: db, Media: lib, Logger: logger, Now: now},
		Store:    db,
		Media:    lib,
		Settings: l,
	}, assets, logger)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		logger.Info("listening", "address", ln.Addr())
		if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	g.Go(func() error {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	})
	g.Go(func() error { return j.Run(ctx) })

	if err := g.Wait(); !errors.Is(err, context.Canceled) {
		return err
	}
	logger.Info("bica stopped")
	return nil
}
