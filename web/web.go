// Package web embeds the static files served by every surface.
package web

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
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

var (
	assetsMu sync.Mutex
	assets   = map[string]string{}
)

// Asset returns the URL of a static file with a content hash, so a changed
// file is never served from an old browser cache.
func Asset(path string) string {
	assetsMu.Lock()
	defer assetsMu.Unlock()
	if u, ok := assets[path]; ok {
		return u
	}
	raw, err := fs.ReadFile(Static, "static/"+path)
	if err != nil {
		panic("unknown asset " + path)
	}
	sum := sha256.Sum256(raw)
	u := "/static/" + path + "?v=" + hex.EncodeToString(sum[:4])
	assets[path] = u
	return u
}
