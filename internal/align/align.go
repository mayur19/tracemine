// Package align computes optimal alignments between traces and nets
// (SPEC §5): A* search over the synchronous product of a trace net and the
// model net.
package align

import (
	"tracemine/internal/pnet"
	"tracemine/internal/stub"
)

// MoveKind classifies one alignment step.
type MoveKind int

const (
	Sync      MoveKind = iota // log and model agree
	LogOnly                   // event in the log, no model step
	ModelOnly                 // visible model step, no log event
	ModelTau                  // silent model step
)

// Move is one step of an alignment.
type Move struct {
	Kind       MoveKind
	Activity   string // log activity or transition label
	Transition string // model transition ID, empty for LogOnly
}

// Costs is the standard cost function: synchronous and silent moves are
// free, log-only and visible model-only moves cost one unit each.
type Costs struct {
	LogMove   int
	ModelMove int
}

// UnitCosts is the default cost function.
var UnitCosts = Costs{LogMove: 1, ModelMove: 1}

// Alignment is an optimal alignment and its cost.
type Alignment struct {
	Moves           []Move
	Cost            int
	QueuedStates    int
	VisitedStates   int
	HeuristicSolves int
}

// Options tunes the search.
type Options struct {
	// UseMarkingEquation enables the LP-based heuristic (T-604).
	UseMarkingEquation bool
	// StateLimit aborts the search after this many visited states.
	StateLimit int
}

// Align returns an optimal alignment of trace against net.
func Align(net *pnet.Net, trace []string, c Costs, o Options) (*Alignment, error) {
	_, _, _, _ = net, trace, c, o
	return nil, stub.NotImplemented("T-605", "A* alignment search")
}
