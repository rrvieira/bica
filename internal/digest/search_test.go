package digest

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestDocs(t *testing.T) {
	items := json.RawMessage(`[
		{"type": "cover", "source": "Record", "image": {"url": "/api/media/a.jpg"}},
		{"type": "instagram_stories", "author": {"handle": "nunomarkl"}, "stories": [{"media": {"url": "/api/media/b.jpg"}}]},
		{"type": "article", "kicker": "Futebol", "title": "T", "summary": "S", "body": "B", "source": "Record"},
		{"type": "reddit_post", "subreddit": "benfica", "author": "ze", "title": "T", "flair": "F",
			"comments": [{"author": "a", "text": "1", "replies": [{"author": "b", "text": "2"}]}, {"author": "c", "text": "3"}]},
		{"type": "tweet", "author": {"handle": "h", "name": "N"}, "text": "X", "quoted": {"author": {"handle": "q"}, "text": "Q"}},
		{"type": "instagram_post", "author": {"handle": "i"}, "media": [{"url": "/api/media/c.jpg"}], "caption": "C"}
	]`)
	docs, err := Docs(items)
	if err != nil {
		t.Fatal(err)
	}
	want := []Doc{
		{Item: 2, Type: "article", Source: "Record", Title: "T", Text: "S\nB\nFutebol"},
		{Item: 3, Type: "reddit_post", Source: "r/benfica", Title: "T", Text: "F\nu/ze", Comments: "u/a: 1\nu/b: 2\nu/c: 3"},
		{Item: 4, Type: "tweet", Source: "@h", Text: "X\nN\n@q\nQ"},
		{Item: 5, Type: "instagram_post", Source: "@i", Text: "C"},
	}
	if !reflect.DeepEqual(docs, want) {
		t.Errorf("Docs = %+v\nwant %+v", docs, want)
	}
	if _, err := Docs(json.RawMessage(`[{"type": "poem"}]`)); err == nil {
		t.Error("Docs of an unknown item: no error")
	}
}

func TestPlain(t *testing.T) {
	md := "## Relacionadas\n\n> - **Benfica** avança com [ação judicial](https://www.record.pt/x) e *carta*\n1. `um`\n![foto](https://i.redd.it/a.jpg) snake_case"
	if got, want := plain(md), "Relacionadas\n\nBenfica avança com ação judicial e carta\num\nfoto snake_case"; got != want {
		t.Errorf("plain = %q, want %q", got, want)
	}
}
