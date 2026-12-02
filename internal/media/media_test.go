package media

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pngBytes(t *testing.T, w, h int, c color.Color) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// mp4Head is the start of an MP4 file, enough to tell its type.
var mp4Head = append([]byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0, 0, 0, 0, 'm', 'p', '4', '2', 'i', 's', 'o', 'm'}, make([]byte, 100)...)

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func respond(status int, contentType string, body []byte) *http.Response {
	return &http.Response{
		StatusCode:    status,
		Header:        http.Header{"Content-Type": {contentType}},
		Body:          io.NopCloser(bytes.NewReader(body)),
		ContentLength: int64(len(body)),
	}
}

func open(t *testing.T, rt roundTripper) *Library {
	t.Helper()
	l, err := Open(filepath.Join(t.TempDir(), "media"), &http.Client{Transport: rt}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestAdd(t *testing.T) {
	l := open(t, nil)
	red := pngBytes(t, 4, 3, color.RGBA{255, 0, 0, 255})
	f, err := l.Add(bytes.NewReader(red), "application/octet-stream")
	if err != nil {
		t.Fatal(err)
	}
	if !ValidName(f.Name) || !strings.HasSuffix(f.Name, ".png") || f.Type != "image" || f.ContentType != "image/png" || f.Width != 4 || f.Height != 3 || f.Size != int64(len(red)) {
		t.Errorf("file = %+v", f)
	}
	// The same content is kept once, under the same name.
	again, err := l.Add(bytes.NewReader(red), "image/png")
	if err != nil || again.Name != f.Name {
		t.Errorf("adding again = %+v, %v", again, err)
	}
	if files, size := l.Usage(); files != 1 || size != int64(len(red)) {
		t.Errorf("usage = %d files, %d bytes", files, size)
	}

	video, err := l.Add(bytes.NewReader(mp4Head), "")
	if err != nil || video.Type != "video" || !strings.HasSuffix(video.Name, ".mp4") {
		t.Errorf("video = %+v, %v", video, err)
	}
	// QuickTime isn't told by its content: its declared type is trusted.
	mov := append([]byte{0, 0, 0, 0x14, 'f', 't', 'y', 'p', 'q', 't', ' ', ' '}, make([]byte, 50)...)
	if f, err := l.Add(bytes.NewReader(mov), "video/quicktime"); err != nil || !strings.HasSuffix(f.Name, ".mov") {
		t.Errorf("QuickTime = %+v, %v", f, err)
	}

	for _, c := range []struct{ body, declared string }{
		{"<html>Not found</html>", "image/jpeg"},
		{"<svg xmlns='http://www.w3.org/2000/svg'/>", "image/svg+xml"},
		{"\x00\x01\x02binary", "application/pdf"},
	} {
		if _, err := l.Add(strings.NewReader(c.body), c.declared); !errors.Is(err, ErrUnsupported) {
			t.Errorf("Add(%q, %s) = %v", c.body, c.declared, err)
		}
	}
	if _, err := l.Add(strings.NewReader(""), "image/png"); err == nil {
		t.Error("an empty file was kept")
	}
	if entries, _ := os.ReadDir(l.dir); len(entries) != 3 {
		t.Errorf("the folder holds %d files, want 3", len(entries))
	}
}

func TestFetch(t *testing.T) {
	blue := pngBytes(t, 2, 2, color.RGBA{0, 0, 255, 255})
	calls := 0
	l := open(t, func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Header.Get("User-Agent") == "" {
			t.Error("no User-Agent")
		}
		switch r.URL.Path {
		case "/blue.png":
			return respond(http.StatusOK, "image/png", blue), nil
		case "/gone.jpg":
			return respond(http.StatusForbidden, "text/html", []byte("URL signature expired")), nil
		case "/page.jpg":
			return respond(http.StatusOK, "image/jpeg", []byte("<!doctype html><p>Log in")), nil
		case "/huge.mp4":
			resp := respond(http.StatusOK, "video/mp4", mp4Head)
			resp.ContentLength = MaxSize + 1
			return resp, nil
		}
		t.Errorf("unexpected request for %s", r.URL)
		return respond(http.StatusNotFound, "text/plain", nil), nil
	})
	ctx := context.Background()
	f, err := l.Fetch(ctx, "https://cdn.test/blue.png")
	if err != nil || f.Width != 2 {
		t.Fatalf("Fetch = %+v, %v", f, err)
	}
	// Fetched lately: not fetched again.
	if again, err := l.Fetch(ctx, "https://cdn.test/blue.png"); err != nil || again.Name != f.Name || calls != 1 {
		t.Errorf("fetching again = %+v, %v, after %d requests", again, err, calls)
	}
	if _, err := l.Fetch(ctx, "https://cdn.test/gone.jpg"); err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("a 403 = %v", err)
	}
	if _, err := l.Fetch(ctx, "https://cdn.test/page.jpg"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("an HTML page = %v", err)
	}
	if _, err := l.Fetch(ctx, "https://cdn.test/huge.mp4"); !errors.Is(err, ErrTooLarge) {
		t.Errorf("a huge video = %v", err)
	}

	// Once its file is removed, it is fetched again.
	if err := os.Remove(filepath.Join(l.dir, f.Name)); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Fetch(ctx, "https://cdn.test/blue.png"); err != nil || calls != 5 {
		t.Errorf("fetching a removed file = %v, after %d requests", err, calls)
	}
}

func TestUseAndOpen(t *testing.T) {
	l := open(t, nil)
	f, err := l.Add(bytes.NewReader(pngBytes(t, 1, 1, color.White)), "")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := l.Use(f.Name); err != nil || got != f {
		t.Errorf("Use = %+v, %v", got, err)
	}
	for _, name := range []string{"../media.go", strings.Repeat("a", 64) + ".png", strings.Repeat("a", 64) + ".svg", "x.png"} {
		if _, err := l.Use(name); !errors.Is(err, ErrNotFound) {
			t.Errorf("Use(%q) = %v", name, err)
		}
		if _, _, err := l.Open(name); !errors.Is(err, ErrNotFound) {
			t.Errorf("Open(%q) = %v", name, err)
		}
	}
	r, ct, err := l.Open(f.Name)
	if err != nil || ct != "image/png" {
		t.Fatalf("Open = %q, %v", ct, err)
	}
	_ = r.Close()
}

func TestSweep(t *testing.T) {
	l := open(t, nil)
	now := time.Date(2026, 12, 2, 7, 0, 0, 0, time.UTC)
	l.now = func() time.Time { return now }
	add := func(c color.Color) File {
		f, err := l.Add(bytes.NewReader(pngBytes(t, 1, 1, c)), "")
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	shown, old, recent := add(color.White), add(color.Black), add(color.Gray{128})
	stale, err := os.CreateTemp(l.dir, tempPrefix+"*")
	if err != nil {
		t.Fatal(err)
	}
	_ = stale.Close()
	other := filepath.Join(l.dir, "notes.txt")
	if err := os.WriteFile(other, []byte("not a file of Bica's"), 0o600); err != nil {
		t.Fatal(err)
	}
	long := now.Add(-2 * grace)
	for _, name := range []string{shown.Name, old.Name, filepath.Base(stale.Name())} {
		if err := os.Chtimes(filepath.Join(l.dir, name), long, long); err != nil {
			t.Fatal(err)
		}
	}

	swept, err := l.Sweep(context.Background(), func(context.Context) (map[string]bool, error) {
		return map[string]bool{shown.Name: true}, nil
	})
	if err != nil || swept.Files != 1 || swept.Bytes != old.Size {
		t.Errorf("Sweep = %+v, %v", swept, err)
	}
	for name, want := range map[string]bool{shown.Name: true, old.Name: false, recent.Name: true, filepath.Base(stale.Name()): false, "notes.txt": true} {
		if _, err := os.Stat(filepath.Join(l.dir, name)); (err == nil) != want {
			t.Errorf("%s kept = %v, want %v", name, err == nil, want)
		}
	}
	if files, _ := l.Usage(); files != 2 {
		t.Errorf("usage after the sweep = %d files", files)
	}

	// A file used again is kept for a while.
	if err := os.Chtimes(filepath.Join(l.dir, shown.Name), long, long); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Use(shown.Name); err != nil {
		t.Fatal(err)
	}
	if swept, err := l.Sweep(context.Background(), func(context.Context) (map[string]bool, error) { return nil, nil }); err != nil || swept.Files != 0 {
		t.Errorf("Sweep of files used lately = %+v, %v", swept, err)
	}
}
