package generate

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"tracemine/internal/pnet"
	"tracemine/internal/ptree"
)

func TestDeterministic(t *testing.T) {
	m := TreeModel{Tree: ptree.MustParse("seq(a, xor(b, c), and(d, e), f)")}
	l1, err := Log(m, Config{Cases: 200, Seed: 9})
	if err != nil {
		t.Fatal(err)
	}
	l2, _ := Log(m, Config{Cases: 200, Seed: 9})
	if l1.NumEvents() != l2.NumEvents() {
		t.Fatal("event counts differ")
	}
	for e := 0; e < l1.NumEvents(); e++ {
		if l1.ActivityCode(e) != l2.ActivityCode(e) || l1.TimeMs(e) != l2.TimeMs(e) {
			t.Fatalf("event %d differs", e)
		}
	}
	l3, _ := Log(m, Config{Cases: 200, Seed: 10})
	same := l3.NumEvents() == l1.NumEvents()
	for c := 0; same && c < 200; c++ {
		same = strings.Join(l1.Trace(c), "") == strings.Join(l3.Trace(c), "")
	}
	if same {
		t.Error("different seeds produced the same log")
	}
}

func TestTimestampsIncreaseAndDurationsMatch(t *testing.T) {
	m := TreeModel{Tree: ptree.MustParse("seq(a, b)")}
	l, err := Log(m, Config{Cases: 20000, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	var sum float64
	for c := 0; c < l.NumCases(); c++ {
		s, e := l.CaseSpan(c)
		if l.TimeMs(s+1) < l.TimeMs(s) {
			t.Fatal("timestamps not increasing")
		}
		sum += float64(l.TimeMs(e-1) - l.TimeMs(e-2))
	}
	mean := time.Duration(sum/float64(l.NumCases())) * time.Millisecond
	want := MeanDuration("b")
	if mean < want*95/100 || mean > want*105/100 {
		t.Errorf("mean duration of b = %v, want about %v", mean, want)
	}
}

func TestResourcesComeFromPools(t *testing.T) {
	m := TreeModel{Tree: ptree.MustParse("seq(a, b, c)")}
	l, _ := Log(m, Config{Cases: 3000, Seed: 2})
	perAct := map[string]map[string]bool{}
	for c := 0; c < l.NumCases(); c++ {
		s, e := l.CaseSpan(c)
		for ev := s; ev < e; ev++ {
			a := l.Activities().Name(l.ActivityCode(ev))
			if perAct[a] == nil {
				perAct[a] = map[string]bool{}
			}
			perAct[a][l.Resources().Name(l.ResourceCode(ev))] = true
		}
	}
	for a, rs := range perAct {
		if len(rs) != PoolSize(a) {
			t.Errorf("activity %s used %d resources, pool size %d", a, len(rs), PoolSize(a))
		}
	}
}

func TestNoiseRates(t *testing.T) {
	m := TreeModel{Tree: ptree.MustParse("seq(a, b, c, d, e)")}
	const n = 50000
	clean, _ := Traces(m, Config{Cases: n, Seed: 5})
	noisy, _ := Traces(m, Config{Cases: n, Seed: 5, Noise: Noise{Remove: 0.1}})
	changed := 0
	for i := range clean {
		if len(noisy[i]) != len(clean[i]) {
			changed++
		}
	}
	rate := float64(changed) / n
	if rate < 0.09 || rate > 0.11 {
		t.Errorf("removal rate %.3f, want about 0.10", rate)
	}
}

func TestNetModel(t *testing.T) {
	net := pnet.Spec{Transitions: []string{"t1 a: p0 -> p1", "t2 b: p1 -> p2", "t3 tau: p1 -> p2"}, Initial: []string{"p0"}, Final: []string{"p2"}}.MustBuild()
	traces, err := Traces(NetModel{Net: net}, Config{Cases: 500, Seed: 4})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, tr := range traces {
		seen[strings.Join(tr, "")] = true
	}
	if len(seen) != 2 || !seen["a"] || !seen["ab"] {
		t.Errorf("traces = %v", seen)
	}
}

func TestDistortDoesNotMutate(t *testing.T) {
	in := []string{"a", "b", "c"}
	_ = distort(in, []string{"x"}, Noise{Swap: 1, Remove: 1, Insert: 1}, rand.New(rand.NewSource(1)))
	if strings.Join(in, "") != "abc" {
		t.Fatal("input mutated")
	}
}
