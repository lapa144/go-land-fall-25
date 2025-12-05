package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func patternDims(p string) (w, h int) {
	lines := strings.Split(strings.TrimSpace(p), "\n")

	h = len(lines)
	if h == 0 {
		return 0, 0
	}

	w = len([]rune(lines[0]))

	return
}

func drawGlyph(img *image.RGBA, offsetX, k int, pattern string, fg, bg color.Color) {
	lines := strings.Split(strings.TrimSpace(pattern), "\n")
	for gy, line := range lines {
		for gx, ch := range line {
			var c color.Color
			if ch == '1' {
				c = fg
			} else {
				c = bg
			}

			startX := (offsetX + gx) * k

			startY := gy * k
			for dy := 0; dy < k; dy++ {
				for dx := 0; dx < k; dx++ {
					img.Set(startX+dx, startY+dy, c)
				}
			}
		}
	}
}

func validTimeFormat(s string) bool {
	if len(s) != 8 {
		return false
	}

	if s[2] != ':' || s[5] != ':' {
		return false
	}

	idxs := []int{0, 1, 3, 4, 6, 7}
	for _, i := range idxs {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}

	return true
}

func clockHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	timeStr := q.Get("time")

	var t time.Time
	if timeStr == "" {
		t = time.Now()
	} else {
		if !validTimeFormat(timeStr) {
			http.Error(w, "invalid time", http.StatusBadRequest)
			return
		}

		parsed, err := time.Parse("15:04:05", timeStr)
		if err != nil {
			http.Error(w, "invalid time", http.StatusBadRequest)
			return
		}

		t = parsed
	}

	formatted := t.Format("15:04:05")

	kStr := q.Get("k")
	k := 1

	if kStr != "" {
		kk, err := strconv.Atoi(kStr)
		if err != nil || kk < 1 || kk > 30 {
			http.Error(w, "invalid k", http.StatusBadRequest)
			return
		}

		k = kk
	}

	digitPatterns := map[rune]string{
		'0': Zero,
		'1': One,
		'2': Two,
		'3': Three,
		'4': Four,
		'5': Five,
		'6': Six,
		'7': Seven,
		'8': Eight,
		'9': Nine,
		':': Colon,
	}

	digitW, digitH := patternDims(Zero)
	colonW, _ := patternDims(Colon)

	totalW := (6*digitW + 2*colonW) * k
	totalH := digitH * k

	img := image.NewRGBA(image.Rect(0, 0, totalW, totalH))
	bg := color.RGBA{255, 255, 255, 255}
	fg := Cyan

	offsetX := 0

	for _, ch := range formatted {
		pat, ok := digitPatterns[ch]
		if !ok {
			http.Error(w, "invalid char", http.StatusBadRequest)
			return
		}

		drawGlyph(img, offsetX, k, pat, fg, bg)
		wGlyph, _ := patternDims(pat)
		offsetX += wGlyph
	}

	w.Header().Set("Content-Type", "image/png")

	if err := png.Encode(w, img); err != nil {
		log.Println("png encode error:", err)
	}
}

func main() {
	port := flag.Int("port", 8080, "port to listen on")
	flag.Parse()

	addr := fmt.Sprintf(":%d", *port)

	mux := http.NewServeMux()
	mux.HandleFunc("/", clockHandler)

	log.Printf("listening on %s\n", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
