package analytics

import (
	"errors"
	"testing"

	"tracemine/internal/generate"
	"tracemine/internal/ptree"
	"tracemine/internal/stub"
)

func TestSummariseHandValues(t *testing.T) {
	in := []int64{50, 10, 40, 20, 30, 100, 60, 70, 80, 90}
	s := Summarise(in)
	if s.Count != 10 || s.MinMs != 10 || s.MaxMs != 100 || s.MeanMs != 55 || s.P50Ms != 50 || s.P90Ms != 90 {
		t.Errorf("got %+v", s)
	}
	if in[0] != 50 {
		t.Error("input mutated")
	}
	if (Summarise(nil) != Summary{}) {
		t.Error("empty summary")
	}
}

func TestThroughputTimes(t *testing.T) {
	l, err := generate.Log(generate.TreeModel{Tree: ptree.MustParse("seq(a, b, c)")}, generate.Config{Cases: 50, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	tt := ThroughputTimes(l)
	for c, v := range tt {
		s, e := l.CaseSpan(c)
		if v != l.TimeMs(e-1)-l.TimeMs(s) || v <= 0 {
			t.Fatalf("case %d: %d", c, v)
		}
	}
	if _, err := Bottlenecks(l, 5); !errors.Is(err, stub.ErrNotImplemented) {
		t.Error(err)
	}
}
