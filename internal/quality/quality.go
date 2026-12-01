// Package quality measures how well a model and a log agree (SPEC §9).
package quality

import (
	"tracemine/internal/eventlog"
	"tracemine/internal/pnet"
	"tracemine/internal/stub"
)

// Replay holds token-replay counters (SPEC §5.2).
type Replay struct {
	Produced, Consumed, Missing, Remaining int
}

// TokenReplay replays every case on the net.
func TokenReplay(l *eventlog.Log, n *pnet.Net) (Replay, error) {
	_, _ = l, n
	return Replay{}, stub.NotImplemented("T-602", "token-based replay")
}

// Fitness is alignment-based log fitness in [0, 1] (SPEC §9.1).
func Fitness(l *eventlog.Log, n *pnet.Net) (float64, error) {
	_, _ = l, n
	return 0, stub.NotImplemented("T-701", "alignment-based fitness")
}

// Precision is escaping-edges precision in [0, 1] (SPEC §9.2).
func Precision(l *eventlog.Log, n *pnet.Net) (float64, error) {
	_, _ = l, n
	return 0, stub.NotImplemented("T-703", "escaping-edges precision")
}

// Generalisation estimates how well the model covers unseen behaviour.
func Generalisation(l *eventlog.Log, n *pnet.Net) (float64, error) {
	_, _ = l, n
	return 0, stub.NotImplemented("T-704", "generalisation")
}

// Simplicity scores model size and structure.
func Simplicity(n *pnet.Net) (float64, error) {
	_ = n
	return 0, stub.NotImplemented("T-705", "simplicity")
}
