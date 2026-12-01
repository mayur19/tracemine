// Package dfg builds directly-follows graphs with frequency and performance
// annotations (SPEC §6.1).
package dfg

import (
	"sort"

	"tracemine/internal/eventlog"
	"tracemine/internal/stub"
)

// Node is one activity in the graph.
type Node struct {
	Activity   string `json:"activity"`
	Count      int    `json:"count"`
	StartCount int    `json:"start"`
	EndCount   int    `json:"end"`
}

// Edge is a directly-follows relation From -> To between node indices.
type Edge struct {
	From    int   `json:"from"`
	To      int   `json:"to"`
	Count   int   `json:"count"`
	TotalMs int64 `json:"totalMs"`
	MinMs   int64 `json:"minMs"`
	MaxMs   int64 `json:"maxMs"`
}

// MeanMs returns the mean time between the two events.
func (e Edge) MeanMs() float64 {
	if e.Count == 0 {
		return 0
	}
	return float64(e.TotalMs) / float64(e.Count)
}

// Graph is an immutable directly-follows graph. Node indices equal the
// log's activity codes; edges are sorted by (From, To).
type Graph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
	Cases int    `json:"cases"`
}

// Build scans the log once and returns its directly-follows graph.
func Build(l *eventlog.Log) *Graph {
	acts := l.Activities()
	g := &Graph{Nodes: make([]Node, acts.Len()), Cases: l.NumCases()}
	for i := range g.Nodes {
		g.Nodes[i].Activity = acts.Name(uint32(i))
	}
	n := acts.Len()
	index := make(map[int]int)
	for c := 0; c < l.NumCases(); c++ {
		start, end := l.CaseSpan(c)
		if start == end {
			continue
		}
		g.Nodes[l.ActivityCode(start)].StartCount++
		g.Nodes[l.ActivityCode(end-1)].EndCount++
		for e := start; e < end; e++ {
			a := int(l.ActivityCode(e))
			g.Nodes[a].Count++
			if e+1 == end {
				break
			}
			b := int(l.ActivityCode(e + 1))
			d := l.TimeMs(e+1) - l.TimeMs(e)
			key := a*n + b
			i, ok := index[key]
			if !ok {
				i = len(g.Edges)
				index[key] = i
				g.Edges = append(g.Edges, Edge{From: a, To: b, MinMs: d, MaxMs: d})
			}
			ed := &g.Edges[i]
			ed.Count++
			ed.TotalMs += d
			if d < ed.MinMs {
				ed.MinMs = d
			}
			if d > ed.MaxMs {
				ed.MaxMs = d
			}
		}
	}
	sort.Slice(g.Edges, func(i, j int) bool {
		if g.Edges[i].From != g.Edges[j].From {
			return g.Edges[i].From < g.Edges[j].From
		}
		return g.Edges[i].To < g.Edges[j].To
	})
	return g
}

// Prune returns a graph without edges below minCount while keeping every
// node on some path from a start activity to an end activity.
func Prune(g *Graph, minCount int) (*Graph, error) {
	_, _ = g, minCount
	return nil, stub.NotImplemented("T-303", "connectivity-preserving DFG pruning")
}

// Footprint derives the causal, parallel and choice relations.
func Footprint(g *Graph) ([][]byte, error) {
	_ = g
	return nil, stub.NotImplemented("T-304", "footprint matrix")
}
