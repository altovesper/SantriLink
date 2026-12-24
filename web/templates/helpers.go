// Package templates holds the templ components for every surface.
package templates

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	"github.com/altovesper/santrilink/internal/ui"
	"github.com/altovesper/santrilink/web"
)

// Icon renders a Lucide icon inline.
func Icon(name string) templ.Component { return templ.Raw(web.Icon(name, "i")) }

// IconC renders a Lucide icon with extra classes.
func IconC(name, class string) templ.Component { return templ.Raw(web.Icon(name, "i "+class)) }

// Star is the eight-point ornament used as a divider.
func Star() templ.Component {
	return templ.Raw(`<svg viewBox="0 0 14 14" aria-hidden="true"><path fill="currentColor" d="M7 0l1.6 3.1L12 2l-1.1 3.4L14 7l-3.1 1.6L12 12l-3.4-1.1L7 14l-1.6-3.1L2 12l1.1-3.4L0 7l3.1-1.6L2 2l3.4 1.1z"/></svg>`)
}

// Page is a numbered page of a five-row list.
type Page struct {
	N, Total, Size int
	// Href builds the link for page n.
	Href func(n int) string
}

// Pages is the number of pages.
func (p Page) Pages() int { return max(1, (p.Total+p.Size-1)/p.Size) }

// Range is "1-5 dari 23".
func (p Page) Range() string {
	if p.Total == 0 {
		return "0 dari 0"
	}
	from := (p.N-1)*p.Size + 1
	to := min(p.N*p.Size, p.Total)
	return itoa(from) + "–" + itoa(to) + " dari " + itoa(p.Total)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		return "-" + string(b)
	}
	return string(b)
}

func initials(s string) string { return ui.Initials(s) }

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func barHeight(n, max int) templ.SafeCSS {
	pct := 12
	if max > 0 {
		pct = 12 + 88*n/max
	}
	return templ.SafeCSS("height:" + itoa(pct) + "%")
}

// asset is web.Asset for templates.
func asset(p string) string { return web.Asset(p) }

func themeColor(dark bool) string {
	if dark {
		return "#161A12"
	}
	return "#2F3A1C"
}

func barWidth(n, max int) templ.SafeCSS {
	pct := 0
	if max > 0 {
		pct = 100 * n / max
	}
	return templ.SafeCSS("width:" + itoa(pct) + "%")
}

// passCode draws the picture of a pass code on the landing: finder squares
// and a fixed pattern seeded from the text. It is an illustration, not a
// scannable code; the real signed QR lives in the app.
func passCode(seed string) templ.Component {
	const n = 21
	var h uint32 = 2166136261
	for i := 0; i < len(seed); i++ {
		h ^= uint32(seed[i])
		h *= 16777619
	}
	finder := func(x, y int) bool {
		for _, o := range [][2]int{{0, 0}, {n - 7, 0}, {0, n - 7}} {
			if x >= o[0] && x < o[0]+7 && y >= o[1] && y < o[1]+7 {
				return true
			}
		}
		return false
	}
	var b strings.Builder
	b.WriteString(`<svg class="pass-code" viewBox="0 0 21 21" aria-hidden="true" shape-rendering="crispEdges"><g fill="currentColor">`)
	for _, o := range [][2]int{{0, 0}, {n - 7, 0}, {0, n - 7}} {
		fmt.Fprintf(&b, `<path d="M%d %dh7v7h-7zM%d %dv5h5v-5z" fill-rule="evenodd"/><rect x="%d" y="%d" width="3" height="3"/>`, o[0], o[1], o[0]+1, o[1]+1, o[0]+2, o[1]+2)
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			h ^= h << 13
			h ^= h >> 17
			h ^= h << 5
			if finder(x, y) || h%100 < 52 {
				continue
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="1" height="1"/>`, x, y)
		}
	}
	b.WriteString(`</g></svg>`)
	return templ.Raw(b.String())
}

func itoa64(n int64) string { return strconv.FormatInt(n, 10) }

func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return s
}

func lastWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[len(f)-1]
	}
	return s
}

func tabIndex(active bool) string {
	if active {
		return "0"
	}
	return "-1"
}

func devSize(w, h int) templ.SafeCSS {
	return templ.SafeCSS("--w:" + itoa(w) + ";--h:" + itoa(h) + ";")
}
