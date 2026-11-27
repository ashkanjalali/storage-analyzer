package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"storage-analyzer/internal/scanner"
)

type scanJob struct {
	ID       string            `json:"id"`
	Status   string            `json:"status"`
	Progress scanner.Progress  `json:"progress"`
	Result   *scanner.Result   `json:"result,omitempty"`
	Error    string            `json:"error,omitempty"`
	Cancel   context.CancelFunc `json:"-"`
}

type Server struct {
	mu   sync.RWMutex
	jobs map[string]*scanJob
}

func New() *Server { return &Server{jobs: make(map[string]*scanJob)} }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.health)
	mux.HandleFunc("/api/scan", s.startScan)
	mux.HandleFunc("/api/scan/", s.scanByID)
	return corsLocalhost(mux)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type startRequest struct {
	Root       string `json:"root"`
	TopFiles   int    `json:"top_files"`
	TopFolders int    `json:"top_folders"`
}

func (s *Server) startScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req startRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	root := strings.TrimSpace(req.Root)
	if root == "" || !filepath.IsAbs(root) {
		http.Error(w, "root must be an absolute local directory path", http.StatusBadRequest)
		return
	}
	if req.TopFiles <= 0 { req.TopFiles = 100 }
	if req.TopFolders <= 0 { req.TopFolders = 100 }

	id := fmt.Sprintf("%d", time.Now().UnixNano())
	ctx, cancel := context.WithCancel(context.Background())
	job := &scanJob{ID: id, Status: "running", Cancel: cancel}

	s.mu.Lock()
	s.jobs[id] = job
	s.mu.Unlock()

	go func() {
		result, err := scanner.Scan(ctx, scanner.Config{
			Root: root, TopFiles: req.TopFiles, TopFolders: req.TopFolders,
		}, func(p scanner.Progress) {
			s.mu.Lock()
			job.Progress = p
			s.mu.Unlock()
		})
		s.mu.Lock()
		defer s.mu.Unlock()
		if err != nil {
			job.Status = "failed"
			if ctx.Err() != nil { job.Status = "cancelled" }
			job.Error = err.Error()
		} else {
			result.ID = id
			job.Result = &result
			job.Status = "completed"
		}
		job.Cancel = nil
	}()

	writeJSON(w, http.StatusAccepted, map[string]string{"id": id, "status": "running"})
}

func (s *Server) scanByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/scan/"), "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r); return
	}
	s.mu.RLock()
	job := s.jobs[parts[0]]
	if job == nil {
		s.mu.RUnlock()
		http.NotFound(w, r); return
	}
	snapshot := *job
	s.mu.RUnlock()

	if len(parts) == 2 && parts[1] == "cancel" && r.Method == http.MethodPost {
		s.mu.Lock()
		if job.Cancel != nil { job.Cancel() }
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]string{"status": "cancelling"})
		return
	}
	if len(parts) != 1 || r.Method != http.MethodGet {
		http.NotFound(w, r); return
	}
	writeJSON(w, http.StatusOK, snapshot)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Only allow browser requests from local development origins.
func corsLocalhost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "http://127.0.0.1:") {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			} else {
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent); return
		}
		next.ServeHTTP(w, r)
	})
}
