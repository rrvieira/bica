// Package media keeps the images and videos the digests show, which Bica
// fetches from where populators found them, or populators upload. Their
// addresses on Instagram's and Reddit's CDNs are signed and expire in days,
// so the digests of past days would lose them otherwise.
//
// Files are kept in a folder, each named after the SHA-256 of its content
// and its type's extension: the same file is kept once, however many
// digests show it, and a name always means the same content.
package media

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // Registers the decoders whose sizes Describe reads.
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// MaxSize bounds the size of a file: stories and posts' videos take a few
// MB, but X's in 720p some 15 a minute, so this takes them up to about half an
// hour. GET /api/status tells it, for populators choosing a video's size.
const MaxSize = 500 << 20

const (
	// grace keeps a file no digest shows for a while after it was added
	// or used last: an upload waits for the section that shows it, and a
	// fetch for its section to be stored.
	grace = 24 * time.Hour
	// cacheFor is how long the file fetched from an address is taken for
	// what is there, rather than fetched again: a section sent again, or
	// avatars shown every day.
	cacheFor = 48 * time.Hour
	// tempPrefix starts the names of files being written.
	tempPrefix = ".incoming-"
	// userAgent is a browser's: some CDNs refuse other clients.
	userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36"
	accept    = "image/avif,image/webp,image/apng,image/*,video/*;q=0.9,*/*;q=0.8"
)

// The kinds of file kept, by content type.
var kinds = map[string]struct{ ext, typ string }{
	"image/jpeg":      {"jpg", "image"},
	"image/png":       {"png", "image"},
	"image/gif":       {"gif", "image"},
	"image/webp":      {"webp", "image"},
	"image/avif":      {"avif", "image"},
	"video/mp4":       {"mp4", "video"},
	"video/webm":      {"webm", "video"},
	"video/quicktime": {"mov", "video"},
}

var byExt = func() map[string]string {
	m := map[string]string{}
	for ct, k := range kinds {
		m[k.ext] = ct
	}
	return m
}()

var namePattern = regexp.MustCompile(`^[0-9a-f]{64}\.([a-z0-9]+)$`)

// ValidName reports whether name may be the name of a file kept.
func ValidName(name string) bool {
	m := namePattern.FindStringSubmatch(name)
	return m != nil && byExt[m[1]] != ""
}

var (
	// ErrNotFound is the error of a file that isn't kept.
	ErrNotFound = errors.New("no such file")
	// ErrUnsupported is the error of a file that isn't an image or a video
	// of a kind kept.
	ErrUnsupported = errors.New("not a JPEG, PNG, GIF, WebP or AVIF image, nor an MP4, WebM or QuickTime video")
	// ErrEmpty is the error of a file of no bytes.
	ErrEmpty = errors.New("empty file")
	// ErrTooLarge is the error of a file over MaxSize.
	ErrTooLarge = fmt.Errorf("larger than %d MB", MaxSize>>20)
)

// File is a file kept.
type File struct {
	Name        string
	ContentType string
	// Type is "image" or "video".
	Type string
	Size int64
	// Width and Height are those of JPEG, PNG and GIF images, 0 for the
	// others.
	Width, Height int
}

// Library is the folder of files kept.
type Library struct {
	dir    string
	client *http.Client
	logger *slog.Logger
	now    func() time.Time

	// mu is held for reading while a file is added or used, and for
	// writing while those no digest shows are removed.
	mu sync.RWMutex

	// cacheMu guards fetched.
	cacheMu sync.Mutex
	// fetched holds what fetching an address got lately, by address.
	fetched map[string]fetch

	// usageMu guards files and bytes, how many files are kept and their
	// size.
	usageMu sync.Mutex
	files   int
	bytes   int64
}

type fetch struct {
	name string
	at   time.Time
}

// Open returns the library in dir, which it creates if needed. Files are
// fetched with client.
func Open(dir string, client *http.Client, logger *slog.Logger) (*Library, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("media: %w", err)
	}
	l := &Library{dir: dir, client: client, logger: logger, now: time.Now, fetched: map[string]fetch{}}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("media: %w", err)
	}
	for _, e := range entries {
		if info, err := e.Info(); err == nil && ValidName(e.Name()) {
			l.files++
			l.bytes += info.Size()
		}
	}
	return l, nil
}

// Usage returns how many files are kept, and their size in bytes.
func (l *Library) Usage() (files int, bytes int64) {
	l.usageMu.Lock()
	defer l.usageMu.Unlock()
	return l.files, l.bytes
}

// Fetch fetches the file at url, unless it was lately, and keeps it.
func (l *Library) Fetch(ctx context.Context, url string) (File, error) {
	if f, ok := l.cached(url); ok {
		return f, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return File{}, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", accept)
	resp, err := l.client.Do(req)
	if err != nil {
		return File{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return File{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > MaxSize {
		return File{}, ErrTooLarge
	}
	f, err := l.Add(resp.Body, resp.Header.Get("Content-Type"))
	if err != nil {
		return File{}, err
	}
	l.cacheMu.Lock()
	l.fetched[url] = fetch{name: f.Name, at: l.now()}
	l.cacheMu.Unlock()
	return f, nil
}

// cached returns the file fetched from url lately, if it is still kept.
func (l *Library) cached(url string) (File, bool) {
	l.cacheMu.Lock()
	c, ok := l.fetched[url]
	l.cacheMu.Unlock()
	if !ok || l.now().Sub(c.at) > cacheFor {
		return File{}, false
	}
	f, err := l.Use(c.name)
	return f, err == nil
}

// Add keeps the file r reads. declared is the content type it was given
// with, if any, which is trusted only for files whose content doesn't tell
// their type (AVIF, QuickTime).
func (l *Library) Add(r io.Reader, declared string) (File, error) {
	head := make([]byte, 512)
	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return File{}, err
	}
	if n == 0 {
		return File{}, ErrEmpty
	}
	head = head[:n]
	ct, ok := detect(head, declared)
	if !ok {
		return File{}, fmt.Errorf("%w: %s", ErrUnsupported, http.DetectContentType(head))
	}

	tmp, err := os.CreateTemp(l.dir, tempPrefix+"*")
	if err != nil {
		return File{}, fmt.Errorf("media: %w", err)
	}
	defer func() {
		_ = tmp.Close()           // Closed already, unless writing failed.
		_ = os.Remove(tmp.Name()) // Renamed already, unless something failed.
	}()
	h := sha256.New()
	size, err := io.Copy(io.MultiWriter(tmp, h), io.MultiReader(bytes.NewReader(head), io.LimitReader(r, MaxSize+1-int64(n))))
	if err != nil {
		return File{}, err
	}
	if size > MaxSize {
		return File{}, ErrTooLarge
	}
	if err := tmp.Close(); err != nil {
		return File{}, fmt.Errorf("media: %w", err)
	}
	name := hex.EncodeToString(h.Sum(nil)) + "." + kinds[ct].ext

	l.mu.RLock()
	defer l.mu.RUnlock()
	path := filepath.Join(l.dir, name)
	if err := l.touch(path); err == nil {
		// Kept already.
		return l.describe(name)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return File{}, fmt.Errorf("media: %w", err)
	}
	l.usageMu.Lock()
	l.files++
	l.bytes += size
	l.usageMu.Unlock()
	return l.describe(name)
}

// detect returns the content type of a file that starts with head, and
// reports whether it is of a kind kept.
func detect(head []byte, declared string) (string, bool) {
	sniffed := http.DetectContentType(head)
	if _, ok := kinds[sniffed]; ok {
		return sniffed, true
	}
	if sniffed != "application/octet-stream" {
		// Text, an HTML error page say, whatever it was declared as.
		return "", false
	}
	mt, _, _ := mime.ParseMediaType(declared)
	_, ok := kinds[mt]
	return mt, ok
}

// Use returns the file with the given name, and keeps it from being
// removed for a while, since a digest is about to show it.
func (l *Library) Use(name string) (File, error) {
	if !ValidName(name) {
		return File{}, ErrNotFound
	}
	l.mu.RLock()
	defer l.mu.RUnlock()
	if err := l.touch(filepath.Join(l.dir, name)); err != nil {
		return File{}, ErrNotFound
	}
	return l.describe(name)
}

func (l *Library) touch(path string) error {
	now := l.now()
	return os.Chtimes(path, now, now)
}

// describe returns what the file with the given name is.
func (l *Library) describe(name string) (File, error) {
	ct := byExt[strings.TrimPrefix(filepath.Ext(name), ".")]
	path := filepath.Join(l.dir, name)
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return File{}, ErrNotFound
	}
	if err != nil {
		return File{}, fmt.Errorf("media: %w", err)
	}
	f := File{Name: name, ContentType: ct, Type: kinds[ct].typ, Size: info.Size()}
	if f.Type == "image" {
		if r, err := os.Open(path); err == nil {
			if cfg, _, err := image.DecodeConfig(r); err == nil {
				f.Width, f.Height = cfg.Width, cfg.Height
			}
			_ = r.Close() // Only read.
		}
	}
	return f, nil
}

// Open opens the file with the given name, to serve it, and returns its
// content type.
func (l *Library) Open(name string) (*os.File, string, error) {
	if !ValidName(name) {
		return nil, "", ErrNotFound
	}
	f, err := os.Open(filepath.Join(l.dir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("media: %w", err)
	}
	return f, byExt[strings.TrimPrefix(filepath.Ext(name), ".")], nil
}

// Swept is what a sweep removed.
type Swept struct {
	Files int
	Bytes int64
}

// Sweep removes the files no digest shows, as inUse tells by name, unless
// they were added or used lately, and what was left of failed writes.
func (l *Library) Sweep(ctx context.Context, inUse func(context.Context) (map[string]bool, error)) (Swept, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	keep, err := inUse(ctx)
	if err != nil {
		return Swept{}, err
	}
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return Swept{}, fmt.Errorf("media: %w", err)
	}
	var (
		swept        Swept
		files        int
		bytes        int64
		removeBefore = l.now().Add(-grace)
	)
	for _, e := range entries {
		name := e.Name()
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		recent := info.ModTime().After(removeBefore)
		switch {
		case strings.HasPrefix(name, tempPrefix):
			if !recent {
				_ = os.Remove(filepath.Join(l.dir, name)) // Tried again next time.
			}
			continue
		case !ValidName(name):
			continue
		case keep[name] || recent:
			files++
			bytes += info.Size()
			continue
		}
		if err := os.Remove(filepath.Join(l.dir, name)); err != nil {
			l.logger.Warn("removing a file", "name", name, "error", err)
			files++
			bytes += info.Size()
			continue
		}
		swept.Files++
		swept.Bytes += info.Size()
	}

	l.usageMu.Lock()
	l.files, l.bytes = files, bytes
	l.usageMu.Unlock()

	l.cacheMu.Lock()
	for url, c := range l.fetched {
		if l.now().Sub(c.at) > cacheFor {
			delete(l.fetched, url)
		}
	}
	l.cacheMu.Unlock()
	return swept, nil
}
