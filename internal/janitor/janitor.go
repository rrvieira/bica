// Package janitor deletes the digests older than the settings keep, and
// the files no digest shows any longer.
package janitor

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/rrvieira/bica/internal/digest"
	"github.com/rrvieira/bica/internal/media"
	"github.com/rrvieira/bica/internal/store"
)

// interval is how often the janitor cleans: digests expire by the day, so
// an hour late at most.
const interval = time.Hour

// Janitor cleans up.
type Janitor struct {
	store  *store.Store
	media  *media.Library
	logger *slog.Logger
	// retention returns how many days to keep, today's included: 0 keeps
	// them all.
	retention func() int
	now       func() time.Time
	wake      chan struct{}

	mu sync.Mutex
}

// New returns a janitor that keeps the number of days retention returns,
// 0 for all, up to the day now tells.
func New(st *store.Store, lib *media.Library, retention func() int, now func() time.Time, logger *slog.Logger) *Janitor {
	return &Janitor{store: st, media: lib, logger: logger, retention: retention, now: now, wake: make(chan struct{}, 1)}
}

// Run cleans up now, then every hour and on Wake, until ctx is done.
func (j *Janitor) Run(ctx context.Context) error {
	for {
		if err := j.Clean(ctx); err != nil && ctx.Err() == nil {
			j.logger.Error("cleaning up", "error", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		case <-j.wake:
		}
	}
}

// Wake has Run clean up now: the retention changed.
func (j *Janitor) Wake() {
	select {
	case j.wake <- struct{}{}:
	default:
	}
}

// Clean deletes the digests older than kept, then the files no digest
// shows.
func (j *Janitor) Clean(ctx context.Context) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if days := j.retention(); days > 0 {
		keepFrom := digest.Today(j.now()).AddDays(-(days - 1))
		n, err := j.store.DeleteBefore(ctx, keepFrom)
		if err != nil {
			return err
		}
		if n > 0 {
			j.logger.Info("old digests deleted", "days", n, "before", keepFrom)
		}
	}
	swept, err := j.media.Sweep(ctx, j.store.MediaInUse)
	if err != nil {
		return err
	}
	if swept.Files > 0 {
		j.logger.Info("files no digest shows deleted", "files", swept.Files, "bytes", swept.Bytes)
	}
	return nil
}
