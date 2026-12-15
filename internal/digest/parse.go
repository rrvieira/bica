package digest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/rrvieira/bica/api"
	"github.com/rrvieira/bica/internal/problems"
)

// Limits of what a section may hold, as the contract states them. They are
// generous: they only keep a populator gone wrong from filling the NAS.
const (
	MaxItems    = 300
	maxMedia    = 20
	maxTweet    = 4
	maxStories  = 100
	maxComments = 500
	maxDepth    = 10
	maxTV       = 5
	maxForm     = 10
	maxGoals    = 30

	maxMinute    = 130 // extra time's last, with room
	maxAddedTime = 30
	maxXG        = 20 // a team's xG or xGOT; a record is some 7

	maxName    = 100  // names, handles, sources, flairs, section titles
	maxTitle   = 500  // titles, link titles, locations
	maxSummary = 5000 // summaries, link descriptions, alt texts
	maxText    = 40000
)

// Parse decodes, checks and normalizes the section in. It returns
// problems.Problems telling every field that is missing or invalid.
func Parse(in api.SectionInput) (Section, error) {
	c := &checker{p: problems.Problems{}}
	s := Section{Title: in.Title, Order: in.Order, Summary: in.Summary, Items: []any{}}
	c.text("title", &s.Title, true, maxName)
	c.text("summary", &s.Summary, false, maxSummary)
	if in.Items == nil {
		c.p.Add("items", "Required: a list of items, possibly empty")
	}
	if len(in.Items) > MaxItems {
		c.p.Add("items", fmt.Sprintf("At most %d items", MaxItems))
		return Section{}, c.p
	}
	for i, it := range in.Items {
		path := fmt.Sprintf("items[%d]", i)
		raw, err := it.MarshalJSON()
		if err != nil {
			c.p.Add(path, "Not an item")
			continue
		}
		item, field, msg := decodeItem(raw)
		if item == nil {
			c.p.Add(path+field, msg)
			continue
		}
		checkItem(c, path, item)
		s.Items = append(s.Items, item)
	}
	if err := c.p.Err(); err != nil {
		return Section{}, err
	}
	return s, nil
}

// decodeItem decodes an item as the type its "type" field names. Fields
// that type doesn't have are refused, so that a misspelled one doesn't go
// unnoticed. When it can't, it returns a nil item, and the problem: its
// field, after the item's path, and its message.
func decodeItem(raw json.RawMessage) (item any, field, msg string) {
	var head struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return nil, "", "Not an item: " + strings.TrimPrefix(err.Error(), "json: ")
	}
	switch head.Type {
	case string(api.ArticleTypeArticle):
		item = &api.Article{}
	case string(api.CoverTypeCover):
		item = &api.Cover{}
	case string(api.RedditPostTypeRedditPost):
		item = &api.RedditPost{}
	case string(api.TweetTypeTweet):
		item = &api.Tweet{}
	case string(api.InstagramPostTypeInstagramPost):
		item = &api.InstagramPost{}
	case string(api.InstagramStoriesTypeInstagramStories):
		item = &api.InstagramStories{}
	case string(api.MatchTypeMatch):
		item = &api.Match{}
	case "":
		return nil, ".type", "Required, one of " + strings.Join(Types, ", ")
	default:
		return nil, ".type", fmt.Sprintf("Unknown type %q, not one of %s", head.Type, strings.Join(Types, ", "))
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(item); err != nil {
		return nil, "", "Invalid " + head.Type + ": " + strings.TrimPrefix(err.Error(), "json: ")
	}
	return item, "", ""
}

// Refs lists the files the items of s show.
func (s Section) Refs() []Ref {
	var refs []Ref
	for i, item := range s.Items {
		refs = append(refs, itemRefs(fmt.Sprintf("items[%d]", i), item)...)
	}
	return refs
}

// checker checks values, normalizing them in place, and collects what is
// wrong with them.
type checker struct {
	p problems.Problems
}

// text trims *s, and checks it is there if required, and at most max
// characters long.
func (c *checker) text(path string, s *string, required bool, max int) {
	*s = strings.TrimSpace(*s)
	switch {
	case *s == "" && required:
		c.p.Add(path, "Required")
	case !utf8.ValidString(*s):
		c.p.Add(path, "Not valid UTF-8")
	case utf8.RuneCountInString(*s) > max:
		c.p.Add(path, fmt.Sprintf("At most %d characters", max))
	}
}

// name is text that may start with one of prefixes, which is dropped:
// "@" of handles, "r/" of subreddits.
func (c *checker) name(path string, s *string, required bool, prefixes ...string) {
	*s = strings.TrimSpace(*s)
	for _, p := range prefixes {
		if rest, ok := strings.CutPrefix(*s, p); ok {
			*s = rest
			break
		}
	}
	c.text(path, s, required, maxName)
}

// link checks *s is an http or https address.
func (c *checker) link(path string, s *string, required bool) {
	c.text(path, s, required, maxText)
	if *s != "" && !isWebURL(*s) {
		c.p.Add(path, "Not an http:// or https:// address")
	}
}

// file checks *s is the address of a file to fetch: an http or https
// address, or that of a file Bica keeps, LocalPrefix and its name.
func (c *checker) file(path string, s *string, required bool) {
	c.text(path, s, required, maxText)
	if *s != "" && !isWebURL(*s) && !strings.HasPrefix(*s, LocalPrefix) {
		c.p.Add(path, "Not an http:// or https:// address, nor "+LocalPrefix+"… as POST /api/media answers")
	}
}

func isWebURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func (c *checker) count(path string, n int) {
	if n < 0 {
		c.p.Add(path, "Can't be negative")
	}
}

func (c *checker) media(path string, m *api.Media) {
	m.Type = api.MediaType(strings.ToLower(strings.TrimSpace(string(m.Type))))
	if m.Type != "" && !m.Type.Valid() {
		c.p.Add(path+".type", `Not "image" nor "video": leave it out for the file to tell`)
	}
	c.file(path+".url", &m.URL, true)
	c.file(path+".poster", &m.Poster, false)
	c.text(path+".alt", &m.Alt, false, maxSummary)
	c.count(path+".width", m.Width)
	c.count(path+".height", m.Height)
}

// mediaList checks a list of media, of min to max of them.
func (c *checker) mediaList(path string, list []api.Media, min, max int) {
	switch {
	case len(list) < min:
		c.p.Add(path, fmt.Sprintf("At least %d", min))
	case len(list) > max:
		c.p.Add(path, fmt.Sprintf("At most %d", max))
	}
	for i := range list {
		c.media(fmt.Sprintf("%s[%d]", path, i), &list[i])
	}
}

func (c *checker) account(path string, a *api.Account) {
	c.name(path+".handle", &a.Handle, true, "@")
	c.text(path+".name", &a.Name, false, maxName)
	c.file(path+".avatar", &a.Avatar, false)
}

// linkPreview checks a link, unless it was left out.
func (c *checker) linkPreview(path string, l *api.Link) {
	if *l == (api.Link{}) {
		return
	}
	c.link(path+".url", &l.URL, true)
	c.text(path+".title", &l.Title, false, maxTitle)
	c.text(path+".description", &l.Description, false, maxSummary)
	c.file(path+".image", &l.Image, false)
}

// checkItem checks an item decodeItem decoded.
func checkItem(c *checker, path string, item any) {
	switch it := item.(type) {
	case *api.Article:
		c.text(path+".kicker", &it.Kicker, false, maxName)
		c.text(path+".title", &it.Title, true, maxTitle)
		c.text(path+".summary", &it.Summary, false, maxSummary)
		c.text(path+".body", &it.Body, false, maxText)
		if it.Image != (api.Media{}) {
			c.media(path+".image", &it.Image)
		}
		c.text(path+".source", &it.Source, false, maxName)
		c.text(path+".author", &it.Author, false, maxName)
		c.link(path+".url", &it.URL, false)

	case *api.Cover:
		c.text(path+".source", &it.Source, true, maxName)
		c.media(path+".image", &it.Image)
		if it.Image.Type == api.MediaTypeVideo {
			c.p.Add(path+".image.type", "A cover is an image")
		}
		c.link(path+".url", &it.URL, false)

	case *api.RedditPost:
		c.name(path+".subreddit", &it.Subreddit, true, "/r/", "r/")
		c.file(path+".subredditIcon", &it.SubredditIcon, false)
		c.name(path+".author", &it.Author, false, "/u/", "u/")
		c.text(path+".title", &it.Title, true, maxTitle)
		c.text(path+".flair", &it.Flair, false, maxName)
		c.text(path+".text", &it.Text, false, maxText)
		c.mediaList(path+".media", it.Media, 0, maxMedia)
		c.linkPreview(path+".link", &it.Link)
		c.link(path+".url", &it.URL, false)
		c.count(path+".commentCount", it.CommentCount)
		total := 0
		c.comments(path+".comments", it.Comments, 1, &total)
		if total > maxComments {
			c.p.Add(path+".comments", fmt.Sprintf("At most %d comments, replies included", maxComments))
		}

	case *api.Tweet:
		c.account(path+".author", &it.Author)
		c.text(path+".repostedBy", &it.RepostedBy, false, maxName)
		c.name(path+".replyTo", &it.ReplyTo, false, "@")
		c.text(path+".text", &it.Text, false, maxText)
		quoted := !reflect.ValueOf(it.Quoted).IsZero()
		if it.Text == "" && len(it.Media) == 0 && !quoted && it.Link == (api.Link{}) {
			c.p.Add(path+".text", "Required, unless the tweet has media, a link or a quoted tweet")
		}
		c.mediaList(path+".media", it.Media, 0, maxTweet)
		c.linkPreview(path+".link", &it.Link)
		if quoted {
			q, qp := &it.Quoted, path+".quoted"
			c.account(qp+".author", &q.Author)
			c.text(qp+".text", &q.Text, false, maxText)
			if q.Text == "" && len(q.Media) == 0 {
				c.p.Add(qp+".text", "Required, unless the tweet has media")
			}
			c.mediaList(qp+".media", q.Media, 0, maxTweet)
			c.link(qp+".url", &q.URL, false)
		}
		c.link(path+".url", &it.URL, false)
		c.count(path+".replies", it.Replies)
		c.count(path+".reposts", it.Reposts)
		c.count(path+".likes", it.Likes)
		c.count(path+".views", it.Views)

	case *api.InstagramPost:
		c.account(path+".author", &it.Author)
		c.text(path+".location", &it.Location, false, maxTitle)
		c.mediaList(path+".media", it.Media, 1, maxMedia)
		c.text(path+".caption", &it.Caption, false, maxText)
		c.link(path+".url", &it.URL, false)
		c.count(path+".likes", it.Likes)
		c.count(path+".commentCount", it.CommentCount)

	case *api.InstagramStories:
		c.account(path+".author", &it.Author)
		switch {
		case len(it.Stories) == 0:
			c.p.Add(path+".stories", "At least 1")
		case len(it.Stories) > maxStories:
			c.p.Add(path+".stories", fmt.Sprintf("At most %d", maxStories))
		}
		for i := range it.Stories {
			c.media(fmt.Sprintf("%s.stories[%d].media", path, i), &it.Stories[i].Media)
		}

	case *api.Match:
		if !it.Status.Valid() {
			c.p.Add(path+".status", "Required, one of scheduled, finished, postponed, cancelled")
		}
		if it.Kickoff.IsZero() {
			c.p.Add(path+".kickoff", "Required")
		}
		c.text(path+".competition.name", &it.Competition.Name, true, maxName)
		c.text(path+".competition.stage", &it.Competition.Stage, false, maxName)
		c.side(path+".home", &it.Home, it.Status)
		c.side(path+".away", &it.Away, it.Status)
		c.pair(path, "penalties", it.Home.Penalties != nil, it.Away.Penalties != nil)
		c.pair(path, "aggregate", it.Home.Aggregate != nil, it.Away.Aggregate != nil)
		c.pair(path, "xg", it.Home.Xg != nil, it.Away.Xg != nil)
		c.pair(path, "xgot", it.Home.Xgot != nil, it.Away.Xgot != nil)
		if it.ExtraTime && it.Status.Valid() && it.Status != api.MatchStatusFinished {
			c.p.Add(path+".extraTime", "Only for a finished game")
		}
		if len(it.Tv) > maxTV {
			c.p.Add(path+".tv", fmt.Sprintf("At most %d", maxTV))
		}
		for i := range it.Tv {
			c.text(fmt.Sprintf("%s.tv[%d]", path, i), &it.Tv[i], true, maxName)
		}
		if it.Odds != (api.Odds{}) {
			for field, v := range map[string]float64{"home": it.Odds.Home, "draw": it.Odds.Draw, "away": it.Odds.Away} {
				if !(v > 1) {
					c.p.Add(path+".odds."+field, "Required, as decimal odds: over 1")
				}
			}
			c.text(path+".odds.bookmaker", &it.Odds.Bookmaker, false, maxName)
		}
		c.link(path+".url", &it.URL, false)

	default:
		panic(fmt.Sprintf("digest: not an item: %T", item))
	}
}

// comments checks a thread at the given depth, and adds how many comments
// it holds to total.
func (c *checker) comments(path string, list []api.Comment, depth int, total *int) {
	if len(list) > 0 && depth > maxDepth {
		c.p.Add(path, fmt.Sprintf("At most %d levels of replies", maxDepth-1))
		return
	}
	*total += len(list)
	for i := range list {
		p := fmt.Sprintf("%s[%d]", path, i)
		cm := &list[i]
		c.name(p+".author", &cm.Author, true, "/u/", "u/")
		c.text(p+".text", &cm.Text, true, maxText)
		c.comments(p+".replies", cm.Replies, depth+1, total)
	}
}

// side checks a team of a game whose status is given: only a finished game
// has scores and goals, and it needs the score.
func (c *checker) side(path string, s *api.MatchSide, status api.MatchStatus) {
	c.text(path+".name", &s.Name, true, maxName)
	c.file(path+".crest", &s.Crest, false)
	c.link(path+".url", &s.URL, false)
	if s.Position < 0 {
		c.p.Add(path+".position", "At least 1, or left out")
	}
	if len(s.Form) > maxForm {
		c.p.Add(path+".form", fmt.Sprintf("At most %d", maxForm))
	}
	for i, f := range s.Form {
		if !f.Valid() {
			c.p.Add(fmt.Sprintf("%s.form[%d]", path, i), `One of "win", "draw", "loss"`)
		}
	}
	// A status that isn't one says nothing of the rest.
	played := !status.Valid() || status == api.MatchStatusFinished
	for _, n := range []struct {
		field string
		v     *int
	}{{"score", s.Score}, {"penalties", s.Penalties}, {"aggregate", s.Aggregate}} {
		switch {
		case n.v == nil:
		case !played:
			c.p.Add(path+"."+n.field, "Only for a finished game")
		case *n.v < 0:
			c.p.Add(path+"."+n.field, "Can't be negative")
		}
	}
	if status == api.MatchStatusFinished && s.Score == nil {
		c.p.Add(path+".score", "Required for a finished game")
	}
	for _, x := range []struct {
		field string
		v     *float64
	}{{"xg", s.Xg}, {"xgot", s.Xgot}} {
		switch {
		case x.v == nil:
		case !played:
			c.p.Add(path+"."+x.field, "Only for a finished game")
		case *x.v < 0 || *x.v > maxXG:
			c.p.Add(path+"."+x.field, fmt.Sprintf("From 0 to %d", maxXG))
		}
	}
	switch {
	case len(s.Goals) > 0 && !played:
		c.p.Add(path+".goals", "Only for a finished game")
	case len(s.Goals) > maxGoals:
		c.p.Add(path+".goals", fmt.Sprintf("At most %d", maxGoals))
	}
	for i := range s.Goals {
		g, gp := &s.Goals[i], fmt.Sprintf("%s.goals[%d]", path, i)
		c.text(gp+".player", &g.Player, true, maxName)
		if g.Minute < 1 || g.Minute > maxMinute {
			c.p.Add(gp+".minute", fmt.Sprintf("From 1 to %d", maxMinute))
		}
		if g.AddedTime < 0 || g.AddedTime > maxAddedTime {
			c.p.Add(gp+".addedTime", fmt.Sprintf("From 0 to %d, or left out", maxAddedTime))
		}
		if g.Kind != "" && !g.Kind.Valid() {
			c.p.Add(gp+".kind", `One of "goal", "penalty", "ownGoal", or left out`)
		}
	}
}

// pair checks a number of a game given for both its teams, or neither:
// whether each team's is.
func (c *checker) pair(path, field string, home, away bool) {
	switch {
	case !home && away:
		c.p.Add(path+".home."+field, "Required, as the away team's is given")
	case home && !away:
		c.p.Add(path+".away."+field, "Required, as the home team's is given")
	}
}

// mediaRefs lists the files of m: its own, and its poster's.
func mediaRefs(path string, m *api.Media) []Ref {
	refs := []Ref{{Path: path + ".url", URL: &m.URL, Media: m}}
	if m.Poster != "" {
		refs = append(refs, Ref{Path: path + ".poster", URL: &m.Poster})
	}
	return refs
}

func mediaListRefs(path string, list []api.Media) []Ref {
	var refs []Ref
	for i := range list {
		refs = append(refs, mediaRefs(fmt.Sprintf("%s[%d]", path, i), &list[i])...)
	}
	return refs
}

// optionalRef lists the image at *url, if any.
func optionalRef(path string, url *string) []Ref {
	if *url == "" {
		return nil
	}
	return []Ref{{Path: path, URL: url}}
}

// itemRefs lists the files an item shows.
func itemRefs(path string, item any) []Ref {
	switch it := item.(type) {
	case *api.Article:
		if it.Image == (api.Media{}) {
			return nil
		}
		return mediaRefs(path+".image", &it.Image)
	case *api.Cover:
		return mediaRefs(path+".image", &it.Image)
	case *api.RedditPost:
		return slices.Concat(
			optionalRef(path+".subredditIcon", &it.SubredditIcon),
			mediaListRefs(path+".media", it.Media),
			optionalRef(path+".link.image", &it.Link.Image),
		)
	case *api.Tweet:
		return slices.Concat(
			optionalRef(path+".author.avatar", &it.Author.Avatar),
			mediaListRefs(path+".media", it.Media),
			optionalRef(path+".link.image", &it.Link.Image),
			optionalRef(path+".quoted.author.avatar", &it.Quoted.Author.Avatar),
			mediaListRefs(path+".quoted.media", it.Quoted.Media),
		)
	case *api.InstagramPost:
		return slices.Concat(
			optionalRef(path+".author.avatar", &it.Author.Avatar),
			mediaListRefs(path+".media", it.Media),
		)
	case *api.InstagramStories:
		refs := optionalRef(path+".author.avatar", &it.Author.Avatar)
		for i := range it.Stories {
			refs = append(refs, mediaRefs(fmt.Sprintf("%s.stories[%d].media", path, i), &it.Stories[i].Media)...)
		}
		return refs
	case *api.Match:
		return slices.Concat(
			optionalRef(path+".home.crest", &it.Home.Crest),
			optionalRef(path+".away.crest", &it.Away.Crest),
		)
	}
	panic(fmt.Sprintf("digest: not an item: %T", item))
}
