// Package desk takes the sections populators send: it checks them, fetches
// the images and videos they show, has them show the copies Bica keeps,
// and stores them.
package desk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/rrvieira/bica/api"
	"github.com/rrvieira/bica/internal/digest"
	"github.com/rrvieira/bica/internal/media"
	"github.com/rrvieira/bica/internal/problems"
	"github.com/rrvieira/bica/internal/store"
)

const (
	// fetchers is how many files are fetched at once.
	fetchers = 4
	// fetchTimeout bounds the fetching of a section's files. They go on
	// when the populator gives up waiting: they are kept for its next try.
	fetchTimeout = 10 * time.Minute
)

// ErrDate is the error of a date a section can't be sent for.
var ErrDate = errors.New("invalid date")

// Desk takes sections.
type Desk struct {
	Store  *store.Store
	Media  *media.Library
	Logger *slog.Logger
	// Now is the time, in the time zone of the days: Bica's local time.
	Now func() time.Time
}

// Today returns the day it is.
func (d *Desk) Today() digest.Date {
	return digest.Today(d.Now())
}

// Date returns the day s names: YYYY-MM-DD, or "today".
func (d *Desk) Date(s string) (digest.Date, error) {
	if s == "today" {
		return d.Today(), nil
	}
	date, err := digest.ParseDate(s)
	if err != nil {
		return "", fmt.Errorf("%w: %w, nor \"today\"", ErrDate, err)
	}
	return date, nil
}

// Result is a section as stored, and what couldn't be fetched of it.
type Result struct {
	Section store.Section
	// Warnings tell which files couldn't be fetched, and why, by the path
	// of their URL, which stays the populator's.
	Warnings map[string]string
}

// Put checks and stores the section of the given key on the given day,
// replacing the one there was. It returns problems.Problems when r has
// some, and stores nothing then. Files that can't be fetched keep their
// address, as warnings tell.
func (d *Desk) Put(ctx context.Context, date digest.Date, key string, r api.SectionInput) (Result, error) {
	if !digest.ValidKey(key) {
		return Result{}, problems.Problems{"key": "Lowercase letters, digits and dashes, at most 40, starting with a letter or digit"}
	}
	if date > d.Today().AddDays(1) {
		return Result{}, fmt.Errorf(`%w: %s is after tomorrow: send today's date, or "today"`, ErrDate, date)
	}
	sec, err := digest.Parse(r)
	if err != nil {
		return Result{}, err
	}

	refs := sec.Refs()
	names := map[string]bool{}
	p := problems.Problems{}
	for _, ref := range refs {
		name, local := strings.CutPrefix(*ref.URL, digest.LocalPrefix)
		if !local {
			continue
		}
		f, err := d.Media.Use(name)
		if err != nil {
			p.Add(ref.Path, "No such file: send it to POST /api/media first, and give the url it answers")
			continue
		}
		names[name] = true
		describe(ref, f)
	}
	if err := p.Err(); err != nil {
		return Result{}, err
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), fetchTimeout)
	defer cancel()
	fetched := d.fetchAll(ctx, refs)
	warnings := map[string]string{}
	for _, ref := range refs {
		if strings.HasPrefix(*ref.URL, digest.LocalPrefix) {
			continue
		}
		got := fetched[*ref.URL]
		if got.err != nil {
			warnings[ref.Path] = "Couldn't fetch it: " + got.err.Error()
			if ref.Media != nil && ref.Media.Type == "" {
				ref.Media.Type = guessType(*ref.URL)
			}
			continue
		}
		names[got.file.Name] = true
		*ref.URL = digest.LocalPrefix + got.file.Name
		describe(ref, got.file)
	}
	if len(warnings) > 0 {
		d.Logger.Warn("some files couldn't be fetched", "date", date, "section", key, "failed", len(warnings), "files", len(refs))
	}

	items, err := json.Marshal(sec.Items)
	if err != nil {
		return Result{}, err
	}
	stored := store.Section{
		Date:      date,
		Key:       key,
		Title:     sec.Title,
		Order:     sec.Order,
		Summary:   sec.Summary,
		Items:     items,
		ItemCount: len(sec.Items),
		UpdatedAt: d.Now().UTC(),
	}
	for name := range names {
		stored.Media = append(stored.Media, name)
	}
	if err := d.Store.PutSection(ctx, stored); err != nil {
		return Result{}, err
	}
	d.Logger.Info("section received", "date", date, "section", key, "items", stored.ItemCount, "files", len(names))
	return Result{Section: stored, Warnings: warnings}, nil
}

type fetchResult struct {
	file media.File
	err  error
}

// fetchAll fetches the files at the remote addresses refs have, each once,
// a few at a time, and returns what each got, by address.
func (d *Desk) fetchAll(ctx context.Context, refs []digest.Ref) map[string]fetchResult {
	var urls []string
	results := map[string]fetchResult{}
	for _, ref := range refs {
		u := *ref.URL
		if _, seen := results[u]; seen || strings.HasPrefix(u, digest.LocalPrefix) {
			continue
		}
		results[u] = fetchResult{}
		urls = append(urls, u)
	}
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		sem = make(chan struct{}, fetchers)
	)
	for _, u := range urls {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			f, err := d.Media.Fetch(ctx, u)
			mu.Lock()
			results[u] = fetchResult{file: f, err: err}
			mu.Unlock()
		})
	}
	wg.Wait()
	return results
}

// describe fills in what the file of a media tells: its type, and its
// size when the populator gave none.
func describe(ref digest.Ref, f media.File) {
	m := ref.Media
	if m == nil {
		return
	}
	m.Type = api.MediaType(f.Type)
	if m.Width == 0 && m.Height == 0 {
		m.Width, m.Height = f.Width, f.Height
	}
}

// guessType returns the type of media at an address, by its extension,
// for a file that couldn't be fetched.
func guessType(u string) api.MediaType {
	if i := strings.IndexAny(u, "?#"); i >= 0 {
		u = u[:i]
	}
	switch strings.ToLower(path.Ext(u)) {
	case ".mp4", ".m4v", ".mov", ".webm", ".m3u8":
		return api.MediaTypeVideo
	}
	return api.MediaTypeImage
}
