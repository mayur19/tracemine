// Package pnet implements labelled place/transition nets with an initial
// and a final marking (SPEC §4). Transitions are either labelled with an
// activity or silent. Nets are immutable once built; firing returns a new
// marking.
package pnet

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"
)

// Transition is one net transition. In and Out list place indices; a place
// listed twice means an arc of weight two.
type Transition struct {
	ID     string
	Label  string // empty when Silent
	Silent bool
	In     []int
	Out    []int
}

// Net is a labelled place/transition net with initial and final marking.
type Net struct {
	Places      []string
	Transitions []Transition
	Initial     Marking
	Final       Marking
}

// Marking holds a token count per place.
type Marking []int

// Key returns a compact string usable as a map key.
func (m Marking) Key() string {
	var b strings.Builder
	for i, v := range m {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(v))
	}
	return b.String()
}

// Equal reports whether two markings are identical.
func (m Marking) Equal(o Marking) bool {
	if len(m) != len(o) {
		return false
	}
	for i := range m {
		if m[i] != o[i] {
			return false
		}
	}
	return true
}

// Enabled reports whether transition t can fire in marking m.
func (n *Net) Enabled(m Marking, t int) bool {
	need := map[int]int{}
	for _, p := range n.Transitions[t].In {
		need[p]++
	}
	for p, k := range need {
		if m[p] < k {
			return false
		}
	}
	return true
}

// EnabledSet lists all transitions enabled in m, in index order.
func (n *Net) EnabledSet(m Marking) []int {
	var out []int
	for t := range n.Transitions {
		if n.Enabled(m, t) {
			out = append(out, t)
		}
	}
	return out
}

// Fire returns the marking after firing t. It does not check enabling.
func (n *Net) Fire(m Marking, t int) Marking {
	next := make(Marking, len(m))
	copy(next, m)
	for _, p := range n.Transitions[t].In {
		next[p]--
	}
	for _, p := range n.Transitions[t].Out {
		next[p]++
	}
	return next
}

// Labels returns the distinct visible labels in sorted order.
func (n *Net) Labels() []string {
	set := map[string]struct{}{}
	for _, t := range n.Transitions {
		if !t.Silent {
			set[t.Label] = struct{}{}
		}
	}
	out := make([]string, 0, len(set))
	for l := range set {
		out = append(out, l)
	}
	sort.Strings(out)
	return out
}

// Play fires random enabled transitions from the initial marking until the
// final marking is reached and returns the visible labels. It reports an
// error on deadlock or when maxSteps transitions fire without finishing.
func (n *Net) Play(rng *rand.Rand, maxSteps int) ([]string, error) {
	m := n.Initial
	var trace []string
	for step := 0; step < maxSteps; step++ {
		if m.Equal(n.Final) {
			return trace, nil
		}
		en := n.EnabledSet(m)
		if len(en) == 0 {
			return nil, fmt.Errorf("deadlock in marking [%s] after %d steps", m.Key(), step)
		}
		t := en[rng.Intn(len(en))]
		if !n.Transitions[t].Silent {
			trace = append(trace, n.Transitions[t].Label)
		}
		m = n.Fire(m, t)
	}
	if m.Equal(n.Final) {
		return trace, nil
	}
	return nil, fmt.Errorf("no final marking within %d steps", maxSteps)
}
