package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"strconv"
)

// sizes are those of the images of each kind, as the sites show them.
var sizes = map[string][2]int{
	"cover":    {600, 780},
	"photo":    {1200, 675},
	"square":   {800, 800},
	"portrait": {800, 1000},
	"story":    {720, 1280},
	"avatar":   {200, 200},
	"icon":     {128, 128},
	"card":     {1200, 630},
}

// draw returns a JPEG image of the given kind: an abstract scene, a
// newspaper's front page, or someone's portrait, its colours told by n.
func draw(kind, n string) ([]byte, error) {
	size, ok := sizes[kind]
	if !ok {
		return nil, fmt.Errorf("no kind of image %q", kind)
	}
	seed, _ := strconv.Atoi(n)
	img := image.NewRGBA(image.Rect(0, 0, size[0], size[1]))
	hue := math.Mod(float64(seed)*67+float64(len(kind))*29, 360)
	switch kind {
	case "cover":
		drawCover(img, hue)
	case "avatar", "icon":
		drawPortrait(img, hue, kind == "icon")
	default:
		drawScene(img, hue, seed)
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 82}); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// drawScene draws a sky over hills, with a sun.
func drawScene(img *image.RGBA, hue float64, seed int) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	top, bottom := hsv(hue, 0.45, 0.95), hsv(hue+40, 0.65, 0.75)
	for y := range h {
		c := mix(top, bottom, float64(y)/float64(h))
		for x := range w {
			img.Set(x, y, c)
		}
	}
	fillCircle(img, float64(w)*(0.25+0.5*float64(seed%3)/2), float64(h)*0.35, float64(min(w, h))*0.12, hsv(hue+180, 0.25, 1))
	for i, shade := range []float64{0.55, 0.4, 0.28} {
		base := float64(h) * (0.6 + 0.12*float64(i))
		amp := float64(h) * 0.05
		c := hsv(hue+20*float64(i), 0.5, shade)
		for x := range w {
			top := base + amp*math.Sin(float64(x)/float64(w)*math.Pi*(2+float64(i))+float64(seed))
			for y := int(top); y < h; y++ {
				img.Set(x, y, c)
			}
		}
	}
}

// drawCover draws a newspaper's front page: masthead, headline, photo and
// columns of text.
func drawCover(img *image.RGBA, hue float64) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	fillRect(img, 0, 0, w, h, color.RGBA{246, 243, 236, 255})
	ink := color.RGBA{34, 30, 28, 255}
	grey := color.RGBA{160, 155, 148, 255}
	m := w / 20
	fillRect(img, 0, 0, w, h/8, hsv(hue, 0.8, 0.75))
	fillRect(img, m, h/32, w-2*m, h/8-h/16, color.RGBA{255, 255, 255, 255})
	fillRect(img, m, h/8+m, w-2*m, h/16, ink)
	fillRect(img, m, h/8+m+h/16+m/2, w*2/3, h/24, ink)
	photo := image.NewRGBA(image.Rect(0, 0, w-2*m, h*2/5))
	drawScene(photo, hue+90, int(hue))
	for y := range photo.Bounds().Dy() {
		for x := range photo.Bounds().Dx() {
			img.Set(m+x, h/4+m+y, photo.At(x, y))
		}
	}
	colW := (w - 4*m) / 3
	for col := range 3 {
		x := m + col*(colW+m)
		fillRect(img, x, h*7/10, colW, h/40, ink)
		for line := 0; h*7/10+h/20+line*h/50 < h-m; line++ {
			fillRect(img, x, h*7/10+h/20+line*h/50, colW-(line%4)*colW/9, h/110, grey)
		}
	}
}

// drawPortrait draws a head and shoulders, or a logo.
func drawPortrait(img *image.RGBA, hue float64, logo bool) {
	w, h := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	fillRect(img, 0, 0, int(w), int(h), hsv(hue, 0.55, 0.85))
	light := hsv(hue+30, 0.15, 1)
	if logo {
		fillCircle(img, w/2, h/2, w*0.3, light)
		fillCircle(img, w/2, h/2, w*0.15, hsv(hue, 0.7, 0.6))
		return
	}
	fillCircle(img, w/2, h*0.4, w*0.2, light)
	fillCircle(img, w/2, h*1.05, w*0.4, light)
}

func fillRect(img *image.RGBA, x0, y0, w, h int, c color.Color) {
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			img.Set(x, y, c)
		}
	}
}

func fillCircle(img *image.RGBA, cx, cy, r float64, c color.Color) {
	for y := int(cy - r); y <= int(cy+r); y++ {
		for x := int(cx - r); x <= int(cx+r); x++ {
			if dx, dy := float64(x)-cx, float64(y)-cy; dx*dx+dy*dy <= r*r {
				img.Set(x, y, c)
			}
		}
	}
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	f := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t) }
	return color.RGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

// hsv returns the colour of the given hue, in degrees, saturation and
// value, from 0 to 1.
func hsv(h, s, v float64) color.RGBA {
	h = math.Mod(math.Mod(h, 360)+360, 360) / 60
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h, 2)-1))
	var r, g, b float64
	switch int(h) {
	case 0:
		r, g, b = c, x, 0
	case 1:
		r, g, b = x, c, 0
	case 2:
		r, g, b = 0, c, x
	case 3:
		r, g, b = 0, x, c
	case 4:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	m := v - c
	return color.RGBA{uint8((r + m) * 255), uint8((g + m) * 255), uint8((b + m) * 255), 255}
}
