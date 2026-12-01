package suite

import (
	"strings"
	"testing"

	"tracemine/internal/align"
	"tracemine/internal/dfg"
	"tracemine/internal/generate"
	"tracemine/internal/ptree"
)

const dir = "../../testdata/conformance"

// TestAlignmentFixturesAreOptimal proves every hand-worked expected cost
// with the exhaustive checker. A failure here means a fixture is wrong.
func TestAlignmentFixturesAreOptimal(t *testing.T) {
	f, err := LoadAlignment(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Cases) < 40 {
		t.Fatalf("only %d alignment cases", len(f.Cases))
	}
	seen := map[string]bool{}
	for _, c := range f.Cases {
		if seen[c.ID] {
			t.Errorf("duplicate id %s", c.ID)
		}
		seen[c.ID] = true
		net, err := f.Nets[c.Net].Build()
		if err != nil {
			t.Fatalf("%s: %v", c.ID, err)
		}
		got, err := align.ExhaustiveCost(net, c.Trace, 2_000_000)
		if err != nil {
			t.Fatalf("%s: %v", c.ID, err)
		}
		if got != c.Cost {
			t.Errorf("%s: fixture says %d, exhaustive checker says %d (%s)", c.ID, c.Cost, got, c.Why)
		}
	}
}

// TestRediscoveryFixturesAreSound checks that every ground-truth model is
// valid, enumerable within the bound, and that each noise-free log shows
// every directly-follows pair the model allows, so rediscovery is possible.
func TestRediscoveryFixturesAreSound(t *testing.T) {
	f, err := LoadRediscovery(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Cases) < 30 {
		t.Fatalf("only %d rediscovery cases", len(f.Cases))
	}
	for _, c := range f.Cases {
		truth, err := c.GroundTruth()
		if err != nil {
			t.Fatalf("%s: %v", c.ID, err)
		}
		lang, err := ptree.Language(truth, c.MaxLen, c.MaxTraces)
		if err != nil {
			t.Fatalf("%s: %v", c.ID, err)
		}
		if c.Noisy() {
			if c.MinFitness <= 0 || c.MinPrecision <= 0 {
				t.Errorf("%s: noisy case without thresholds", c.ID)
			}
			continue
		}
		want := map[string]bool{}
		for _, tr := range lang {
			for i := 0; i+1 < len(tr); i++ {
				want[tr[i]+">"+tr[i+1]] = true
			}
		}
		log, err := generate.Log(generate.TreeModel{Tree: truth, Options: c.Playout()}, generate.Config{Cases: c.Cases, Seed: c.Seed()})
		if err != nil {
			t.Fatal(err)
		}
		g := dfg.Build(log)
		have := map[string]bool{}
		for _, e := range g.Edges {
			have[g.Nodes[e.From].Activity+">"+g.Nodes[e.To].Activity] = true
		}
		var missing []string
		for k := range want {
			if !have[k] {
				missing = append(missing, k)
			}
		}
		if len(missing) > 0 {
			t.Errorf("%s (%s): log lacks directly-follows pairs %v; raise the case count", c.ID, truth, missing)
		}
	}
}

func TestRunnersReportStubs(t *testing.T) {
	af, _ := LoadAlignment(dir)
	rep := RunAlignment(af)
	if rep.Total != len(af.Cases) {
		t.Fatalf("alignment total %d", rep.Total)
	}
	if rep.Passed == 0 && !strings.Contains(rep.Results[0].Detail, "not implemented") {
		t.Errorf("unexpected detail %q", rep.Results[0].Detail)
	}
}
