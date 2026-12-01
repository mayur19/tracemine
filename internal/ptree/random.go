package ptree

import (
	"fmt"
	"math/rand"
)

// RandomOptions controls RandomTree (SPEC §3.5).
type RandomOptions struct {
	Activities int     // number of distinct activity leaves, at least 1
	SeqWeight  float64 // relative operator weights
	XorWeight  float64
	AndWeight  float64
	LoopWeight float64
	SkipChance float64 // chance a leaf becomes xor(leaf, tau)
}

// DefaultRandom is a balanced operator mix.
var DefaultRandom = RandomOptions{SeqWeight: 0.4, XorWeight: 0.25, AndWeight: 0.2, LoopWeight: 0.15, SkipChance: 0.05}

// RandomTree builds a random tree with distinct activity labels a, b, ...
// The same rng state always yields the same tree.
func RandomTree(rng *rand.Rand, o RandomOptions) (*Node, error) {
	if o.Activities < 1 {
		return nil, fmt.Errorf("random tree needs at least one activity")
	}
	if o.SeqWeight+o.XorWeight+o.AndWeight+o.LoopWeight <= 0 {
		w := DefaultRandom
		w.Activities, w.SkipChance = o.Activities, o.SkipChance
		o = w
	}
	labels := make([]string, o.Activities)
	for i := range labels {
		labels[i] = Label(i)
	}
	return build(rng, labels, o, Seq), nil
}

// Label returns the i-th generated activity label: a..z, then a1..z1, ...
func Label(i int) string {
	l := string(rune('a' + i%26))
	if i >= 26 {
		l += fmt.Sprint(i / 26)
	}
	return l
}

// build keeps generated trees inside the class that inductive discovery
// can rediscover exactly: optional leaves (xor with tau) only appear inside
// sequences, and a loop is never a direct child of another loop.
func build(rng *rand.Rand, labels []string, o RandomOptions, parent Op) *Node {
	if len(labels) == 1 {
		leaf := Act(labels[0])
		if parent == Seq && rng.Float64() < o.SkipChance {
			return MustOp(Xor, leaf, Silent())
		}
		return leaf
	}
	total := o.SeqWeight + o.XorWeight + o.AndWeight + o.LoopWeight
	r := rng.Float64() * total
	var op Op
	switch {
	case r < o.SeqWeight:
		op = Seq
	case r < o.SeqWeight+o.XorWeight:
		op = Xor
	case r < o.SeqWeight+o.XorWeight+o.AndWeight:
		op = And
	default:
		op = Loop
	}
	if op == Loop && parent == Loop {
		op = Seq
	}
	k := 2
	if op != Loop && len(labels) >= 3 && rng.Float64() < 0.3 {
		k = 3
	}
	cuts := splitPoints(rng, len(labels), k)
	kids := make([]*Node, 0, k)
	prev := 0
	for _, c := range append(cuts, len(labels)) {
		kids = append(kids, build(rng, labels[prev:c], o, op))
		prev = c
	}
	return MustOp(op, kids...)
}

// splitPoints picks k-1 distinct sorted cut positions in (0, n).
func splitPoints(rng *rand.Rand, n, k int) []int {
	perm := rng.Perm(n - 1)[:k-1]
	cuts := make([]int, k-1)
	for i, p := range perm {
		cuts[i] = p + 1
	}
	for i := 1; i < len(cuts); i++ {
		for j := i; j > 0 && cuts[j] < cuts[j-1]; j-- {
			cuts[j], cuts[j-1] = cuts[j-1], cuts[j]
		}
	}
	return cuts
}
