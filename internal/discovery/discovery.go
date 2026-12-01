// Package discovery turns event logs into process models (SPEC §6).
package discovery

import (
	"tracemine/internal/eventlog"
	"tracemine/internal/pnet"
	"tracemine/internal/ptree"
	"tracemine/internal/stub"
)

// InductiveOptions configures the inductive family (SPEC §6.3 to §6.5).
type InductiveOptions struct {
	// NoiseThreshold enables infrequent-behaviour filtering when above zero.
	NoiseThreshold float64
	// DirectlyFollowsOnly works on the directly-follows graph alone, which
	// scales to very large logs at the cost of some guarantees.
	DirectlyFollowsOnly bool
}

// Inductive discovers a process tree by recursively finding cuts in the
// directly-follows graph and splitting the log.
func Inductive(l *eventlog.Log, o InductiveOptions) (*ptree.Node, error) {
	_ = l
	switch {
	case o.DirectlyFollowsOnly:
		return nil, stub.NotImplemented("T-408", "directly-follows based inductive discovery")
	case o.NoiseThreshold > 0:
		return nil, stub.NotImplemented("T-406", "infrequent-behaviour inductive discovery")
	default:
		return nil, stub.NotImplemented("T-401", "inductive discovery")
	}
}

// Footprint discovers a net from causal and parallel relations, the
// classic baseline (SPEC §6.2).
func Footprint(l *eventlog.Log) (*pnet.Net, error) {
	_ = l
	return nil, stub.NotImplemented("T-305", "footprint-based discovery")
}

// HeuristicOptions configures the frequency-heuristic miner (SPEC §6.6).
type HeuristicOptions struct {
	DependencyThreshold float64
	AndThreshold        float64
	LoopThreshold       float64
}

// Heuristic discovers a net from dependency measures.
func Heuristic(l *eventlog.Log, o HeuristicOptions) (*pnet.Net, error) {
	_, _ = l, o
	return nil, stub.NotImplemented("T-411", "frequency-heuristic discovery")
}
