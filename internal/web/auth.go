package web

import (
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/altovesper/santrilink/internal/store"
	"github.com/altovesper/santrilink/internal/store/sqlc"
	"github.com/altovesper/santrilink/internal/ui"
	"github.com/altovesper/santrilink/web/templates"
)

var personas = []templates.Persona{
	{Login: "fauzan", Task: "dasbor, piket, izin", Surface: "Web", Icon: "monitor"},
	{Login: "pengasuh", Task: "persetujuan level 2, laporan", Surface: "Web", Icon: "monitor"},
	{Login: "musyrif1", Task: "persetujuan level 1, kamarnya", Surface: "Web", Icon: "monitor"},
	{Login: "aminah", Task: "wali Ahmad Fauzi", Surface: "PWA", Icon: "smartphone"},
	{Login: "ujang", Task: "pindai surat izin", Surface: "PWA", Icon: "smartphone"},
}

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	people := make([]templates.Persona, 0, len(personas))
	err := s.Store.Tx(r.Context(), store.Scope{Pesantren: s.pesantren.ID}, func(q *sqlc.Queries, _ pgx.Tx) error {
		for _, p := range personas {
			u, err := q.UserByLogin(r.Context(), p.Login)
			if err != nil {
				return err
			}
			p.Name, p.Role = u.Name, ui.Role(string(u.Role))
			people = append(people, p)
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, templates.LoginPage(s.pesantren.Name, people))
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	login := r.FormValue("login")
	var u sqlc.User
	err := s.Store.Tx(r.Context(), store.Scope{Pesantren: s.pesantren.ID}, func(q *sqlc.Queries, _ pgx.Tx) error {
		var err error
		u, err = q.UserByLogin(r.Context(), login)
		return err
	})
	if err != nil {
		http.Redirect(w, r, "/masuk", http.StatusSeeOther)
		return
	}
	s.setSession(w, Session{User: u.ID, Name: u.Name, Role: string(u.Role)})
	http.Redirect(w, r, home(string(u.Role)), http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
