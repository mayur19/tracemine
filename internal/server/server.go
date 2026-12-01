// Package server exposes the engine over HTTP and serves the web interface
// (SPEC §11). Every response uses the same JSON envelope:
//
//	{"ok": true,  "data": ...}
//	{"ok": false, "error": "...", "task": "T-123"}
package server

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"tracemine/internal/analytics"
	"tracemine/internal/dfg"
	"tracemine/internal/eventlog"
	"tracemine/internal/stub"
)

// Server holds one loaded log. The log is immutable, so handlers need no
// locking.
type Server struct {
	log *eventlog.Log
	mux *http.ServeMux
}

// New returns a server for l. When staticDir is not empty, files under it
// are served at /.
func New(l *eventlog.Log, staticDir string) *Server {
	s := &Server{log: l, mux: http.NewServeMux()}
	s.mux.HandleFunc("/api/health", s.health)
	s.mux.HandleFunc("/api/log", s.summary)
	s.mux.HandleFunc("/api/dfg", s.dfg)
	s.mux.HandleFunc("/api/variants", s.variants)
	s.mux.HandleFunc("/api/throughput", s.throughput)
	s.mux.HandleFunc("/api/discover", notYet("T-904", "discovery jobs"))
	s.mux.HandleFunc("/api/align", notYet("T-904", "conformance jobs"))
	s.mux.HandleFunc("/api/bottlenecks", notYet("T-905", "bottleneck endpoint"))
	if staticDir != "" {
		s.mux.Handle("/", http.FileServer(http.Dir(staticDir)))
	}
	return s
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

type envelope struct {
	OK    bool   `json:"ok"`
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
	Task  string `json:"task,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, e envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(e); err != nil {
		log.Printf("server: writing response: %v", err)
	}
}

func ok(w http.ResponseWriter, data any) { writeJSON(w, http.StatusOK, envelope{OK: true, Data: data}) }

func fail(w http.ResponseWriter, status int, err error) {
	e := envelope{Error: err.Error()}
	var ni *stub.NotImplementedError
	if errors.As(err, &ni) {
		e.Task = ni.Task
		status = http.StatusNotImplemented
	}
	writeJSON(w, status, e)
}

func onlyGet(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return false
	}
	return true
}

func notYet(task, feature string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		fail(w, http.StatusNotImplemented, stub.NotImplemented(task, feature))
	}
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if onlyGet(w, r) {
		ok(w, map[string]string{"status": "up"})
	}
}

func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	if !onlyGet(w, r) {
		return
	}
	ok(w, map[string]int{
		"cases":      s.log.NumCases(),
		"events":     s.log.NumEvents(),
		"activities": s.log.Activities().Len(),
		"resources":  s.log.Resources().Len(),
	})
}

func (s *Server) dfg(w http.ResponseWriter, r *http.Request) {
	if onlyGet(w, r) {
		ok(w, dfg.Build(s.log))
	}
}

type variantJSON struct {
	Activities []string `json:"activities"`
	Cases      int      `json:"cases"`
}

func (s *Server) variants(w http.ResponseWriter, r *http.Request) {
	if !onlyGet(w, r) {
		return
	}
	limit := 100
	if q := r.URL.Query().Get("limit"); q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || n < 1 || n > 10000 {
			fail(w, http.StatusBadRequest, errors.New("limit must be an integer between 1 and 10000"))
			return
		}
		limit = n
	}
	all := eventlog.Variants(s.log)
	if len(all) > limit {
		all = all[:limit]
	}
	out := make([]variantJSON, len(all))
	for i, v := range all {
		out[i] = variantJSON{Activities: v.Activities, Cases: v.Count()}
	}
	ok(w, out)
}

func (s *Server) throughput(w http.ResponseWriter, r *http.Request) {
	if onlyGet(w, r) {
		ok(w, analytics.Summarise(analytics.ThroughputTimes(s.log)))
	}
}
