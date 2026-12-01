package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"tracemine/internal/generate"
	"tracemine/internal/ptree"
)

func newTest(t *testing.T) *Server {
	t.Helper()
	l, err := generate.Log(generate.TreeModel{Tree: ptree.MustParse("seq(a, xor(b, c), d)")}, generate.Config{Cases: 100, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	return New(l, "")
}

func get(t *testing.T, s *Server, method, path string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("%s: bad json %q", path, rec.Body.String())
	}
	return rec.Code, body
}

func TestEndpoints(t *testing.T) {
	s := newTest(t)
	for _, p := range []string{"/api/health", "/api/log", "/api/dfg", "/api/variants?limit=1", "/api/throughput"} {
		code, body := get(t, s, http.MethodGet, p)
		if code != 200 || body["ok"] != true {
			t.Errorf("%s: %d %v", p, code, body)
		}
	}
	_, body := get(t, s, http.MethodGet, "/api/variants?limit=1")
	if n := len(body["data"].([]any)); n != 1 {
		t.Errorf("limit ignored: %d", n)
	}
}

func TestErrors(t *testing.T) {
	s := newTest(t)
	if code, body := get(t, s, http.MethodGet, "/api/variants?limit=zero"); code != 400 || body["ok"] != false {
		t.Errorf("bad limit: %d", code)
	}
	if code, _ := get(t, s, http.MethodPost, "/api/dfg"); code != 405 {
		t.Errorf("POST dfg: %d", code)
	}
	code, body := get(t, s, http.MethodPost, "/api/discover")
	if code != 501 || body["task"] != "T-904" {
		t.Errorf("discover: %d %v", code, body)
	}
}
