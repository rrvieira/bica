package digest

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/rrvieira/bica/api"
)

// Doc is what a search looks in of an item.
type Doc struct {
	// Item is its place among its section's items.
	Item int
	// Type is its type, as the contract names it: "article", "tweet".
	Type string
	// Source is where it is from, as a result names it: the paper,
	// "@account", "r/subreddit", a game's competition.
	Source string
	// Title is an article's, a Reddit post's or a game's, Text the rest of
	// what it says, and Comments a Reddit post's, each "u/author: text" on
	// a line.
	Title, Text, Comments string
}

// Docs returns what a search looks in of a section's items, as stored:
// front pages and stories, which have no text, have none.
func Docs(items json.RawMessage) ([]Doc, error) {
	var raws []json.RawMessage
	if err := json.Unmarshal(items, &raws); err != nil {
		return nil, err
	}
	var docs []Doc
	for i, raw := range raws {
		item, _, msg := decodeItem(raw)
		if item == nil {
			return nil, fmt.Errorf("item %d: %s", i, msg)
		}
		if d, ok := docOf(item); ok {
			d.Item = i
			docs = append(docs, d)
		}
	}
	return docs, nil
}

func docOf(item any) (Doc, bool) {
	switch it := item.(type) {
	case *api.Article:
		// The lead before the body: an excerpt of it reads best.
		return Doc{Type: string(it.Type), Source: it.Source, Title: it.Title, Text: lines(it.Summary, plain(it.Body), it.Kicker, it.Author)}, true
	case *api.RedditPost:
		var comments []string
		var walk func([]api.Comment)
		walk = func(list []api.Comment) {
			for _, c := range list {
				comments = append(comments, "u/"+c.Author+": "+plain(c.Text))
				walk(c.Replies)
			}
		}
		walk(it.Comments)
		return Doc{Type: string(it.Type), Source: "r/" + it.Subreddit, Title: it.Title,
			Text: lines(plain(it.Text), it.Flair, it.Link.Title, author("u/", it.Author)), Comments: lines(comments...)}, true
	case *api.Tweet:
		text := lines(it.Text, it.Link.Title, it.Author.Name, it.RepostedBy)
		if it.Quoted.Author.Handle != "" || it.Quoted.Text != "" {
			text = lines(text, it.Quoted.Author.Name, author("@", it.Quoted.Author.Handle), it.Quoted.Text)
		}
		return Doc{Type: string(it.Type), Source: "@" + it.Author.Handle, Text: text}, true
	case *api.InstagramPost:
		return Doc{Type: string(it.Type), Source: "@" + it.Author.Handle, Text: lines(it.Caption, it.Location, it.Author.Name)}, true
	case *api.Match:
		// The goals first, as the page shows them: the excerpt of a scorer.
		return Doc{Type: string(it.Type), Source: it.Competition.Name, Title: matchTitle(it),
			Text: lines(goals(it.Home), goals(it.Away), it.Competition.Stage)}, true
	}
	return Doc{}, false
}

// matchTitle is a game's teams, with the score once played:
// "FC Ribeira 2–0 Atlético da Serra".
func matchTitle(m *api.Match) string {
	if m.Home.Score != nil && m.Away.Score != nil {
		return fmt.Sprintf("%s %d–%d %s", m.Home.Name, *m.Home.Score, *m.Away.Score, m.Away.Name)
	}
	return m.Home.Name + " vs " + m.Away.Name
}

// goals are a team's goals as the page shows them, a player's together:
// "FC Ribeira: Tiago Moura 61’, 90+2’ · André Pires 84’ (pen)".
func goals(side api.MatchSide) string {
	if len(side.Goals) == 0 {
		return ""
	}
	var players []string
	minutes := map[string][]string{}
	for _, g := range side.Goals {
		m := strconv.Itoa(g.Minute)
		if g.AddedTime > 0 {
			m += "+" + strconv.Itoa(g.AddedTime)
		}
		m += "’"
		switch g.Kind {
		case api.GoalKindPenalty:
			m += " (pen)"
		case api.GoalKindOwnGoal:
			m += " (og)"
		}
		if _, ok := minutes[g.Player]; !ok {
			players = append(players, g.Player)
		}
		minutes[g.Player] = append(minutes[g.Player], m)
	}
	for i, p := range players {
		players[i] = p + " " + strings.Join(minutes[p], ", ")
	}
	return side.Name + ": " + strings.Join(players, " · ")
}

var (
	mdLink   = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	mdBlock  = regexp.MustCompile(`(?m)^[ \t]*(#{1,6}[ \t]+|>[ \t]?|[-*+][ \t]+|\d+[.)][ \t]+)+`)
	mdInline = regexp.MustCompile("\\*\\*|__|\\*|`")
)

// plain is a Markdown text as it reads, for a search to look in and show
// excerpts of: links are their text, without the address, and headings,
// quotes, lists and emphasis lose their marks.
func plain(md string) string {
	md = mdLink.ReplaceAllString(md, "$1")
	md = mdBlock.ReplaceAllString(md, "")
	return mdInline.ReplaceAllString(md, "")
}

// lines joins the texts that aren't empty, one a line.
func lines(texts ...string) string {
	var out []string
	for _, t := range texts {
		if t != "" {
			out = append(out, t)
		}
	}
	return strings.Join(out, "\n")
}

// author is a name with its prefix, or nothing without one.
func author(prefix, name string) string {
	if name == "" {
		return ""
	}
	return prefix + name
}
