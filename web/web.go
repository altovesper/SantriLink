// Package web embeds the static files served by every surface.
package web

import (
	"embed"
	"io/fs"
	"strings"
	"sync"
)

//go:embed static
var Static embed.FS

var (
	iconsMu sync.Mutex
	icons   = map[string]string{}
)

// Icon returns a Lucide icon as inline SVG with the given class. Icons are
// read once from the vendored set.
func Icon(name, class string) string {
	iconsMu.Lock()
	defer iconsMu.Unlock()
	body, ok := icons[name]
	if !ok {
		raw, err := fs.ReadFile(Static, "static/vendor/icons/"+name+".svg")
		if err != nil {
			panic("unknown icon " + name)
		}
		s := string(raw)
		s = s[strings.Index(s, ">")+1 : strings.LastIndex(s, "</svg>")]
		body = strings.Join(strings.Fields(s), " ")
		icons[name] = body
	}
	return `<svg class="` + class + `" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">` + body + `</svg>`
}
