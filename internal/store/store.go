// Package store keeps Bica's state in SQLite: the settings, and the
// sections of each day's digest, their items as the JSON they are encoded
// as. Times are stored in UTC.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/rrvieira/bica/internal/digest"
	"github.com/rrvieira/bica/internal/settings"

	_ "modernc.org/sqlite" // Registers the "sqlite" database/sql driver.
)

// migrations bring the schema up to date: migration i takes a database from
// version i, as recorded in its user_version, to version i+1. Once released,
// a migration must never change: add another one instead.
var migrations = [][]string{
	{
		// A single row: the JSON settings.Settings.
		`CREATE TABLE settings (
	id         INTEGER PRIMARY KEY CHECK (id = 1),
	value      TEXT NOT NULL,
	updated_at TIMESTAMP NOT NULL
)`,
		// The sections of the digests: date is YYYY-MM-DD, items the JSON
		// array of digest items, and media the JSON array of the names of
		// the files they show, which are kept while they do.
		`CREATE TABLE sections (
	date       TEXT NOT NULL,
	key        TEXT NOT NULL,
	title      TEXT NOT NULL,
	position   INTEGER NOT NULL,
	summary    TEXT NOT NULL,
	items      TEXT NOT NULL,
	item_count INTEGER NOT NULL,
	media      TEXT NOT NULL,
	updated_at TIMESTAMP NOT NULL,
	PRIMARY KEY (date, key)
)`,
	},
	{
		// The search's index (2026-12-04): what a search looks in of each
		// item with text, digest.Doc, in search, whose rowid is the item's
		// id in search_items, which says where it is. Open fills it with the
		// digests kept before.
		`CREATE TABLE search_items (
	id   INTEGER PRIMARY KEY,
	date TEXT NOT NULL,
	key  TEXT NOT NULL,
	item INTEGER NOT NULL,
	type TEXT NOT NULL
)`,
		`CREATE INDEX search_items_by_section ON search_items (date, key)`,
		// Case and accents don't count: "eleicoes" finds "Eleições".
		`CREATE VIRTUAL TABLE search USING fts5 (source, title, text, comments, tokenize = 'unicode61 remove_diacritics 2')`,
	},
}

// searchSince is the version that added the search's index.
const searchSince = 2

// Section is a section of a day's digest, as stored.
type Section struct {
	Date    digest.Date
	Key     string
	Title   string
	Order   int
	Summary string
	// Items is the JSON array of its items, as digest encodes them.
	Items     json.RawMessage
	ItemCount int
	// Media are the names of the files it shows.
	Media     []string
	UpdatedAt time.Time
}

// Day is a day that has a digest, and its sections, without their items.
type Day struct {
	Date     digest.Date
	Sections []Section
}

// Store is Bica's SQLite database.
type Store struct {
	db  *sql.DB
	now func() time.Time
}

// Open opens, creating it if needed, the SQLite database at path.
func Open(ctx context.Context, path string) (*Store, error) {
	// A new database is made readable by its owner only, as the other
	// services' are, and SQLite gives its -wal and -shm files the same
	// mode. If this fails, opening the database below reports why.
	if f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600); err == nil {
		_ = f.Close() // Nothing was written.
	}

	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("store: opening %s: %w", path, err)
	}
	// SQLite allows one writer at a time; a single connection avoids
	// SQLITE_BUSY errors altogether.
	db.SetMaxOpenConns(1)

	was, err := migrate(ctx, db)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("store: initializing %s: %w", path, err), db.Close())
	}
	s := &Store{db: db, now: time.Now}
	if was < searchSince {
		if err := s.indexAll(ctx); err != nil {
			return nil, errors.Join(fmt.Errorf("store: initializing %s: %w", path, err), db.Close())
		}
	}
	return s, nil
}

// migrate runs the migrations db has not run yet, each in a transaction,
// and returns the version it had.
func migrate(ctx context.Context, db *sql.DB) (int, error) {
	var was int
	if err := db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&was); err != nil {
		return 0, err
	}
	for version := was; version < len(migrations); version++ {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return 0, err
		}
		// PRAGMA statements take no parameters.
		for _, stmt := range append(migrations[version], fmt.Sprintf(`PRAGMA user_version = %d`, version+1)) {
			if _, err := tx.ExecContext(ctx, stmt); err != nil {
				return 0, errors.Join(fmt.Errorf("migrating to version %d: %w", version+1, err), tx.Rollback())
			}
		}
		if err := tx.Commit(); err != nil {
			return 0, err
		}
	}
	return was, nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// Settings returns the settings saved last. A field that the version of
// Bica that saved them did not have yet takes its default. It reports
// false when no settings were ever saved.
func (s *Store) Settings(ctx context.Context) (settings.Settings, bool, error) {
	var value string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE id = 1`).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return settings.Settings{}, false, nil
	}
	if err != nil {
		return settings.Settings{}, false, fmt.Errorf("store: loading settings: %w", err)
	}
	st := settings.Defaults()
	if err := json.Unmarshal([]byte(value), &st); err != nil {
		return settings.Settings{}, false, fmt.Errorf("store: decoding settings: %w", err)
	}
	return st, true, nil
}

// SaveSettings saves st in place of the settings saved before.
func (s *Store) SaveSettings(ctx context.Context, st settings.Settings) error {
	b, err := json.Marshal(st)
	if err != nil {
		return fmt.Errorf("store: saving settings: %w", err)
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO settings (id, value, updated_at) VALUES (1, ?, ?)
ON CONFLICT (id) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		string(b), s.now().UTC(),
	); err != nil {
		return fmt.Errorf("store: saving settings: %w", err)
	}
	return nil
}

// PutSection stores sec in place of the section of its key on its day, if
// any, and its items in the search's index in place of that one's.
func (s *Store) PutSection(ctx context.Context, sec Section) error {
	media := sec.Media
	if media == nil {
		media = []string{}
	}
	b, err := json.Marshal(media)
	if err != nil {
		return fmt.Errorf("store: saving section %s of %s: %w", sec.Key, sec.Date, err)
	}
	docs, err := digest.Docs(sec.Items)
	if err != nil {
		return fmt.Errorf("store: saving section %s of %s: %w", sec.Key, sec.Date, err)
	}
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO sections (date, key, title, position, summary, items, item_count, media, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (date, key) DO UPDATE SET title = excluded.title, position = excluded.position, summary = excluded.summary,
	items = excluded.items, item_count = excluded.item_count, media = excluded.media, updated_at = excluded.updated_at`,
			string(sec.Date), sec.Key, sec.Title, sec.Order, sec.Summary, string(sec.Items), sec.ItemCount, string(b), sec.UpdatedAt.UTC(),
		); err != nil {
			return err
		}
		if err := unindex(ctx, tx, `date = ? AND key = ?`, string(sec.Date), sec.Key); err != nil {
			return err
		}
		return index(ctx, tx, sec.Date, sec.Key, docs)
	})
	if err != nil {
		return fmt.Errorf("store: saving section %s of %s: %w", sec.Key, sec.Date, err)
	}
	return nil
}

const sectionColumns = `date, key, title, position, summary, items, item_count, media, updated_at`

func scanSection(row interface{ Scan(...any) error }) (Section, error) {
	var (
		sec         Section
		date, items string
		media       string
	)
	if err := row.Scan(&date, &sec.Key, &sec.Title, &sec.Order, &sec.Summary, &items, &sec.ItemCount, &media, &sec.UpdatedAt); err != nil {
		return Section{}, err
	}
	sec.Date = digest.Date(date)
	sec.Items = json.RawMessage(items)
	if err := json.Unmarshal([]byte(media), &sec.Media); err != nil {
		return Section{}, err
	}
	return sec, nil
}

// Section returns the section of the given key on the given day. It
// reports false when there is none.
func (s *Store) Section(ctx context.Context, date digest.Date, key string) (Section, bool, error) {
	sec, err := scanSection(s.db.QueryRowContext(ctx,
		`SELECT `+sectionColumns+` FROM sections WHERE date = ? AND key = ?`, string(date), key))
	if errors.Is(err, sql.ErrNoRows) {
		return Section{}, false, nil
	}
	if err != nil {
		return Section{}, false, fmt.Errorf("store: reading section %s of %s: %w", key, date, err)
	}
	return sec, true, nil
}

// Digest returns the sections of the given day, in the order they show:
// by Order, then by key. There are none before any arrives.
func (s *Store) Digest(ctx context.Context, date digest.Date) ([]Section, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+sectionColumns+` FROM sections WHERE date = ? ORDER BY position, key`, string(date))
	if err != nil {
		return nil, fmt.Errorf("store: reading the digest of %s: %w", date, err)
	}
	defer rows.Close()
	sections := []Section{}
	for rows.Next() {
		sec, err := scanSection(rows)
		if err != nil {
			return nil, fmt.Errorf("store: reading the digest of %s: %w", date, err)
		}
		sections = append(sections, sec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: reading the digest of %s: %w", date, err)
	}
	return sections, nil
}

// Days returns the days that have a digest, latest first, with their
// sections in the order they show, without their items or media.
func (s *Store) Days(ctx context.Context) ([]Day, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT date, key, title, position, item_count, updated_at FROM sections ORDER BY date DESC, position, key`)
	if err != nil {
		return nil, fmt.Errorf("store: listing the days: %w", err)
	}
	defer rows.Close()
	days := []Day{}
	for rows.Next() {
		var (
			sec  Section
			date string
		)
		if err := rows.Scan(&date, &sec.Key, &sec.Title, &sec.Order, &sec.ItemCount, &sec.UpdatedAt); err != nil {
			return nil, fmt.Errorf("store: listing the days: %w", err)
		}
		sec.Date = digest.Date(date)
		if len(days) == 0 || days[len(days)-1].Date != sec.Date {
			days = append(days, Day{Date: sec.Date})
		}
		last := &days[len(days)-1]
		last.Sections = append(last.Sections, sec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: listing the days: %w", err)
	}
	return days, nil
}

// DeleteSection deletes the section of the given key on the given day. It
// reports false when there was none.
func (s *Store) DeleteSection(ctx context.Context, date digest.Date, key string) (bool, error) {
	var n int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM sections WHERE date = ? AND key = ?`, string(date), key)
		if err != nil {
			return err
		}
		if n, err = res.RowsAffected(); err != nil {
			return err
		}
		return unindex(ctx, tx, `date = ? AND key = ?`, string(date), key)
	})
	if err != nil {
		return false, fmt.Errorf("store: deleting section %s of %s: %w", key, date, err)
	}
	return n > 0, nil
}

// DeleteBefore deletes the digests of the days before date, and returns
// how many days had one.
func (s *Store) DeleteBefore(ctx context.Context, date digest.Date) (int, error) {
	var days int
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(DISTINCT date) FROM sections WHERE date < ?`, string(date)).Scan(&days); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM sections WHERE date < ?`, string(date)); err != nil {
			return err
		}
		return unindex(ctx, tx, `date < ?`, string(date))
	})
	if err != nil {
		return 0, fmt.Errorf("store: deleting the digests before %s: %w", date, err)
	}
	return days, nil
}

// MediaInUse returns the names of the files some section shows.
func (s *Store) MediaInUse(ctx context.Context) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT media FROM sections`)
	if err != nil {
		return nil, fmt.Errorf("store: listing the media in use: %w", err)
	}
	defer rows.Close()
	inUse := map[string]bool{}
	for rows.Next() {
		var (
			value string
			names []string
		)
		if err := rows.Scan(&value); err != nil {
			return nil, fmt.Errorf("store: listing the media in use: %w", err)
		}
		if err := json.Unmarshal([]byte(value), &names); err != nil {
			return nil, fmt.Errorf("store: listing the media in use: %w", err)
		}
		for _, n := range names {
			inUse[n] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: listing the media in use: %w", err)
	}
	return inUse, nil
}

// inTx runs f in a transaction, committed when f succeeds.
func (s *Store) inTx(ctx context.Context, f func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}
