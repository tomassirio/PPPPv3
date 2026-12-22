package pibs

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// A Spinda avatar (8f): our own drawing, no ROM art. Like the game's Spinda, its four spots move by
// the nibbles of a 32-bit personality, md5 of the Pib's uuid (pictureCol), so every Pib's is their own.

// spindaSpots are the spots' places with every nibble 8 (the middle of their 16 steps).
var spindaSpots = [4][2]int{{19, 26}, {45, 26}, {22, 46}, {42, 46}}

// Spinda draws the Spinda of personality pid as a 64x64 SVG.
func Spinda(pid uint32) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">` +
		`<defs><clipPath id="s"><ellipse cx="17" cy="17" rx="8" ry="13" transform="rotate(-22 17 17)"/>` +
		`<ellipse cx="47" cy="17" rx="8" ry="13" transform="rotate(22 47 17)"/><ellipse cx="32" cy="38" rx="22" ry="20"/></clipPath></defs>` +
		`<g fill="#f2e2b8" stroke="#6b4a2b" stroke-width="1.5"><ellipse cx="17" cy="17" rx="8" ry="13" transform="rotate(-22 17 17)"/>` +
		`<ellipse cx="47" cy="17" rx="8" ry="13" transform="rotate(22 47 17)"/><ellipse cx="32" cy="38" rx="22" ry="20"/></g>` +
		`<g clip-path="url(#s)" fill="#d9483b">`)
	for i, s := range spindaSpots {
		n := pid >> (8 * i)
		x, y := s[0]+int(n&0xF)-8, s[1]+int(n>>4&0xF)-8
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="7"/>`, x, y)
	}
	b.WriteString(`</g><g fill="none" stroke="#3a2a1a" stroke-width="1.4"><path d="M25 36a2.5 2.5 0 1 1 2.5 2.5a4 4 0 1 1 4-4"/>` +
		`<path d="M39 36a2.5 2.5 0 1 0-2.5 2.5a4 4 0 1 0-4-4"/><path d="M29 47q3 3 6 0"/></g></svg>`)
	return b.String()
}

// SpindaSVG serves GET /api/v1/spinda/{pid}: pid is "<8 hex digits>.svg", as cols makes it.
func SpindaSVG(w http.ResponseWriter, r *http.Request) {
	hex, ok := strings.CutSuffix(r.PathValue("pid"), ".svg")
	pid, err := strconv.ParseUint(hex, 16, 32)
	if !ok || len(hex) != 8 || err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	_, _ = w.Write([]byte(Spinda(uint32(pid))))
}
