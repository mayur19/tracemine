package pnet

import (
	"errors"
	"math/rand"
	"strings"
	"testing"

	"tracemine/internal/ptree"
	"tracemine/internal/stub"
)

var parallel = Spec{
	Transitions: []string{
		"t1 a: p0 -> p1, p2",
		"t2 b: p1 -> p3",
		"t3 c: p2 -> p4",
		"t4 d: p3, p4 -> p5",
	},
	Initial: []string{"p0"},
	Final:   []string{"p5"},
}

func TestBuildAndFire(t *testing.T) {
	n := parallel.MustBuild()
	if len(n.Places) != 6 || len(n.Transitions) != 4 {
		t.Fatalf("got %d places %d transitions", len(n.Places), len(n.Transitions))
	}
	if got := n.EnabledSet(n.Initial); len(got) != 1 || got[0] != 0 {
		t.Fatalf("enabled at start = %v", got)
	}
	m := n.Fire(n.Initial, 0)
	if m.Key() != "0,1,1,0,0,0" {
		t.Errorf("after a: %s", m.Key())
	}
	if n.Initial.Key() != "1,0,0,0,0,0" {
		t.Errorf("Fire mutated the initial marking")
	}
	if n.Enabled(m, 3) {
		t.Errorf("d must wait for both branches")
	}
}

func TestWeightedArc(t *testing.T) {
	n := Spec{Transitions: []string{"t1 a: p0 -> p1, p1", "t2 b: p1, p1 -> p2"}, Initial: []string{"p0"}, Final: []string{"p2"}}.MustBuild()
	m := n.Fire(n.Initial, 0)
	if m.Key() != "0,2,0" || !n.Enabled(m, 1) {
		t.Fatalf("weighted arcs broken: %s", m.Key())
	}
}

func TestSpecErrors(t *testing.T) {
	bad := []Spec{
		{Transitions: []string{"t1 a p0 -> p1"}},
		{Transitions: []string{"t1: p0 -> p1"}},
		{Transitions: []string{"t1 a: p0 p1"}},
		{Transitions: []string{"t1 a: -> p1"}},
		{Transitions: []string{"t1 a: p0 -> p1", "t1 b: p1 -> p2"}},
		{Transitions: []string{"t1 a: p0 -> p1"}, Initial: []string{" "}},
	}
	for i, s := range bad {
		if _, err := s.Build(); err == nil {
			t.Errorf("spec %d: expected error", i)
		}
	}
}

func TestPlay(t *testing.T) {
	n := parallel.MustBuild()
	rng := rand.New(rand.NewSource(3))
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		tr, err := n.Play(rng, 100)
		if err != nil {
			t.Fatal(err)
		}
		seen[strings.Join(tr, "")] = true
	}
	if len(seen) != 2 || !seen["abcd"] || !seen["acbd"] {
		t.Errorf("traces = %v", seen)
	}
	dead := Spec{Transitions: []string{"t1 a: p0 -> p1"}, Initial: []string{"p0"}, Final: []string{"p2"}}.MustBuild()
	if _, err := dead.Play(rng, 10); err == nil {
		t.Errorf("expected deadlock error")
	}
}

func TestStubs(t *testing.T) {
	if _, err := CheckSoundness(parallel.MustBuild(), 10); !errors.Is(err, stub.ErrNotImplemented) {
		t.Error(err)
	}
	if _, err := FromTree(ptree.Act("a")); !errors.Is(err, stub.ErrNotImplemented) {
		t.Error(err)
	}
}
