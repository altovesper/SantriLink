package web

import "net/http"

func notYet(w http.ResponseWriter, r *http.Request) { http.Error(w, "belum dibuat", 501) }

func (s *Server) leaves(w http.ResponseWriter, r *http.Request)        { notYet(w, r) }
func (s *Server) leaveDetail(w http.ResponseWriter, r *http.Request)   { notYet(w, r) }
func (s *Server) leaveDecide(w http.ResponseWriter, r *http.Request)   { notYet(w, r) }
func (s *Server) santriList(w http.ResponseWriter, r *http.Request)    { notYet(w, r) }
func (s *Server) report(w http.ResponseWriter, r *http.Request)        { notYet(w, r) }
func (s *Server) guide(w http.ResponseWriter, r *http.Request)         { notYet(w, r) }
func (s *Server) waliHome(w http.ResponseWriter, r *http.Request)      { notYet(w, r) }
func (s *Server) waliNew(w http.ResponseWriter, r *http.Request)       { notYet(w, r) }
func (s *Server) waliSubmit(w http.ResponseWriter, r *http.Request)    { notYet(w, r) }
func (s *Server) waliLeave(w http.ResponseWriter, r *http.Request)     { notYet(w, r) }
func (s *Server) waliInbox(w http.ResponseWriter, r *http.Request)     { notYet(w, r) }
func (s *Server) gateHome(w http.ResponseWriter, r *http.Request)      { notYet(w, r) }
func (s *Server) gateKeys(w http.ResponseWriter, r *http.Request)      { notYet(w, r) }
func (s *Server) gateScan(w http.ResponseWriter, r *http.Request)      { notYet(w, r) }
func (s *Server) serviceWorker(w http.ResponseWriter, r *http.Request) { notYet(w, r) }
func (s *Server) landing(w http.ResponseWriter, r *http.Request)       { http.Redirect(w, r, "/masuk", 303) }
func (s *Server) simulate(w http.ResponseWriter, r *http.Request)      { notYet(w, r) }
func (s *Server) manifest(kind string) http.HandlerFunc                { return notYet }
