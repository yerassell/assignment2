package server

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/yerassell/assignment2/internal/model"
	"github.com/yerassell/assignment2/internal/store"
)

type Server struct {
	store    *store.Store[string, string]
	requests atomic.Int64
	started  time.Time
}

func New(st *store.Store[string, string]) *Server {
	return &Server{store: st, started: time.Now()}
}

func (s *Server) Requests() int64 { return s.requests.Load() }
func (s *Server) Keys() int       { return s.store.Len() }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /data", s.handlePost)
	mux.HandleFunc("GET /data", s.handleList)
	mux.HandleFunc("GET /data/{key}", s.handleGet)
	mux.HandleFunc("DELETE /data/{key}", s.handleDelete)
	mux.HandleFunc("GET /stats", s.handleStats)
	return s.count(mux)
}

func (s *Server) count(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, model.ErrorResponse{Error: msg})
}

func (s *Server) handlePost(w http.ResponseWriter, r *http.Request) {
	var req model.StoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.Key == "" || req.Value == "" {
		writeError(w, http.StatusBadRequest, "key and value are required")
		return
	}
	s.store.Set(req.Key, req.Value)
	writeJSON(w, http.StatusCreated, model.Pair{Key: req.Key, Value: req.Value})
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Snapshot())
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	v, ok := s.store.Get(key)
	if !ok {
		writeError(w, http.StatusNotFound, "key "+key+" not found")
		return
	}
	writeJSON(w, http.StatusOK, model.Pair{Key: key, Value: v})
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	v, ok := s.store.Remove(key)
	if !ok {
		writeError(w, http.StatusNotFound, "key "+key+" not found")
		return
	}
	writeJSON(w, http.StatusOK, model.Pair{Key: key, Value: v})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, model.StatsResponse{
		Requests:      s.requests.Load(),
		Keys:          s.store.Len(),
		UptimeSeconds: int64(time.Since(s.started).Seconds()),
	})
}

