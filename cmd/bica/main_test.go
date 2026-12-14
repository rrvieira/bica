package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// now is the test's time: 7:00 in Lisbon on 2 December 2026.
func now() time.Time {
	loc, err := time.LoadLocation("Europe/Lisbon")
	if err != nil {
		panic(err)
	}
	return time.Date(2026, 12, 2, 7, 0, 0, 0, loc)
}

// app is a running Bica.
type app struct {
	t    *testing.T
	base string
}

// start runs Bica with its data in dir, against cdn, until the test ends
// or the returned function is called.
func start(t *testing.T, dir string, cdn http.RoundTripper) (*app, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	env := map[string]string{
		"DATABASE_PATH": filepath.Join(dir, "bica.db"),
		"MEDIA_PATH":    filepath.Join(dir, "media"),
		"LOG_LEVEL":     "debug",
	}
	assets := fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>Bica</title>")}}
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, func(k string) string { return env[k] }, io.Discard, ln, cdn, assets, now)
	}()
	stop := func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("run: %v", err)
		}
	}
	t.Cleanup(func() {
		if ctx.Err() == nil {
			stop()
		}
	})
	return &app{t: t, base: "http://" + ln.Addr().String()}, stop
}

// send sends a request with body, of the given content type unless empty,
// checks the status code, and decodes the JSON response into out, unless
// nil. It returns the response's body.
func (a *app) send(method, path, contentType string, body []byte, want int, out any) []byte {
	a.t.Helper()
	req, err := http.NewRequest(method, a.base+path, bytes.NewReader(body))
	if err != nil {
		a.t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != want {
		a.t.Fatalf("%s %s: status %d, want %d: %s", method, path, resp.StatusCode, want, b)
	}
	if out != nil {
		if err := json.Unmarshal(b, out); err != nil {
			a.t.Fatalf("%s %s: decoding %s: %v", method, path, b, err)
		}
	}
	return b
}

// call sends body as JSON, unless nil.
func (a *app) call(method, path string, body any, want int, out any) []byte {
	a.t.Helper()
	if body == nil {
		return a.send(method, path, "", nil, want, out)
	}
	b, ok := body.([]byte)
	if !ok {
		var err error
		if b, err = json.Marshal(body); err != nil {
			a.t.Fatal(err)
		}
	}
	return a.send(method, path, "application/json", b, want, out)
}

type section struct {
	Date      string            `json:"date"`
	Key       string            `json:"key"`
	Title     string            `json:"title"`
	Order     int               `json:"order"`
	UpdatedAt time.Time         `json:"updatedAt"`
	Items     []json.RawMessage `json:"items"`
}

type putResult struct {
	Section  section           `json:"section"`
	Warnings map[string]string `json:"warnings"`
}

type problemsResult struct {
	Error    string            `json:"error"`
	Problems map[string]string `json:"problems"`
}

var sampleURL = regexp.MustCompile(`"sample:([a-z]+)/(\d+)"`)

// sample returns the sections of the sample day, by key, with their files
// on the fake CDN.
func sample(t *testing.T) map[string][]byte {
	t.Helper()
	files, err := filepath.Glob("../sample/sections/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no sample sections: %v", err)
	}
	sections := map[string][]byte{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		key := strings.TrimSuffix(filepath.Base(f), ".json")
		sections[key] = sampleURL.ReplaceAll(b, []byte(`"https://cdn.test/$1/$2.png"`))
	}
	return sections
}

func TestEndToEnd(t *testing.T) {
	dir := t.TempDir()
	cdn := &fakeCDN{t: t}
	a, stop := start(t, dir, cdn)

	var status struct {
		Today         string `json:"today"`
		Latest        string `json:"latest"`
		Days          int    `json:"days"`
		RetentionDays int    `json:"retentionDays"`
		Media         struct {
			Files       int   `json:"files"`
			MaxFileSize int64 `json:"maxFileSize"`
		} `json:"media"`
	}
	a.call("GET", "/api/status", nil, http.StatusOK, &status)
	if status.Today != "2026-12-02" || status.Latest != "" || status.Days != 0 || status.RetentionDays != 90 || status.Media.MaxFileSize != 500<<20 {
		t.Errorf("status before any digest = %+v", status)
	}
	var empty struct {
		Date     string    `json:"date"`
		Sections []section `json:"sections"`
	}
	a.call("GET", "/api/digests/today", nil, http.StatusOK, &empty)
	if empty.Date != "2026-12-02" || empty.Sections == nil || len(empty.Sections) != 0 {
		t.Errorf("today's digest before any section = %+v", empty)
	}

	// Every sample section is taken, and shows its files from Bica.
	for key, body := range sample(t) {
		var res putResult
		a.call("PUT", "/api/digests/today/sections/"+key, body, http.StatusOK, &res)
		if len(res.Warnings) > 0 {
			t.Errorf("%s: warnings %v", key, res.Warnings)
		}
		if res.Section.Date != "2026-12-02" || res.Section.Key != key || len(res.Section.Items) == 0 {
			t.Errorf("%s: stored as %+v", key, res.Section)
		}
		for _, item := range res.Section.Items {
			if bytes.Contains(item, []byte("cdn.test")) {
				t.Errorf("%s: an item still shows a file of the CDN: %s", key, item)
			}
		}
	}
	fetched := cdn.count()

	var digest struct {
		Date     string    `json:"date"`
		Sections []section `json:"sections"`
	}
	a.call("GET", "/api/digests/2026-12-02", nil, http.StatusOK, &digest)
	var keys []string
	for _, s := range digest.Sections {
		keys = append(keys, s.Key)
	}
	if !slices.Equal(keys, []string{"desportivos", "jornal", "reddit", "x", "instagram"}) {
		t.Errorf("sections = %v", keys)
	}

	// The files are kept, and served.
	var cover struct {
		Image struct {
			Type   string `json:"type"`
			URL    string `json:"url"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"image"`
	}
	if err := json.Unmarshal(digest.Sections[0].Items[0], &cover); err != nil {
		t.Fatal(err)
	}
	if cover.Image.Type != "image" || !strings.HasPrefix(cover.Image.URL, "/api/media/") || cover.Image.Width != 60 || cover.Image.Height != 80 {
		t.Errorf("a cover's image = %+v", cover.Image)
	}
	resp, err := http.Get(a.base + cover.Image.URL)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/png" || !strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
		t.Errorf("serving a file: %d %v", resp.StatusCode, resp.Header)
	}
	a.call("GET", "/api/media/"+strings.Repeat("0", 64)+".png", nil, http.StatusNotFound, nil)
	a.call("GET", "/api/media/..%2Fbica.db", nil, http.StatusNotFound, nil)

	// Sent again, a section replaces the one before, and its files aren't
	// fetched again.
	var again putResult
	a.call("PUT", "/api/digests/2026-12-02/sections/x", sample(t)["x"], http.StatusOK, &again)
	if cdn.count() != fetched {
		t.Errorf("sending a section again fetched %d files again", cdn.count()-fetched)
	}

	// A file that can't be fetched keeps its address, and is told.
	var warned putResult
	a.call("PUT", "/api/digests/today/sections/odd", map[string]any{
		"title": "Odd",
		"items": []any{map[string]any{
			"type": "tweet", "author": map[string]any{"handle": "@someone"}, "text": "Hi",
			"media": []any{map[string]any{"url": "https://cdn.test/expired.jpg"}, map[string]any{"url": "https://cdn.test/clip.mp4"}},
		}},
	}, http.StatusOK, &warned)
	if w := warned.Warnings["items[0].media[0].url"]; !strings.Contains(w, "403") || len(warned.Warnings) != 1 {
		t.Errorf("warnings = %v", warned.Warnings)
	}
	var tweet struct {
		Author struct {
			Handle string `json:"handle"`
		} `json:"author"`
		Media []struct {
			Type string `json:"type"`
			URL  string `json:"url"`
		} `json:"media"`
	}
	if err := json.Unmarshal(warned.Section.Items[0], &tweet); err != nil {
		t.Fatal(err)
	}
	if tweet.Author.Handle != "someone" || tweet.Media[0].URL != "https://cdn.test/expired.jpg" || tweet.Media[0].Type != "image" ||
		tweet.Media[1].Type != "video" || !strings.HasSuffix(tweet.Media[1].URL, ".mp4") {
		t.Errorf("tweet = %+v", tweet)
	}

	// A file uploaded is shown by the address it was given.
	var up struct {
		URL    string `json:"url"`
		Type   string `json:"type"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	}
	a.send("POST", "/api/media", "image/png", pngOf(30, 20, 9), http.StatusCreated, &up)
	if !strings.HasPrefix(up.URL, "/api/media/") || up.Type != "image" || up.Width != 30 || up.Height != 20 {
		t.Errorf("upload = %+v", up)
	}
	a.send("POST", "/api/media", "image/jpeg", []byte("<html>no</html>"), http.StatusUnprocessableEntity, nil)
	a.call("PUT", "/api/digests/today/sections/odd", map[string]any{
		"title": "Odd", "items": []any{map[string]any{"type": "cover", "source": "Uploaded", "image": map[string]any{"url": up.URL}}},
	}, http.StatusOK, nil)

	// What is wrong is told by field.
	var bad problemsResult
	a.call("PUT", "/api/digests/today/sections/odd", map[string]any{
		"title": "Odd",
		"items": []any{
			map[string]any{"type": "cover", "source": "Gone", "image": map[string]any{"url": "/api/media/" + strings.Repeat("a", 64) + ".jpg"}},
			map[string]any{"type": "instagram_post", "author": map[string]any{"handle": "x"}, "media": []any{}},
		},
	}, http.StatusUnprocessableEntity, &bad)
	if bad.Problems["items[1].media"] == "" || len(bad.Problems) != 1 {
		t.Errorf("problems = %v", bad.Problems)
	}
	a.call("PUT", "/api/digests/today/sections/odd", map[string]any{
		"title": "Odd", "items": []any{map[string]any{"type": "cover", "source": "Gone", "image": map[string]any{"url": "/api/media/" + strings.Repeat("a", 64) + ".jpg"}}},
	}, http.StatusUnprocessableEntity, &bad)
	if !strings.Contains(bad.Problems["items[0].image.url"], "POST /api/media") {
		t.Errorf("a file not uploaded = %v", bad.Problems)
	}
	var noScore problemsResult
	a.call("PUT", "/api/digests/today/sections/odd", map[string]any{
		"title": "Odd", "items": []any{map[string]any{
			"type": "match", "status": "finished", "kickoff": "2026-12-01T20:00:00Z", "competition": map[string]any{"name": "Liga"},
			"home": map[string]any{"name": "A", "score": 1}, "away": map[string]any{"name": "B"},
		}},
	}, http.StatusUnprocessableEntity, &noScore)
	if noScore.Problems["items[0].away.score"] == "" || len(noScore.Problems) != 1 {
		t.Errorf("a finished game without a score = %v", noScore.Problems)
	}
	a.call("PUT", "/api/digests/today/sections/Odd", map[string]any{"title": "Odd", "items": []any{}}, http.StatusUnprocessableEntity, &bad)
	a.call("PUT", "/api/digests/today/sections/odd", map[string]any{"title": "Odd", "items": []any{}, "colour": "red"}, http.StatusBadRequest, nil)
	a.send("PUT", "/api/digests/today/sections/odd", "text/plain", []byte(`{"title": "Odd", "items": []}`), http.StatusUnsupportedMediaType, nil)
	a.call("PUT", "/api/digests/2026-12-04/sections/odd", map[string]any{"title": "Odd", "items": []any{}}, http.StatusBadRequest, nil)
	a.call("PUT", "/api/digests/yesterday/sections/odd", map[string]any{"title": "Odd", "items": []any{}}, http.StatusBadRequest, nil)
	// Tomorrow is fine: a populator ahead of Bica's clock.
	a.call("PUT", "/api/digests/2026-12-03/sections/odd", map[string]any{"title": "Odd", "items": []any{}}, http.StatusOK, nil)

	var one section
	a.call("GET", "/api/digests/today/sections/odd", nil, http.StatusOK, &one)
	if one.Title != "Odd" || len(one.Items) != 1 {
		t.Errorf("section = %+v", one)
	}
	a.call("DELETE", "/api/digests/today/sections/odd", nil, http.StatusNoContent, nil)
	a.call("DELETE", "/api/digests/today/sections/odd", nil, http.StatusNotFound, nil)
	a.call("GET", "/api/digests/today/sections/odd", nil, http.StatusNotFound, nil)
	a.call("DELETE", "/api/digests/2026-12-03/sections/odd", nil, http.StatusNoContent, nil)

	// An older digest, and the list of days.
	a.call("PUT", "/api/digests/2026-11-30/sections/jornal", sample(t)["jornal"], http.StatusOK, nil)
	var days struct {
		Today string `json:"today"`
		Days  []struct {
			Date     string `json:"date"`
			Sections []struct {
				Key   string `json:"key"`
				Items int    `json:"items"`
			} `json:"sections"`
		} `json:"days"`
	}
	a.call("GET", "/api/digests", nil, http.StatusOK, &days)
	if days.Today != "2026-12-02" || len(days.Days) != 2 || days.Days[0].Date != "2026-12-02" || len(days.Days[0].Sections) != 5 || days.Days[1].Sections[0].Items != 5 {
		t.Errorf("days = %+v", days)
	}

	// A search of every day kept, today's first: the paper's article, and
	// a post on X about it.
	var found struct {
		Total   int `json:"total"`
		Results []struct {
			Date         string `json:"date"`
			Section      string `json:"section"`
			SectionTitle string `json:"sectionTitle"`
			Item         int    `json:"item"`
			Type         string `json:"type"`
			Title        []struct {
				Text  string `json:"text"`
				Match bool   `json:"match"`
			} `json:"title"`
		} `json:"results"`
	}
	a.call("GET", "/api/search?q=orcamento+municipio", nil, http.StatusOK, &found)
	if found.Total != 3 || len(found.Results) != 3 || found.Results[1].Section != "x" || found.Results[2].Date != "2026-11-30" {
		t.Fatalf("found = %+v", found)
	}
	if r := found.Results[0]; r.Section != "jornal" || r.SectionTitle != "Diário da Manhã" || r.Item != 0 || r.Type != "article" ||
		len(r.Title) < 2 || r.Title[0].Text != "Orçamento" || !r.Title[0].Match || r.Title[1].Match {
		t.Errorf("found today = %+v", r)
	}
	a.call("GET", "/api/search?q=orcamento+municipio&offset=2&limit=1", nil, http.StatusOK, &found)
	if found.Total != 3 || len(found.Results) != 1 || found.Results[0].Date != "2026-11-30" {
		t.Errorf("the second page = %+v", found)
	}
	// A game, by a scorer: its title is its teams and score.
	a.call("GET", "/api/search?q=moura", nil, http.StatusOK, &found)
	if found.Total != 1 || found.Results[0].Section != "desportivos" || found.Results[0].Item != 8 || found.Results[0].Type != "match" {
		t.Fatalf("a game found = %+v", found)
	}
	var title strings.Builder
	for _, f := range found.Results[0].Title {
		title.WriteString(f.Text)
	}
	if title.String() != "FC Ribeira 2–0 Atlético da Serra" {
		t.Errorf("a game's title = %q", title.String())
	}
	a.call("GET", "/api/search?q=+%22+", nil, http.StatusBadRequest, nil)
	a.call("GET", "/api/search", nil, http.StatusBadRequest, nil)
	a.call("GET", "/api/search?q=a&limit=101", nil, http.StatusBadRequest, nil)

	var spec struct {
		OpenAPI    string         `json:"openapi"`
		Paths      map[string]any `json:"paths"`
		Components struct {
			Schemas map[string]any `json:"schemas"`
		} `json:"components"`
	}
	a.call("GET", "/api/openapi.json", nil, http.StatusOK, &spec)
	if spec.OpenAPI == "" || spec.Paths["/api/digests/{date}/sections/{key}"] == nil || spec.Components.Schemas["Tweet"] == nil {
		t.Errorf("the OpenAPI document = %+v", spec)
	}
	a.call("GET", "/api/nothing", nil, http.StatusNotFound, nil)
	if b := a.call("GET", "/2026-12-01", nil, http.StatusOK, nil); !strings.Contains(string(b), "<title>Bica") {
		t.Errorf("a day's page = %s", b)
	}

	// Bica starts again with what it had.
	stop()
	a, _ = start(t, dir, cdn)
	a.call("GET", "/api/status", nil, http.StatusOK, &status)
	if status.Latest != "2026-12-02" || status.Days != 2 || status.Media.Files == 0 {
		t.Errorf("status after a restart = %+v", status)
	}

	// Keeping 2 days deletes the 30th's digest.
	var st struct {
		RetentionDays int `json:"retentionDays"`
	}
	a.call("PUT", "/api/settings", map[string]any{"retentionDays": -1}, http.StatusUnprocessableEntity, &bad)
	if bad.Problems["retentionDays"] == "" {
		t.Errorf("an invalid retention = %+v", bad)
	}
	a.call("PUT", "/api/settings", map[string]any{"retentionDays": 2}, http.StatusOK, &st)
	if st.RetentionDays != 2 {
		t.Errorf("settings = %+v", st)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		a.call("GET", "/api/status", nil, http.StatusOK, &status)
		if status.Days == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the old digest is still there: %+v", status)
		}
		time.Sleep(20 * time.Millisecond)
	}
	a.call("GET", "/api/settings", nil, http.StatusOK, &st)
	if st.RetentionDays != 2 {
		t.Errorf("settings saved = %+v", st)
	}
}
