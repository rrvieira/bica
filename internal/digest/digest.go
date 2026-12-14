// Package digest checks and normalizes the sections populators send, whose
// types api generates from the contract, and lists the files they show,
// which are fetched apart. It does no I/O.
//
// Items are stored as the JSON their api types encode to, and read back as
// is: their JSON names, which the contract sets, must not change.
package digest

import (
	"fmt"
	"regexp"
	"time"

	"github.com/rrvieira/bica/api"
)

// Types are the types of item, as their "type" field names them.
var Types = []string{
	string(api.ArticleTypeArticle),
	string(api.CoverTypeCover),
	string(api.RedditPostTypeRedditPost),
	string(api.TweetTypeTweet),
	string(api.InstagramPostTypeInstagramPost),
	string(api.InstagramStoriesTypeInstagramStories),
	string(api.MatchTypeMatch),
}

// LocalPrefix starts the URL of a file Bica keeps, which its name follows:
// a file uploaded to POST /api/media, or one Bica fetched.
const LocalPrefix = "/api/media/"

// Date is a day, as YYYY-MM-DD. Dates compare as strings in the order of
// the days.
type Date string

// ParseDate returns the date s names, as YYYY-MM-DD.
func ParseDate(s string) (Date, error) {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil || t.Format(time.DateOnly) != s {
		return "", fmt.Errorf("%q is not a date as YYYY-MM-DD", s)
	}
	return Date(s), nil
}

// Today returns the day of now, in now's location.
func Today(now time.Time) Date {
	return Date(now.Format(time.DateOnly))
}

// AddDays returns the date n days after d, or before it when n < 0.
func (d Date) AddDays(n int) Date {
	t, err := time.Parse(time.DateOnly, string(d))
	if err != nil {
		panic(fmt.Sprintf("digest: invalid date %q", d))
	}
	return Date(t.AddDate(0, 0, n).Format(time.DateOnly))
}

var keyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

// ValidKey reports whether key may name a section: lowercase letters,
// digits and dashes, at most 40, starting with a letter or digit.
func ValidKey(key string) bool {
	return keyPattern.MatchString(key)
}

// Section is a section of a day's digest, checked and normalized.
type Section struct {
	Title string
	// Order places the section on the page: lowest first, then by key.
	Order   int
	Summary string
	// Items are pointers to api.Article, api.Cover, api.RedditPost,
	// api.Tweet, api.InstagramPost, api.InstagramStories and api.Match.
	Items []any
}

// Ref is a file an item shows: the URL it is at, which fetching it
// replaces with the URL of the copy Bica keeps.
type Ref struct {
	// Path is the JSON path of the URL in the section, e.g.
	// "items[2].media[0].url".
	Path string
	URL  *string
	// Media is the media whose file this is, whose type and size fetching
	// it fills in when unknown; nil for other images (posters, avatars,
	// link previews).
	Media *api.Media
}
