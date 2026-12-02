package store

import (
	"context"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/rrvieira/bica/internal/digest"
	"github.com/rrvieira/bica/internal/settings"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "bica.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestOpenMakesThePrivateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bica.db")
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("database mode = %v, %v", info.Mode(), err)
	}
	// Opening it again runs no migration twice.
	s, err = Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
}

func TestSettings(t *testing.T) {
	s, ctx := open(t), context.Background()
	if _, found, err := s.Settings(ctx); found || err != nil {
		t.Errorf("settings before any = %v, %v", found, err)
	}
	if err := s.SaveSettings(ctx, settings.Settings{RetentionDays: 30}); err != nil {
		t.Fatal(err)
	}
	if got, found, err := s.Settings(ctx); !found || err != nil || got.RetentionDays != 30 {
		t.Errorf("settings = %+v, %v, %v", got, found, err)
	}
}

func section(date digest.Date, key string, order int, media ...string) Section {
	return Section{
		Date: date, Key: key, Title: "Title of " + key, Order: order,
		Items: json.RawMessage(`[{"type":"article","title":"A"}]`), ItemCount: 1,
		Media: media, UpdatedAt: time.Date(2026, 12, 2, 6, 30, 0, 0, time.UTC),
	}
}

func TestSections(t *testing.T) {
	s, ctx := open(t), context.Background()
	for _, sec := range []Section{
		section("2026-12-01", "reddit", 30, "a.jpg"),
		section("2026-12-02", "x", 40, "b.jpg", "c.mp4"),
		section("2026-12-02", "reddit", 30, "a.jpg"),
		section("2026-12-02", "sports", 10),
		section("2026-11-20", "x", 40, "d.jpg"),
	} {
		if err := s.PutSection(ctx, sec); err != nil {
			t.Fatal(err)
		}
	}

	// Sent again, a section replaces the one before.
	changed := section("2026-12-02", "x", 40, "e.jpg")
	changed.Title, changed.Summary = "X", "Quiet day"
	if err := s.PutSection(ctx, changed); err != nil {
		t.Fatal(err)
	}
	got, found, err := s.Section(ctx, "2026-12-02", "x")
	if err != nil || !found || got.Title != "X" || got.Summary != "Quiet day" || !slices.Equal(got.Media, []string{"e.jpg"}) || string(got.Items) != `[{"type":"article","title":"A"}]` || !got.UpdatedAt.Equal(changed.UpdatedAt) {
		t.Errorf("section = %+v, %v, %v", got, found, err)
	}
	if _, found, err := s.Section(ctx, "2026-12-03", "x"); found || err != nil {
		t.Errorf("a missing section = %v, %v", found, err)
	}

	d, err := s.Digest(ctx, "2026-12-02")
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, sec := range d {
		keys = append(keys, sec.Key)
	}
	if !slices.Equal(keys, []string{"sports", "reddit", "x"}) {
		t.Errorf("sections of the day = %v", keys)
	}
	if d, err := s.Digest(ctx, "2026-12-03"); err != nil || d == nil || len(d) != 0 {
		t.Errorf("a day without a digest = %v, %v", d, err)
	}

	days, err := s.Days(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var dates []digest.Date
	for _, day := range days {
		dates = append(dates, day.Date)
	}
	if !slices.Equal(dates, []digest.Date{"2026-12-02", "2026-12-01", "2026-11-20"}) || len(days[0].Sections) != 3 || days[0].Sections[0].Key != "sports" {
		t.Errorf("days = %+v", days)
	}

	inUse, err := s.MediaInUse(ctx)
	if err != nil || !slices.Equal(slices.Sorted(maps.Keys(inUse)), []string{"a.jpg", "d.jpg", "e.jpg"}) {
		t.Errorf("media in use = %v, %v", inUse, err)
	}

	if deleted, err := s.DeleteSection(ctx, "2026-12-02", "sports"); !deleted || err != nil {
		t.Errorf("DeleteSection = %v, %v", deleted, err)
	}
	if deleted, err := s.DeleteSection(ctx, "2026-12-02", "sports"); deleted || err != nil {
		t.Errorf("DeleteSection again = %v, %v", deleted, err)
	}

	if n, err := s.DeleteBefore(ctx, "2026-12-02"); n != 2 || err != nil {
		t.Errorf("DeleteBefore = %d, %v", n, err)
	}
	if days, _ := s.Days(ctx); len(days) != 1 || days[0].Date != "2026-12-02" {
		t.Errorf("days after DeleteBefore = %+v", days)
	}
	if inUse, _ := s.MediaInUse(ctx); !slices.Equal(slices.Sorted(maps.Keys(inUse)), []string{"a.jpg", "e.jpg"}) {
		t.Errorf("media in use after DeleteBefore = %v", inUse)
	}
}
