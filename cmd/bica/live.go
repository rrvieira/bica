package main

import (
	"context"
	"log/slog"
	"sync"

	"github.com/rrvieira/bica/internal/janitor"
	"github.com/rrvieira/bica/internal/settings"
	"github.com/rrvieira/bica/internal/store"
)

// live keeps the settings, and has the janitor clean up when they change.
type live struct {
	store   *store.Store
	janitor *janitor.Janitor
	logger  *slog.Logger

	// mu serializes the changes of the settings.
	mu       sync.Mutex
	settings settings.Settings
}

// load reads the saved settings. On the first start there are none: the
// defaults are saved.
func (l *live) load(ctx context.Context) error {
	saved, found, err := l.store.Settings(ctx)
	if err != nil {
		return err
	}
	if !found {
		saved = settings.Defaults()
		if err := l.store.SaveSettings(ctx, saved); err != nil {
			return err
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.settings = saved
	return nil
}

// Settings returns the current settings.
func (l *live) Settings() settings.Settings {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.settings
}

func (l *live) retentionDays() int {
	return l.Settings().RetentionDays
}

// UpdateSettings saves next, and has the janitor apply the retention.
func (l *live) UpdateSettings(ctx context.Context, next settings.Settings) (settings.Settings, error) {
	if err := next.Check(); err != nil {
		return settings.Settings{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.store.SaveSettings(ctx, next); err != nil {
		return settings.Settings{}, err
	}
	l.settings = next
	l.janitor.Wake()
	l.logger.Info("settings changed", "retentionDays", next.RetentionDays)
	return next, nil
}
