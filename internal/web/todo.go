package web

import "net/http"

func notYet(w http.ResponseWriter, r *http.Request) { http.Error(w, "belum dibuat", 501) }

func (s *Server) landing(w http.ResponseWriter, r *http.Request)  { http.Redirect(w, r, "/masuk", 303) }
func (s *Server) simulate(w http.ResponseWriter, r *http.Request) { notYet(w, r) }
