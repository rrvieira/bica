package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rrvieira/bica/internal/digest"
)

// withItems is a section of the items given, as JSON.
func withItems(date digest.Date, key, title string, order int, items ...string) Section {
	return Section{
		Date: date, Key: key, Title: title, Order: order,
		Items: json.RawMessage("[" + strings.Join(items, ",") + "]"), ItemCount: len(items),
		UpdatedAt: time.Date(2026, 12, 2, 6, 30, 0, 0, time.UTC),
	}
}

const (
	cover    = `{"type": "cover", "source": "Record", "image": {"url": "/api/media/a.jpg"}}`
	election = `{"type": "article", "kicker": "Futebol", "title": "André Villas-Boas reeleito nas eleições do Porto", "summary": "O presidente venceu com 62% dos votos.", "body": "A votação decorreu no Estádio do Dragão.", "source": "Record", "author": "Ana Silva"}`
	budget   = `{"type": "article", "title": "Orçamento aprovado", "summary": "O parlamento aprovou o orçamento.", "source": "Público"}`
	thread   = `{"type": "reddit_post", "subreddit": "fcporto", "author": "ze", "title": "Debate", "text": "Quem ganha no Porto?", "comments": [{"author": "rita", "text": "Ganha o André Villas-Boas", "replies": [{"author": "andre", "text": "Concordo"}]}]}`
	tweet    = `{"type": "tweet", "author": {"handle": "TrollFootball", "name": "Troll Football"}, "text": "The Porto elections are tomorrow", "quoted": {"author": {"handle": "FCPorto"}, "text": "Vote!"}}`
	post     = `{"type": "instagram_post", "author": {"handle": "nunomarkl"}, "media": [{"url": "/api/media/b.jpg"}], "caption": "Bom dia, Lisboa", "location": "Lisboa"}`
)

// found lists the hits as "date key item", for the tests to compare.
func found(t *testing.T, s *Store, q string) []string {
	t.Helper()
	hits, total, err := s.Search(context.Background(), q, 0, 50)
	if err != nil {
		t.Fatalf("Search(%q): %v", q, err)
	}
	if total != len(hits) {
		t.Errorf("Search(%q): total %d, %d hits", q, total, len(hits))
	}
	var out []string
	for _, h := range hits {
		out = append(out, string(h.Date)+" "+h.Key+" "+string(rune('0'+h.Item)))
	}
	return out
}

func text(fs []Fragment) string {
	var b strings.Builder
	for _, f := range fs {
		if f.Match {
			b.WriteString("[" + f.Text + "]")
		} else {
			b.WriteString(f.Text)
		}
	}
	return b.String()
}

func TestSearch(t *testing.T) {
	s, ctx := open(t), context.Background()
	for _, sec := range []Section{
		withItems("2026-12-01", "jornal", "Jornal", 20, budget),
		withItems("2026-12-02", "desportivos", "Desportivos", 10, cover, election),
		withItems("2026-12-02", "reddit", "Reddit", 30, thread),
		withItems("2026-12-02", "x", "X", 40, tweet, post),
	} {
		if err := s.PutSection(ctx, sec); err != nil {
			t.Fatal(err)
		}
	}

	for q, want := range map[string][]string{
		// Case and accents don't count; words are found by their start.
		"ELEICOES":    {"2026-12-02 desportivos 1"},
		"orcamento":   {"2026-12-01 jornal 0"},
		"port":        {"2026-12-02 desportivos 1", "2026-12-02 reddit 0", "2026-12-02 x 0"},
		"porto andre": {"2026-12-02 desportivos 1", "2026-12-02 reddit 0"},
		// A phrase as written.
		`"villas boas reeleito"`: {"2026-12-02 desportivos 1"},
		`"boas villas"`:          nil,
		// A phrase being typed: its last word a start.
		`"andre vil`: {"2026-12-02 desportivos 1", "2026-12-02 reddit 0"},
		// The source, the names and the quoted post.
		"record":        {"2026-12-02 desportivos 1"},
		"ana silva":     {"2026-12-02 desportivos 1"},
		"trollfootball": {"2026-12-02 x 0"},
		"vote":          {"2026-12-02 x 0"},
		"lisboa":        {"2026-12-02 x 1"},
		"concordo":      {"2026-12-02 reddit 0"},
		// FTS5's syntax is only text.
		"porto OR orçamento": nil,
		"pós-jogo AND (":     nil,
		`porto*:"`:           {"2026-12-02 desportivos 1", "2026-12-02 reddit 0", "2026-12-02 x 0"},
	} {
		if got := found(t, s, q); !slices.Equal(got, want) {
			t.Errorf("Search(%q) = %q, want %q", q, got, want)
		}
	}

	if _, _, err := s.Search(ctx, ` " - ! `, 0, 10); !errors.Is(err, ErrNoWords) {
		t.Errorf("Search of no word: %v", err)
	}

	// What a hit shows.
	hits, _, err := s.Search(ctx, "andre", 0, 10)
	if err != nil || len(hits) != 2 {
		t.Fatalf("hits = %+v, %v", hits, err)
	}
	if h := hits[0]; h.SectionTitle != "Desportivos" || h.Type != "article" || h.Source != "Record" || h.InComments ||
		text(h.Title) != "[André] Villas-Boas reeleito nas eleições do Porto" || len(h.Excerpt) != 0 {
		t.Errorf("the article = %+v: title %q", h, text(h.Title))
	}
	if h := hits[1]; h.Source != "r/fcporto" || !h.InComments || text(h.Excerpt) != "u/rita: Ganha o [André] Villas-Boas u/[andre]: Concordo" {
		t.Errorf("the thread = %+v: excerpt %q", h, text(h.Excerpt))
	}
	hits, _, _ = s.Search(ctx, "votos", 0, 10)
	if len(hits) != 1 || text(hits[0].Excerpt) != "O presidente venceu com 62% dos [votos]. A votação decorreu no Estádio do Dragão. Futebol Ana Silva" {
		t.Errorf("an excerpt of the text = %q", text(hits[0].Excerpt))
	}
	// A post found by its source shows its text's start.
	hits, _, _ = s.Search(ctx, "nunomarkl", 0, 10)
	if len(hits) != 1 || text(hits[0].Excerpt) != "Bom dia, Lisboa Lisboa" {
		t.Errorf("a post found by its source = %+v", hits)
	}

	// Pages of results.
	hits, total, err := s.Search(ctx, "porto", 1, 1)
	if err != nil || total != 3 || len(hits) != 1 || hits[0].Key != "reddit" {
		t.Errorf("the second of three = %+v, %d, %v", hits, total, err)
	}

	// A section sent again replaces its items; one deleted, and the days
	// expired, take theirs.
	if err := s.PutSection(ctx, withItems("2026-12-02", "desportivos", "Desportivos", 10, budget)); err != nil {
		t.Fatal(err)
	}
	if got := found(t, s, "porto"); !slices.Equal(got, []string{"2026-12-02 reddit 0", "2026-12-02 x 0"}) {
		t.Errorf("after replacing desportivos: %q", got)
	}
	if got := found(t, s, "orcamento"); !slices.Equal(got, []string{"2026-12-02 desportivos 0", "2026-12-01 jornal 0"}) {
		t.Errorf("after replacing desportivos: %q", got)
	}
	if _, err := s.DeleteSection(ctx, "2026-12-02", "reddit"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteBefore(ctx, "2026-12-02"); err != nil {
		t.Fatal(err)
	}
	if got := found(t, s, "orcamento porto"); got != nil {
		t.Errorf("after deleting: %q", got)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM search) + (SELECT count(*) FROM search_items)`).Scan(&n); err != nil || n != 6 {
		t.Errorf("%d rows left in the index, want 3 items twice: %v", n, err)
	}
}

func TestSearchIndexesTheDigestsKept(t *testing.T) {
	// A database of before the search, with a section.
	path := filepath.Join(t.TempDir(), "bica.db")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range append(migrations[0], `PRAGMA user_version = 1`) {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO sections (date, key, title, position, summary, items, item_count, media, updated_at) VALUES ('2026-12-02', 'desportivos', 'Desportivos', 10, '', ?, 2, '[]', ?)`,
		"["+cover+","+election+"]", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got := found(t, s, "eleicoes"); !slices.Equal(got, []string{"2026-12-02 desportivos 1"}) {
		t.Errorf("found %q in the digests kept", got)
	}
	// Opened again, nothing is indexed twice.
	_ = s.Close()
	if s, err = Open(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	if got := found(t, s, "eleicoes"); len(got) != 1 {
		t.Errorf("found %q after opening again", got)
	}
}
