// Command tmbench measures analytics and alignment against the performance
// budgets in SPEC §12. It generates a log of the requested size first;
// generation time is reported but not budgeted.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"time"

	"tracemine/internal/align"
	"tracemine/internal/analytics"
	"tracemine/internal/dfg"
	"tracemine/internal/eventlog"
	"tracemine/internal/generate"
	"tracemine/internal/pnet"
	"tracemine/internal/ptree"
)

// Budgets for a 5,000,000-event log on four cores (SPEC §12.1). They scale
// linearly with the event count.
var budgets = []struct {
	name  string
	limit time.Duration
}{
	{"dfg", 60 * time.Millisecond},
	{"variants", 150 * time.Millisecond},
	{"throughput", 25 * time.Millisecond},
	{"bottlenecks", 250 * time.Millisecond},
}

// AlignmentTarget is the minimum variant alignments per second (SPEC §12.2).
const AlignmentTarget = 2000

type result struct {
	Name     string  `json:"name"`
	Ms       float64 `json:"ms"`
	BudgetMs float64 `json:"budgetMs,omitempty"`
	Pass     bool    `json:"pass"`
	Note     string  `json:"note,omitempty"`
}

func main() {
	events := flag.Int("events", 5_000_000, "approximate number of events to generate")
	asJSON := flag.Bool("json", false, "print JSON")
	strict := flag.Bool("strict", false, "exit 1 when a budget is missed")
	flag.Parse()

	o := ptree.DefaultRandom
	o.Activities = 24
	tree, err := ptree.RandomTree(rand.New(rand.NewSource(2024)), o)
	if err != nil {
		fatal(err)
	}
	model := generate.TreeModel{Tree: tree}
	sample, err := generate.Traces(model, generate.Config{Cases: 2000, Seed: 1})
	if err != nil {
		fatal(err)
	}
	total := 0
	for _, s := range sample {
		total += len(s)
	}
	cases := *events * len(sample) / max(total, 1)

	start := time.Now()
	l, err := generate.Log(model, generate.Config{Cases: cases, Seed: 7})
	if err != nil {
		fatal(err)
	}
	genTime := time.Since(start)
	scale := float64(l.NumEvents()) / 5_000_000

	measure := map[string]func() error{
		"dfg":         func() error { dfg.Build(l); return nil },
		"variants":    func() error { eventlog.Variants(l); return nil },
		"throughput":  func() error { analytics.Summarise(analytics.ThroughputTimes(l)); return nil },
		"bottlenecks": func() error { _, err := analytics.Bottlenecks(l, 10); return err },
	}
	var results []result
	missed := false
	for _, b := range budgets {
		limit := time.Duration(float64(b.limit) * scale)
		t0 := time.Now()
		err := measure[b.name]()
		d := time.Since(t0)
		r := result{Name: b.name, Ms: ms(d), BudgetMs: ms(limit), Pass: err == nil && d <= limit}
		if err != nil {
			r.Note = err.Error()
		}
		missed = missed || !r.Pass
		results = append(results, r)
	}
	results = append(results, alignmentThroughput())
	missed = missed || !results[len(results)-1].Pass

	if *asJSON {
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"events": l.NumEvents(), "cases": l.NumCases(), "cpus": runtime.NumCPU(), "generateMs": ms(genTime), "results": results})
	} else {
		fmt.Printf("log: %d events, %d cases, generated in %v on %d CPUs\n", l.NumEvents(), l.NumCases(), genTime.Round(time.Millisecond), runtime.NumCPU())
		for _, r := range results {
			mark := "FAIL"
			if r.Pass {
				mark = "pass"
			}
			fmt.Printf("  %s %-12s %9.1f ms  budget %9.1f ms  %s\n", mark, r.Name, r.Ms, r.BudgetMs, r.Note)
		}
	}
	if *strict && missed {
		os.Exit(1)
	}
}

// alignmentThroughput aligns noisy variants of a medium model.
func alignmentThroughput() result {
	net := pnet.Spec{Transitions: []string{
		"t1 a: p0 -> p1, p2", "t2 b: p1 -> p3", "t3 c: p1 -> p3", "t4 d: p2 -> p4",
		"t5 e: p3, p4 -> p5", "t6 f: p5 -> p0b", "t7 tau: p5 -> p6", "t8 g: p0b -> p1, p2", "t9 h: p6 -> p7",
	}, Initial: []string{"p0"}, Final: []string{"p7"}}.MustBuild()
	traces, err := generate.Traces(generate.NetModel{Net: net}, generate.Config{Cases: 2000, Seed: 3, Noise: generate.Noise{Swap: 0.3, Remove: 0.3, Insert: 0.3}})
	if err != nil {
		return result{Name: "alignment", Note: err.Error()}
	}
	t0 := time.Now()
	for _, tr := range traces {
		if _, err := align.Align(net, tr, align.UnitCosts, align.Options{UseMarkingEquation: true}); err != nil {
			return result{Name: "alignment", Note: err.Error()}
		}
	}
	d := time.Since(t0)
	rate := float64(len(traces)) / d.Seconds()
	return result{Name: "alignment", Ms: ms(d), Pass: rate >= AlignmentTarget, Note: fmt.Sprintf("%.0f alignments/s, target %d", rate, AlignmentTarget)}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "tmbench:", err)
	os.Exit(2)
}
