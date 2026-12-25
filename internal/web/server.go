// Package web is the HTTP layer: the pengurus web app, the wali and gate
// PWAs, and the landing page, all from one Go server.
package web

import (
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/altovesper/santrilink/internal/store"
	"github.com/altovesper/santrilink/internal/store/sqlc"
	"github.com/altovesper/santrilink/internal/ui"
	"github.com/altovesper/santrilink/web"
)

// Server wires the store, the signing key and the live hub together.
type Server struct {
	Store     *store.Store
	Key       ed25519.PrivateKey
	Hub       *Hub
	Slug      string // the demo pesantren
	secret    []byte
	pesantren store.Pesantren
	log       *slog.Logger
}

// New prepares a server for the pesantren with the given slug.
func New(ctx context.Context, s *store.Store, key ed25519.PrivateKey, slug string) (*Server, error) {
	p, err := s.PesantrenBySlug(ctx, slug)
	if err != nil {
		return nil, errors.New("pesantren demo belum ada; jalankan go run ./cmd/seed dulu")
	}
	mac := hmac.New(sha256.New, key.Seed())
	mac.Write([]byte("santrilink session"))
	return &Server{
		Store: s, Key: key, Hub: NewHub(), Slug: slug,
		secret: mac.Sum(nil), pesantren: p, log: slog.Default(),
	}, nil
}

// Routes returns the full handler.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(web.Static, "static")
	mux.Handle("GET /static/", cacheStatic(http.StripPrefix("/static/", http.FileServerFS(static))))

	mux.HandleFunc("GET /{$}", s.landing)
	mux.HandleFunc("POST /simulasi", s.simulate)
	mux.HandleFunc("GET /masuk", s.loginPage)
	mux.HandleFunc("POST /masuk", s.login)
	mux.HandleFunc("POST /keluar", s.logout)
	mux.HandleFunc("GET /demo", s.demo)
	mux.HandleFunc("GET /demo/masuk/{login}", s.demoLogin)

	staff := func(h http.HandlerFunc) http.Handler { return s.need(h, "pengurus", "pengasuh", "musyrif") }
	mux.Handle("GET /app", staff(s.dashboard))
	mux.Handle("GET /app/events", staff(s.events))
	mux.Handle("GET /app/piket", staff(s.roster))
	mux.Handle("GET /app/piket/sel/{id}", staff(s.rosterCell))
	mux.Handle("POST /app/piket/susun", staff(s.rosterGenerate))
	mux.Handle("POST /app/piket/tukar", staff(s.rosterSwap))
	mux.Handle("POST /app/piket/terbitkan", staff(s.rosterPublish))
	mux.Handle("GET /app/izin", staff(s.leaves))
	mux.Handle("POST /app/izin/{id}/{action}", staff(s.leaveDecide))
	mux.Handle("GET /app/santri", staff(s.santriList))
	mux.Handle("GET /app/laporan", staff(s.report))
	mux.Handle("GET /app/panduan", staff(s.guide))

	wali := func(h http.HandlerFunc) http.Handler { return s.need(h, "wali") }
	mux.Handle("GET /wali", wali(s.waliHome))
	mux.Handle("GET /wali/izin/baru", wali(s.waliNew))
	mux.Handle("POST /wali/izin", wali(s.waliSubmit))
	mux.Handle("GET /wali/izin/{id}", wali(s.waliLeave))
	mux.Handle("GET /wali/kabar", wali(s.waliInbox))
	mux.HandleFunc("GET /wali/manifest.webmanifest", s.manifest("wali"))

	gate := func(h http.HandlerFunc) http.Handler { return s.need(h, "petugas_gerbang", "pengurus") }
	mux.Handle("GET /gerbang", gate(s.gateHome))
	mux.Handle("GET /gerbang/kunci", gate(s.gateKeys))
	mux.Handle("POST /gerbang/pindai", gate(s.gateScan))
	mux.HandleFunc("GET /gerbang/manifest.webmanifest", s.manifest("gerbang"))
	mux.HandleFunc("GET /sw.js", s.serviceWorker)
	mux.HandleFunc("GET /robots.txt", s.robots)
	mux.HandleFunc("GET /sitemap.xml", s.sitemap)

	return s.recover(mux)
}

func cacheStatic(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		h.ServeHTTP(w, r)
	})
}

func (s *Server) recover(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				s.log.Error("panic", "path", r.URL.Path, "err", v)
				http.Error(w, "Terjadi galat di server. Muat ulang halaman; bila berulang, hubungi pengelola.", 500)
			}
		}()
		h.ServeHTTP(w, r)
	})
}

// ---------- Session ----------

// Session is the signed cookie a demo login sets.
type Session struct {
	User uuid.UUID `json:"u"`
	Name string    `json:"n"`
	Role string    `json:"r"`
}

type ctxKey struct{}

const cookieName = "sl_session"

func (s *Server) sign(v []byte) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write(v)
	return base64.RawURLEncoding.EncodeToString(v) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Server) setSession(w http.ResponseWriter, sess Session) {
	raw, _ := json.Marshal(sess)
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: s.sign(raw), Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: 7 * 24 * 3600,
	})
}

// surfaceCookie names the cookie the three-screen demo sets for one
// surface. Its path keeps it to that surface, so one browser can hold the
// guardian, the office and the gate at once.
func surfaceCookie(path string) string {
	for _, p := range []string{"/app", "/wali", "/gerbang"} {
		if path == p || strings.HasPrefix(path, p+"/") {
			return "sl" + strings.ReplaceAll(p, "/", "_")
		}
	}
	return ""
}

func (s *Server) session(r *http.Request) (Session, bool) {
	if name := surfaceCookie(r.URL.Path); name != "" {
		if sess, ok := s.readSession(r, name); ok {
			return sess, true
		}
	}
	return s.readSession(r, cookieName)
}

func (s *Server) readSession(r *http.Request, name string) (Session, bool) {
	var sess Session
	c, err := r.Cookie(name)
	if err != nil {
		return sess, false
	}
	body, sig, ok := strings.Cut(c.Value, ".")
	if !ok {
		return sess, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil || s.sign(raw) != body+"."+sig {
		return sess, false
	}
	return sess, json.Unmarshal(raw, &sess) == nil
}

func (s *Server) need(h http.HandlerFunc, roles ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.session(r)
		if !ok {
			http.Redirect(w, r, "/masuk", http.StatusSeeOther)
			return
		}
		for _, role := range roles {
			if sess.Role == role {
				h(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, sess)))
				return
			}
		}
		http.Redirect(w, r, home(sess.Role), http.StatusSeeOther)
	})
}

func home(role string) string {
	switch role {
	case "wali":
		return "/wali"
	case "petugas_gerbang":
		return "/gerbang"
	}
	return "/app"
}

func sessionOf(r *http.Request) Session { return r.Context().Value(ctxKey{}).(Session) }

func (s *Server) scope(r *http.Request) store.Scope {
	sess := sessionOf(r)
	return store.Scope{Pesantren: s.pesantren.ID, User: sess.User, Role: sess.Role}
}

// tx runs fn for the request's scope.
func (s *Server) tx(r *http.Request, fn func(q *sqlc.Queries, tx pgx.Tx) error) error {
	return s.Store.Tx(r.Context(), s.scope(r), fn)
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := c.Render(r.Context(), w); err != nil {
		s.log.Error("render", "path", r.URL.Path, "err", err)
	}
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	s.log.Error("request", "path", r.URL.Path, "err", err)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Data tidak ditemukan atau bukan bagian dari akun ini.", http.StatusNotFound)
		return
	}
	http.Error(w, "Data tidak bisa dimuat. Coba muat ulang; bila berulang, periksa sambungan ke basis data.", http.StatusInternalServerError)
}

// now is the demo clock.
func (s *Server) now() time.Time { return s.Store.Clock().In(ui.WIB) }

func (s *Server) clock() string { return ui.Date(s.now()) + ", " + ui.Clock(s.now()) + " WIB" }
