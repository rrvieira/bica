package digest

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/rrvieira/bica/api"
	"github.com/rrvieira/bica/internal/problems"
)

// request decodes a section as the server does.
func request(t *testing.T, body string) api.SectionInput {
	t.Helper()
	d := json.NewDecoder(strings.NewReader(body))
	d.DisallowUnknownFields()
	var r api.SectionInput
	if err := d.Decode(&r); err != nil {
		t.Fatalf("decoding %s: %v", body, err)
	}
	return r
}

func TestParseNormalizes(t *testing.T) {
	s, err := Parse(request(t, `{
		"title": " Social ",
		"order": 30,
		"items": [
			{"type": "article", "title": "Title ", "image": {"url": "https://img.test/a.jpg"}, "publishedAt": "2026-12-02T06:30:00Z",
			 "forSubscribers": true, "cut": false},
			{"type": "cover", "source": "Record", "image": {"url": "/api/media/abc.jpg"}},
			{"type": "reddit_post", "subreddit": "r/portugal", "author": "u/someone", "title": "Hello", "score": -3,
			 "comments": [{"author": "/u/other", "text": "Hi", "replies": [{"author": "someone", "text": "Hey"}]}]},
			{"type": "tweet", "author": {"handle": "@meteo"}, "replyTo": "@other", "text": "Rain",
			 "quoted": {"author": {"handle": "lisboa"}, "text": "Sun"}},
			{"type": "instagram_post", "author": {"handle": "cafe"}, "media": [{"type": "Video", "url": "https://cdn.test/v.mp4"}]},
			{"type": "instagram_stories", "author": {"handle": "cafe"}, "stories": [{"media": {"url": "https://cdn.test/s.jpg"}}]}
		]
	}`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if s.Title != "Social" || s.Order != 30 || len(s.Items) != 6 {
		t.Fatalf("section = %+v", s)
	}
	if a := s.Items[0].(*api.Article); a.Title != "Title" || a.PublishedAt.IsZero() || !a.ForSubscribers || a.Cut {
		t.Errorf("article = %+v", a)
	}
	p := s.Items[2].(*api.RedditPost)
	if p.Subreddit != "portugal" || p.Author != "someone" || p.Comments[0].Author != "other" || p.Score != -3 {
		t.Errorf("reddit post = %+v", p)
	}
	tw := s.Items[3].(*api.Tweet)
	if tw.Author.Handle != "meteo" || tw.ReplyTo != "other" || tw.Quoted.Author.Handle != "lisboa" {
		t.Errorf("tweet = %+v", tw)
	}
	if m := s.Items[4].(*api.InstagramPost).Media[0]; m.Type != api.MediaTypeVideo {
		t.Errorf("media type = %q", m.Type)
	}

	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"forSubscribers":true`, `"type":"article"`, `"type":"cover"`, `"type":"reddit_post"`, `"type":"tweet"`, `"type":"instagram_post"`, `"type":"instagram_stories"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("encoded section lacks %s: %s", want, b)
		}
	}
	if strings.Contains(string(b), `"createdAt"`) || strings.Contains(string(b), `"link"`) || strings.Contains(string(b), `"quoted":{}`) || strings.Contains(string(b), `"cut"`) {
		t.Errorf("zero values were encoded: %s", b)
	}
}

func TestParseProblems(t *testing.T) {
	_, err := Parse(request(t, `{
		"items": [
			{"type": "article"},
			{"type": "podcast"},
			{"title": "no type"},
			{"type": "tweet", "author": {"handle": "x"}, "colour": "blue"},
			{"type": "tweet", "author": {"handle": ""}, "quoted": {"author": {"handle": "y"}}},
			{"type": "tweet", "author": {"handle": "x"}},
			{"type": "cover", "source": "Record", "image": {"url": "ftp://x.test/c.jpg", "type": "audio"}},
			{"type": "instagram_post", "author": {"handle": "x"}, "media": []},
			{"type": "instagram_stories", "author": {"handle": "x"}, "stories": []},
			{"type": "reddit_post", "subreddit": "x", "title": "t", "commentCount": -1, "link": {"url": "nope"}},
			{"type": "article", "title": "t", "url": "/relative"},
			{"type": "tweet", "author": {"handle": "x"}, "quoted": {"author": {"handle": "y"}, "text": "a", "quoted": {"author": {"handle": "z"}}}}
		]
	}`))
	got, ok := problems.As(err)
	if !ok {
		t.Fatalf("Parse = %v, want problems", err)
	}
	want := []string{
		"title",
		"items[0].title",
		"items[1].type",
		"items[2].type",
		"items[3]",
		"items[4].author.handle",
		"items[4].quoted.text",
		"items[5].text",
		"items[6].image.url",
		"items[6].image.type",
		"items[7].media",
		"items[8].stories",
		"items[9].commentCount",
		"items[9].link.url",
		"items[10].url",
		"items[11]",
	}
	if fields := slices.Sorted(maps.Keys(got)); !slices.Equal(fields, slices.Sorted(slices.Values(want))) {
		t.Errorf("problems in %v, want %v", fields, want)
	}
	if msg := got["items[3]"]; !strings.Contains(msg, `unknown field "colour"`) {
		t.Errorf("unknown field: %q", msg)
	}
	if msg := got["items[1].type"]; !strings.Contains(msg, "podcast") || !strings.Contains(msg, "instagram_stories") {
		t.Errorf("unknown type: %q", msg)
	}
}

func TestParseRequiresItems(t *testing.T) {
	_, err := Parse(request(t, `{"title": "Empty"}`))
	if p, _ := problems.As(err); p["items"] == "" {
		t.Errorf("Parse without items = %v", err)
	}
	if _, err := Parse(request(t, `{"title": "Empty", "items": []}`)); err != nil {
		t.Errorf("Parse of no items = %v", err)
	}
}

func TestParseLimitsComments(t *testing.T) {
	thread := `{"author": "a", "text": "deepest"}`
	for range maxDepth {
		thread = `{"author": "a", "text": "t", "replies": [` + thread + `]}`
	}
	_, err := Parse(request(t, `{"title": "R", "items": [{"type": "reddit_post", "subreddit": "x", "title": "t", "comments": [`+thread+`]}]}`))
	p, _ := problems.As(err)
	if len(p) != 1 || !strings.HasSuffix(slices.Collect(maps.Keys(p))[0], ".replies") {
		t.Errorf("too deep a thread: %v", err)
	}
}

func TestRefs(t *testing.T) {
	s, err := Parse(request(t, `{
		"title": "S",
		"items": [
			{"type": "article", "title": "No image"},
			{"type": "reddit_post", "subreddit": "x", "title": "t", "subredditIcon": "https://i.test/icon.png",
			 "media": [{"url": "https://i.test/1.jpg"}, {"url": "https://v.test/2.mp4", "poster": "https://i.test/2.jpg"}],
			 "link": {"url": "https://news.test/", "image": "https://i.test/card.jpg"}},
			{"type": "tweet", "author": {"handle": "a", "avatar": "https://i.test/a.jpg"}, "text": "t",
			 "quoted": {"author": {"handle": "b", "avatar": "https://i.test/b.jpg"}, "media": [{"url": "https://i.test/q.jpg"}]}},
			{"type": "instagram_stories", "author": {"handle": "c"}, "stories": [{"media": {"url": "https://i.test/s.jpg"}}]}
		]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	refs := s.Refs()
	var paths []string
	for _, r := range refs {
		paths = append(paths, r.Path)
	}
	want := []string{
		"items[1].subredditIcon",
		"items[1].media[0].url",
		"items[1].media[1].url",
		"items[1].media[1].poster",
		"items[1].link.image",
		"items[2].author.avatar",
		"items[2].quoted.author.avatar",
		"items[2].quoted.media[0].url",
		"items[3].stories[0].media.url",
	}
	if !slices.Equal(paths, want) {
		t.Errorf("refs = %v, want %v", paths, want)
	}
	// Refs point into the section, for fetching to change them.
	*refs[1].URL = "/api/media/x.jpg"
	refs[1].Media.Type = api.MediaTypeImage
	if m := s.Items[1].(*api.RedditPost).Media[0]; m.URL != "/api/media/x.jpg" || m.Type != api.MediaTypeImage {
		t.Errorf("media after change = %+v", m)
	}
	if refs[3].Media != nil {
		t.Error("a poster has a media")
	}
}

func TestDates(t *testing.T) {
	for _, s := range []string{"2026-02-30", "2026-1-2", "today", ""} {
		if _, err := ParseDate(s); err == nil {
			t.Errorf("ParseDate(%q) took it", s)
		}
	}
	d, err := ParseDate("2026-03-01")
	if err != nil {
		t.Fatal(err)
	}
	if got := d.AddDays(-1); got != "2026-02-28" {
		t.Errorf("AddDays(-1) = %s", got)
	}
	if got := d.AddDays(90); got != "2026-05-30" {
		t.Errorf("AddDays(90) = %s", got)
	}
}

func TestValidKey(t *testing.T) {
	for key, want := range map[string]bool{
		"reddit": true, "x": true, "jornais-desportivos": true, "2": true,
		"": false, "-x": false, "Reddit": false, "a b": false, "a/b": false, strings.Repeat("a", 41): false,
	} {
		if got := ValidKey(key); got != want {
			t.Errorf("ValidKey(%q) = %v", key, got)
		}
	}
}
