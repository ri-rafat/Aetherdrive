// Phase 11C: zero-dependency PWA PNG icon generator (Go stdlib image/png).
// Draws a full-bleed accent square (maskable-safe) with a white cloud mark.
// Generated once per (size, accent) and cached in memory.
package admin

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"sync"
)

var (
	iconCacheMu sync.Mutex
	iconCache   = map[string][]byte{}
)

func parseHexColor(hex string) color.RGBA {
	hex = strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(hex) != 6 {
		return color.RGBA{R: 13, G: 148, B: 136, A: 255}
	}
	val := func(i int) uint8 {
		h := func(c byte) uint8 {
			switch {
			case c >= '0' && c <= '9':
				return c - '0'
			case c >= 'a' && c <= 'f':
				return c - 'a' + 10
			case c >= 'A' && c <= 'F':
				return c - 'A' + 10
			}
			return 0
		}
		return h(hex[i])<<4 | h(hex[i+1])
	}
	return color.RGBA{R: val(0), G: val(2), B: val(4), A: 255}
}

func pwaIconPNG(size int, accent string) []byte {
	key := strings.ToUpper(accent) + ":" + iconItoa(size)
	iconCacheMu.Lock()
	if cached, ok := iconCache[key]; ok {
		iconCacheMu.Unlock()
		return cached
	}
	iconCacheMu.Unlock()

	bg := parseHexColor(accent)
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.SetRGBA(x, y, bg)
		}
	}
	f := func(v float64) int { return int(v * float64(size)) }
	// Cloud mark: three overlapping discs + a rounded base bar.
	discs := [][3]float64{{0.36, 0.56, 0.13}, {0.50, 0.47, 0.17}, {0.64, 0.56, 0.13}}
	for _, d := range discs {
		fillCircle(img, f(d[0]), f(d[1]), f(d[2]), white)
	}
	fillRect(img, f(0.30), f(0.56), f(0.70), f(0.68), white)
	fillCircle(img, f(0.30), f(0.62), f(0.06), white)
	fillCircle(img, f(0.70), f(0.62), f(0.06), white)
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	out := buf.Bytes()
	iconCacheMu.Lock()
	if len(iconCache) > 32 {
		iconCache = map[string][]byte{}
	}
	iconCache[key] = out
	iconCacheMu.Unlock()
	return out
}

func fillCircle(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	rr := r * r
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= rr && image.Pt(x, y).In(img.Bounds()) {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if image.Pt(x, y).In(img.Bounds()) {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

func iconItoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
