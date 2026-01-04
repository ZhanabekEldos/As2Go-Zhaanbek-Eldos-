package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"assignment2/internal/model"
	"assignment2/internal/store"
)

type Server struct {
	store      *store.Store[string, string]
	startTime  time.Time
	reqCounter int64
}

func NewServer(store *store.Store[string, string]) *Server {
	return &Server{
		store:     store,
		startTime: time.Now(),
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/data", s.handleData)
	mux.HandleFunc("/data/", s.handleDataByKey)
	mux.HandleFunc("/stats", s.handleStats)
	return s.countMiddleware(mux)
}

func (s *Server) countMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&s.reqCounter, 1)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleData(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req model.DataRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
			req.Key == "" || req.Value == "" {
			http.Error(w, "invalid input", http.StatusBadRequest)
			return
		}
		s.store.Set(req.Key, req.Value)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(req)

	case http.MethodGet:
		json.NewEncoder(w).Encode(s.store.Snapshot())

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleDataByKey(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/data/")
	if key == "" {
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		if v, ok := s.store.Get(key); ok {
			json.NewEncoder(w).Encode(map[string]string{key: v})
			return
		}
		http.NotFound(w, r)

	case http.MethodDelete:
		if s.store.Delete(key) {
			w.WriteHeader(http.StatusOK)
			return
		}
		http.NotFound(w, r)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats := model.Stats{
		Requests: atomic.LoadInt64(&s.reqCounter),
		Keys:     s.store.Count(),
		Uptime:   int64(time.Since(s.startTime).Seconds()),
	}
	json.NewEncoder(w).Encode(stats)
}
func (s *Server) RequestCounter() *int64 {
	return &s.reqCounter
}
