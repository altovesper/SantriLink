package web

import (
	"fmt"
	"net/http"
)

// publicURL is where the public pages live; search engines get it in
// robots.txt and the sitemap.
const publicURL = "https://santrilink.scripta.web.id"

// robots lets crawlers read the public pages and keeps them out of the
// signed-in surfaces, which only show a login without a session anyway.
func (s *Server) robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /app\nDisallow: /wali\nDisallow: /gerbang\nDisallow: /demo/masuk/\n\nSitemap: %s/sitemap.xml\n", publicURL)
}

func (s *Server) sitemap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>`+"\n"+`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`+"\n")
	for _, p := range []struct{ path, prio string }{{"/", "1.0"}, {"/demo", "0.8"}, {"/masuk", "0.6"}} {
		fmt.Fprintf(w, "  <url><loc>%s%s</loc><changefreq>monthly</changefreq><priority>%s</priority></url>\n", publicURL, p.path, p.prio)
	}
	fmt.Fprint(w, "</urlset>\n")
}
