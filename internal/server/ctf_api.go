package server

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func (s *Server) handleCTF(w http.ResponseWriter, r *http.Request) {
	n := strings.TrimSpace(r.URL.Query().Get("n"))
	var (
		res any
		err error
	)
	switch r.URL.Path {
	case "/api/ctf/questions":
		res, err = s.app.CTFQuestions()
	case "/api/ctf/question":
		res, err = s.app.CTFQuestion(n)
	case "/api/ctf/hint":
		res, err = s.app.CTFHint(n)
	case "/api/ctf/flag":
		var in struct {
			Flag string `json:"flag"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&in) != nil {
			fail(w, 400, "bad json")
			return
		}
		res, err = s.app.CTFSubmitFlag(n, in.Flag)
	case "/api/ctf/reset":
		res, err = s.app.CTFReset(n)
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.failErr(w, err)
		return
	}
	js(w, res, 200)
}
