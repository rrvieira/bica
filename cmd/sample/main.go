// Command sample fills a day's digest of a running Bica with made-up
// sections, one of each kind, to see the page before any populator exists.
// Their images are drawn here and uploaded, so it needs nothing else. It
// goes through the client api generates, as a populator in Go would.
//
// The sections are in sections/, and show how a populator sends them: an
// image is named "sample:<kind>/<n>", which is replaced by the address of
// the image drawn for it, and the times are moved to the day filled.
package main

import (
	"bytes"
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/rrvieira/bica/api"
)

//go:embed sections/*.json
var sections embed.FS

// sampleDay is the day the sections' times are of.
const sampleDay = "2026-12-02"

var (
	sampleURL  = regexp.MustCompile(`"sample:([a-z]+)/(\d+)"`)
	sampleTime = regexp.MustCompile(`"(createdAt|publishedAt|kickoff)": "([^"]+)"`)
)

func main() {
	base := flag.String("url", "http://localhost:7883", "the address of the Bica to fill")
	date := flag.String("date", "today", "the day to fill, as YYYY-MM-DD, or today")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if err := fill(ctx, strings.TrimRight(*base, "/"), *date); err != nil {
		fmt.Fprintf(os.Stderr, "sample: %v\n", err)
		os.Exit(1)
	}
}

func fill(ctx context.Context, base, date string) error {
	c, err := api.NewClientWithResponses(base)
	if err != nil {
		return err
	}
	if date == "today" {
		resp, err := c.GetStatusWithResponse(ctx)
		if err != nil {
			return err
		}
		if resp.JSON200 == nil {
			return fmt.Errorf("status: %s", resp.Status())
		}
		date = resp.JSON200.Today
	}
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return fmt.Errorf("-date: %w", err)
	}
	from, _ := time.Parse(time.DateOnly, sampleDay)
	shift := int(day.Sub(from).Hours() / 24)

	files, err := fs.Glob(sections, "sections/*.json")
	if err != nil {
		return err
	}
	bodies := map[string][]byte{}
	images := map[string]string{}
	for _, f := range files {
		b, err := sections.ReadFile(f)
		if err != nil {
			return err
		}
		bodies[strings.TrimSuffix(path.Base(f), ".json")] = b
		for _, m := range sampleURL.FindAllStringSubmatch(string(b), -1) {
			images[m[0]] = ""
		}
	}

	fmt.Printf("Uploading %d images to %s\n", len(images), base)
	for _, name := range slices.Sorted(maps.Keys(images)) {
		m := sampleURL.FindStringSubmatch(name)
		img, contentType, err := draw(m[1], m[2])
		if err != nil {
			return err
		}
		resp, err := c.UploadMediaWithBodyWithResponse(ctx, contentType, bytes.NewReader(img))
		if err != nil {
			return fmt.Errorf("uploading %s: %w", name, err)
		}
		if resp.JSON201 == nil {
			return fmt.Errorf("uploading %s: %s: %s", name, resp.Status(), resp.Body)
		}
		images[name] = resp.JSON201.URL
	}

	for _, key := range []string{"desportivos", "jornal", "reddit", "x", "instagram"} {
		b := sampleURL.ReplaceAllFunc(bodies[key], func(m []byte) []byte {
			return []byte(`"` + images[string(m)] + `"`)
		})
		b = sampleTime.ReplaceAllFunc(b, func(m []byte) []byte {
			sub := sampleTime.FindSubmatch(m)
			t, err := time.Parse(time.RFC3339, string(sub[2]))
			if err != nil {
				return m
			}
			return fmt.Appendf(nil, `"%s": "%s"`, sub[1], t.AddDate(0, 0, shift).Format(time.RFC3339))
		})
		resp, err := c.PutSectionWithBodyWithResponse(ctx, date, key, "application/json", bytes.NewReader(b))
		if err != nil {
			return fmt.Errorf("sending %s: %w", key, err)
		}
		if p := resp.JSON422; p != nil {
			return fmt.Errorf("sending %s: %s: %v", key, p.Error, p.Problems)
		}
		if resp.JSON200 == nil {
			return fmt.Errorf("sending %s: %s: %s", key, resp.Status(), resp.Body)
		}
		fmt.Printf("  %-12s %d items\n", key, len(resp.JSON200.Section.Items))
		for field, w := range resp.JSON200.Warnings {
			fmt.Printf("    %s: %s\n", field, w)
		}
	}
	fmt.Printf("Done: %s/%s\n", base, date)
	return nil
}
