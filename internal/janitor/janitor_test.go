package janitor

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"log/slog"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/rrvieira/bica/internal/digest"
	"github.com/rrvieira/bica/internal/media"
	"github.com/rrvieira/bica/internal/store"
)

func TestClean(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	st, err := store.Open(ctx, filepath.Join(dir, "bica.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	lib, err := media.Open(filepath.Join(dir, "media"), http.DefaultClient, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}

	add := func(c color.Color) string {
		img := image.NewGray(image.Rect(0, 0, 1, 1))
		img.Set(0, 0, c)
		var b bytes.Buffer
		_ = png.Encode(&b, img)
		f, err := lib.Add(&b, "image/png")
		if err != nil {
			t.Fatal(err)
		}
		return f.Name
	}
	oldFile, keptFile := add(color.Black), add(color.White)
	for date, name := range map[digest.Date]string{"2026-11-01": oldFile, "2026-11-30": keptFile} {
		if err := st.PutSection(ctx, store.Section{Date: date, Key: "x", Title: "X", Items: json.RawMessage(`[]`), Media: []string{name}}); err != nil {
			t.Fatal(err)
		}
	}

	days := 0
	now := func() time.Time { return time.Date(2026, 12, 2, 7, 0, 0, 0, time.UTC) }
	j := New(st, lib, func() int { return days }, now, slog.New(slog.DiscardHandler))
	// Keeping every day deletes nothing.
	if err := j.Clean(ctx); err != nil {
		t.Fatal(err)
	}
	if d, _ := st.Days(ctx); len(d) != 2 {
		t.Errorf("days kept forever = %d", len(d))
	}

	// 3 days are today, the 1st and the 30th.
	days = 3
	if err := j.Clean(ctx); err != nil {
		t.Fatal(err)
	}
	if d, _ := st.Days(ctx); len(d) != 1 || d[0].Date != "2026-11-30" {
		t.Errorf("days kept = %+v", d)
	}
	// The file only the old digest showed was added lately: it waits.
	if _, err := lib.Use(oldFile); err != nil {
		t.Errorf("a recent file was deleted: %v", err)
	}
}
