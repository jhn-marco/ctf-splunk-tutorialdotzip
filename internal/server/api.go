package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"splunk-ticketing/internal/app"
)

func js(w http.ResponseWriter, v any, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) { js(w, map[string]string{"error": msg}, code) }

func (s *Server) failErr(w http.ResponseWriter, err error) {
	var ae *app.Error
	if errors.As(err, &ae) {
		fail(w, ae.Code, ae.Message)
		return
	}
	fail(w, 500, err.Error())
}

func (s *Server) api(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/ctf/") {
		s.handleCTF(w, r)
		return
	}
	key := r.URL.Query().Get("key")
	switch r.URL.Path {
	case "/api/writeups":
		js(w, map[string]any{"docs": s.app.WriteupDocs()}, 200)
	case "/api/tickets":
		js(w, s.app.ListTickets(), 200)
	case "/api/import":
		b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		res, err := s.app.ImportTicket(string(b))
		if err != nil {
			s.failErr(w, err)
			return
		}
		js(w, res, 200)
	case "/api/ticket":
		res, err := s.app.GetTicket(key)
		if err != nil {
			s.failErr(w, err)
			return
		}
		js(w, res, 200)
	case "/api/save":
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 2<<20))
		res, err := s.app.SaveTicket(key, raw)
		if err != nil {
			s.failErr(w, err)
			return
		}
		js(w, res, 200)
	case "/api/status":
		var in struct {
			Status string `json:"status"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&in)
		res, err := s.app.SetStatus(key, in.Status)
		if err != nil {
			s.failErr(w, err)
			return
		}
		js(w, res, 200)
	case "/api/screenshot":
		data, _ := io.ReadAll(io.LimitReader(r.Body, 10<<20+1))
		res, err := s.app.SaveScreenshot(key, r.Header.Get("Content-Type"), data)
		if err != nil {
			s.failErr(w, err)
			return
		}
		js(w, res, 200)
	case "/api/screenshot-delete":
		var in struct {
			Name string `json:"name"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&in) != nil {
			fail(w, 400, "bad screenshot name")
			return
		}
		res, err := s.app.DeleteScreenshot(key, in.Name)
		if err != nil {
			s.failErr(w, err)
			return
		}
		js(w, res, 200)
	case "/api/report":
		res, err := s.app.ExportTicket(key, r.URL.Query().Get("kind"))
		if err != nil {
			s.failErr(w, err)
			return
		}
		js(w, res, 200)
	case "/api/delete":
		res, err := s.app.DeleteTicket(key)
		if err != nil {
			s.failErr(w, err)
			return
		}
		js(w, res, 200)
	default:
		http.NotFound(w, r)
	}
}
