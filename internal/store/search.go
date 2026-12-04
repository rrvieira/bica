package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/rrvieira/bica/internal/digest"
)

const (
	// excerptWords is how many words an excerpt has, at most.
	excerptWords = 24
	// maxTerms bounds the words and phrases a search looks for.
	maxTerms = 20
	// markOpen and markClose mark the words found in what SQLite returns:
	// characters of Unicode's private use, which no text has.
	markOpen, markClose = "", ""
)

// index adds docs, the items of the section of key on date, to the
// search's index.
func index(ctx context.Context, tx *sql.Tx, date digest.Date, key string, docs []digest.Doc) error {
	for _, d := range docs {
		res, err := tx.ExecContext(ctx, `INSERT INTO search_items (date, key, item, type) VALUES (?, ?, ?, ?)`, string(date), key, d.Item, d.Type)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO search (rowid, source, title, text, comments) VALUES (?, ?, ?, ?, ?)`,
			id, d.Source, d.Title, d.Text, d.Comments); err != nil {
			return err
		}
	}
	return nil
}

// unindex takes out of the search's index the items of the sections
// where, a condition on search_items' date and key, selects.
func unindex(ctx context.Context, tx *sql.Tx, where string, args ...any) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM search WHERE rowid IN (SELECT id FROM search_items WHERE `+where+`)`, args...); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM search_items WHERE `+where, args...)
	return err
}

// indexAll indexes the sections kept, once: those stored before the
// search's index was.
func (s *Store) indexAll(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT date, key, items FROM sections`)
	if err != nil {
		return fmt.Errorf("indexing the digests kept: %w", err)
	}
	type section struct {
		date digest.Date
		key  string
		docs []digest.Doc
	}
	var sections []section
	for rows.Next() {
		var date, key, items string
		if err := rows.Scan(&date, &key, &items); err != nil {
			return errors.Join(fmt.Errorf("indexing the digests kept: %w", err), rows.Close())
		}
		docs, err := digest.Docs([]byte(items))
		if err != nil {
			return errors.Join(fmt.Errorf("indexing section %s of %s: %w", key, date, err), rows.Close())
		}
		sections = append(sections, section{digest.Date(date), key, docs})
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return fmt.Errorf("indexing the digests kept: %w", err)
	}
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		for _, sec := range sections {
			if err := index(ctx, tx, sec.date, sec.key, sec.docs); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("indexing the digests kept: %w", err)
	}
	return nil
}

// Fragment is a part of a text a search found, which is one of the words
// it looked for or not.
type Fragment struct {
	Text  string
	Match bool
}

// Hit is an item a search found.
type Hit struct {
	Date         digest.Date
	Key          string
	SectionTitle string
	// Item is its place among the section's items.
	Item   int
	Type   string
	Source string
	// Title is an article's or a Reddit post's, whole.
	Title []Fragment
	// Excerpt is of its text where it has the words, or else of its
	// comments, InComments then, or else its text's start when it has no
	// title; none when its title or source alone has them.
	Excerpt    []Fragment
	InComments bool
}

// ErrNoWords is a search with nothing to look for.
var ErrNoWords = errors.New("no word to look for")

// Search returns the items that have the words of q, the newest day first,
// then in the order the day shows them, from offset, at most limit, and how
// many there are in all. It returns ErrNoWords when q has no word.
func (s *Store) Search(ctx context.Context, q string, offset, limit int) ([]Hit, int, error) {
	match, ok := matchQuery(q)
	if !ok {
		return nil, 0, ErrNoWords
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM search WHERE search MATCH ?`, match).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("store: searching: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT i.date, i.key, s.title, i.item, i.type, search.source,
	highlight(search, 1, ?1, ?2), snippet(search, 2, ?1, ?2, '…', ?3), snippet(search, 3, ?1, ?2, '…', ?3)
FROM search
JOIN search_items i ON i.id = search.rowid
JOIN sections s ON s.date = i.date AND s.key = i.key
WHERE search MATCH ?4
ORDER BY i.date DESC, s.position, s.key, i.item
LIMIT ?5 OFFSET ?6`, markOpen, markClose, excerptWords, match, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("store: searching: %w", err)
	}
	defer rows.Close()
	hits := []Hit{}
	for rows.Next() {
		var (
			h                     Hit
			date                  string
			title, text, comments string
		)
		if err := rows.Scan(&date, &h.Key, &h.SectionTitle, &h.Item, &h.Type, &h.Source, &title, &text, &comments); err != nil {
			return nil, 0, fmt.Errorf("store: searching: %w", err)
		}
		h.Date = digest.Date(date)
		h.Title = fragments(title)
		switch {
		case strings.Contains(text, markOpen):
			h.Excerpt = fragments(text)
		case strings.Contains(comments, markOpen):
			h.Excerpt, h.InComments = fragments(comments), true
		case title == "":
			h.Excerpt = fragments(text)
		}
		hits = append(hits, h)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("store: searching: %w", err)
	}
	return hits, total, nil
}

// matchQuery turns what was typed into an FTS5 query: each word a word or
// a word's start, quoted so that its characters are only text, and words in
// double quotes a phrase, as written; a phrase left open, as when it is
// being typed, ends in a word's start. Every one must be there. It reports
// false when there is no word.
func matchQuery(q string) (string, bool) {
	var terms []string
	parts := strings.Split(q, `"`)
	for i, part := range parts {
		if !strings.ContainsFunc(part, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			continue
		}
		if i%2 == 1 {
			phrase := `"` + strings.Join(strings.Fields(part), " ") + `"`
			if i == len(parts)-1 {
				phrase += "*"
			}
			terms = append(terms, phrase)
			continue
		}
		for _, w := range strings.Fields(part) {
			if strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
				terms = append(terms, `"`+w+`"*`)
			}
		}
	}
	if len(terms) > maxTerms {
		terms = terms[:maxTerms]
	}
	return strings.Join(terms, " "), len(terms) > 0
}

// fragments splits a text SQLite marked into its parts. Line breaks, which
// join an item's texts, are spaces.
func fragments(marked string) []Fragment {
	out := []Fragment{}
	marked = strings.Join(strings.Fields(marked), " ")
	for marked != "" {
		before, rest, found := strings.Cut(marked, markOpen)
		if before != "" {
			out = append(out, Fragment{Text: before})
		}
		if !found {
			break
		}
		word, after, _ := strings.Cut(rest, markClose)
		if word != "" {
			out = append(out, Fragment{Text: word, Match: true})
		}
		marked = after
	}
	return out
}
