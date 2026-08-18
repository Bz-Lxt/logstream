package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (s *Server) handleAppend(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Topic string `json:"topic"`
		Body  string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	got, err := s.relay.Append(r.Context(), in.Topic, in.Body)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, got)
}

func (s *Server) handleRead(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	got, err := s.relay.ReadTopic(r.Context(), r.URL.Query().Get("topic"), n)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, got)
}
