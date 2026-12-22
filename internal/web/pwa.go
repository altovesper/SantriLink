package web

import (
	"encoding/json"
	"io/fs"
	"net/http"

	"github.com/altovesper/santrilink/web"
)

// manifest describes one of the two installable phone apps.
func (s *Server) manifest(kind string) http.HandlerFunc {
	m := map[string]any{
		"lang": "id", "display": "standalone", "start_url": "/" + kind, "scope": "/",
	}
	switch kind {
	case "wali":
		m["name"], m["short_name"] = "SantriLink Wali", "Wali"
		m["description"] = "Izin, surat izin QR, dan kabar putra Anda di pondok."
		m["background_color"], m["theme_color"] = "#F4EFE3", "#2F3A1C"
		m["icons"] = []map[string]string{
			{"src": "/static/icon-192.png", "sizes": "192x192", "type": "image/png"},
			{"src": "/static/icon-512.png", "sizes": "512x512", "type": "image/png", "purpose": "any maskable"},
		}
	default:
		m["name"], m["short_name"] = "SantriLink Gerbang", "Gerbang"
		m["description"] = "Pindai surat izin keluar dan kembali, juga tanpa sinyal."
		m["background_color"], m["theme_color"] = "#161A12", "#0E110B"
		m["icons"] = []map[string]string{
			{"src": "/static/icon-gate-512.png", "sizes": "512x512", "type": "image/png", "purpose": "any maskable"},
		}
	}
	body, _ := json.Marshal(m)
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json")
		_, _ = w.Write(body)
	}
}

// serviceWorker is served from the root so its scope covers both apps.
func (s *Server) serviceWorker(w http.ResponseWriter, r *http.Request) {
	body, err := fs.ReadFile(web.Static, "static/js/sw.js")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(body)
}
