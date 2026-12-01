package pnet

import (
	"tracemine/internal/ptree"
	"tracemine/internal/stub"
)

// Soundness is the result of a workflow-net soundness check (SPEC §4.4).
type Soundness struct {
	Sound             bool
	Deadlocks         []Marking
	DeadTransitions   []string
	ImproperFinish    []Marking
	ReachableMarkings int
}

// CheckSoundness explores the reachability graph up to stateLimit markings.
func CheckSoundness(n *Net, stateLimit int) (Soundness, error) {
	_, _ = n, stateLimit
	return Soundness{}, stub.NotImplemented("T-504", "soundness check")
}

// FromTree converts a process tree into a net with the same language
// (SPEC §4.3).
func FromTree(t *ptree.Node) (*Net, error) {
	_ = t
	return nil, stub.NotImplemented("T-501", "process tree to net conversion")
}

// ToTree converts a block-structured net back into a process tree.
func ToTree(n *Net) (*ptree.Node, error) {
	_ = n
	return nil, stub.NotImplemented("T-502", "net to process tree conversion")
}
