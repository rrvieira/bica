package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"testing"
)

// fakeCDN impersonates the hosts populators find files on, as cdn.test:
// /<kind>/<n>.png is a PNG, /expired.jpg answers 403 as signed URLs do once
// expired, and /clip.mp4 is a video. It fails any other host.
type fakeCDN struct {
	t *testing.T

	mu       sync.Mutex
	requests int
}

var pngPath = regexp.MustCompile(`^/([a-z]+)/(\d+)\.png$`)

// sizes are those of the images of each kind, as the sample's.
var sizes = map[string][2]int{
	"cover": {60, 80}, "photo": {120, 68}, "square": {50, 50}, "portrait": {40, 50},
	"story": {27, 48}, "avatar": {20, 20}, "icon": {16, 16}, "card": {120, 63}, "crest": {20, 20},
}

func (f *fakeCDN) RoundTrip(r *http.Request) (*http.Response, error) {
	f.mu.Lock()
	f.requests++
	f.mu.Unlock()
	if r.URL.Host != "cdn.test" {
		f.t.Errorf("unexpected request to %s", r.URL)
		return respond(http.StatusBadGateway, "text/plain", nil), nil
	}
	if m := pngPath.FindStringSubmatch(r.URL.Path); m != nil {
		n, _ := strconv.Atoi(m[2])
		size, ok := sizes[m[1]]
		if !ok {
			return respond(http.StatusNotFound, "text/plain", nil), nil
		}
		return respond(http.StatusOK, "image/png", pngOf(size[0], size[1], n)), nil
	}
	switch r.URL.Path {
	case "/expired.jpg":
		return respond(http.StatusForbidden, "text/plain", []byte("URL signature expired")), nil
	case "/clip.mp4":
		return respond(http.StatusOK, "video/mp4", append([]byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0, 0, 0, 0, 'm', 'p', '4', '2', 'i', 's', 'o', 'm'}, make([]byte, 64)...)), nil
	}
	return respond(http.StatusNotFound, "text/plain", nil), nil
}

func (f *fakeCDN) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests
}

func respond(status int, contentType string, body []byte) *http.Response {
	return &http.Response{
		StatusCode:    status,
		Header:        http.Header{"Content-Type": {contentType}},
		Body:          io.NopCloser(bytes.NewReader(body)),
		ContentLength: int64(len(body)),
	}
}

// pngOf returns a PNG image of the given size, its colour told by seed.
func pngOf(w, h, seed int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	c := color.RGBA{uint8(seed * 40), uint8(255 - seed*20), uint8(seed * 70), 255}
	for y := range h {
		for x := range w {
			img.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err)
	}
	return b.Bytes()
}
