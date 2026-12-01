package suite

import (
	"fmt"

	"tracemine/internal/align"
	"tracemine/internal/discovery"
	"tracemine/internal/generate"
	"tracemine/internal/pnet"
	"tracemine/internal/ptree"
	"tracemine/internal/quality"
)

// Result is the outcome of one fixture.
type Result struct {
	ID     string `json:"id"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail"`
}

// Report collects the results of one suite.
type Report struct {
	Suite   string   `json:"suite"`
	Passed  int      `json:"passed"`
	Total   int      `json:"total"`
	Results []Result `json:"results"`
}

func (r *Report) add(res Result) {
	r.Results = append(r.Results, res)
	r.Total++
	if res.Pass {
		r.Passed++
	}
}

// RunAlignment checks the A* search against every hand-worked cost.
func RunAlignment(f *AlignmentFile) Report {
	rep := Report{Suite: "alignment"}
	nets := map[string]*pnet.Net{}
	for name, spec := range f.Nets {
		n, err := spec.Build()
		if err != nil {
			for _, c := range f.Cases {
				if c.Net == name {
					rep.add(Result{ID: c.ID, Detail: "net does not build: " + err.Error()})
				}
			}
			continue
		}
		nets[name] = n
	}
	for _, c := range f.Cases {
		n, ok := nets[c.Net]
		if !ok {
			continue
		}
		a, err := align.Align(n, c.Trace, align.UnitCosts, align.Options{UseMarkingEquation: true, StateLimit: 1_000_000})
		switch {
		case err != nil:
			rep.add(Result{ID: c.ID, Detail: err.Error()})
		case a.Cost != c.Cost:
			rep.add(Result{ID: c.ID, Detail: fmt.Sprintf("cost %d, optimal is %d", a.Cost, c.Cost)})
		case !movesConsistent(a, c.Trace):
			rep.add(Result{ID: c.ID, Detail: "moves do not project onto the trace"})
		default:
			rep.add(Result{ID: c.ID, Pass: true, Detail: fmt.Sprintf("cost %d", a.Cost)})
		}
	}
	return rep
}

// movesConsistent checks that the log side of the alignment is the trace.
func movesConsistent(a *align.Alignment, trace []string) bool {
	i := 0
	for _, m := range a.Moves {
		if m.Kind == align.Sync || m.Kind == align.LogOnly {
			if i >= len(trace) || trace[i] != m.Activity {
				return false
			}
			i++
		}
	}
	return i == len(trace)
}

// RunRediscovery generates each log, runs discovery and applies the bar.
func RunRediscovery(f *RediscoveryFile) Report {
	rep := Report{Suite: "rediscovery"}
	for _, c := range f.Cases {
		rep.add(runRediscoveryCase(c))
	}
	return rep
}

func runRediscoveryCase(c RediscoveryCase) Result {
	truth, err := c.GroundTruth()
	if err != nil {
		return Result{ID: c.ID, Detail: err.Error()}
	}
	cfg := generate.Config{Cases: c.Cases, Seed: c.Seed()}
	if c.Noise != nil {
		cfg.Noise = *c.Noise
	}
	log, err := generate.Log(generate.TreeModel{Tree: truth, Options: c.Playout()}, cfg)
	if err != nil {
		return Result{ID: c.ID, Detail: err.Error()}
	}
	opts := discovery.InductiveOptions{}
	if c.Noisy() {
		opts.NoiseThreshold = 0.2
	}
	found, err := discovery.Inductive(log, opts)
	if err != nil {
		return Result{ID: c.ID, Detail: err.Error()}
	}
	if !c.Noisy() {
		eq, diff, err := ptree.Equivalent(truth, found, c.MaxLen, c.MaxTraces)
		if err != nil {
			return Result{ID: c.ID, Detail: err.Error()}
		}
		if !eq {
			return Result{ID: c.ID, Detail: fmt.Sprintf("discovered %s, differs: %s", found, diff)}
		}
		return Result{ID: c.ID, Pass: true, Detail: "language-equivalent: " + found.String()}
	}
	net, err := pnet.FromTree(found)
	if err != nil {
		return Result{ID: c.ID, Detail: err.Error()}
	}
	fit, err := quality.Fitness(log, net)
	if err != nil {
		return Result{ID: c.ID, Detail: err.Error()}
	}
	prec, err := quality.Precision(log, net)
	if err != nil {
		return Result{ID: c.ID, Detail: err.Error()}
	}
	detail := fmt.Sprintf("fitness %.3f (min %.2f), precision %.3f (min %.2f)", fit, c.MinFitness, prec, c.MinPrecision)
	return Result{ID: c.ID, Pass: fit >= c.MinFitness && prec >= c.MinPrecision, Detail: detail}
}
