package pnet

import (
	"fmt"
	"strings"
)

// Spec is the compact, serialisable description of a net used by fixtures:
//
//	{"transitions": ["t1 a: p0 -> p1", "t2 tau: p1 -> p2, p3"],
//	 "initial": ["p0"], "final": ["p2", "p3"]}
//
// Each transition line is "<id> <label>: <inputs> -> <outputs>" with places
// separated by commas. The label tau marks a silent transition. A place
// repeated in a list is an arc of weight two. Places are created in order
// of first mention, transitions first, then initial and final markings.
type Spec struct {
	Transitions []string `json:"transitions"`
	Initial     []string `json:"initial"`
	Final       []string `json:"final"`
}

// Build parses a Spec into a Net.
func (s Spec) Build() (*Net, error) {
	n := &Net{}
	index := map[string]int{}
	place := func(name string) (int, error) {
		name = strings.TrimSpace(name)
		if name == "" {
			return 0, fmt.Errorf("empty place name")
		}
		if i, ok := index[name]; ok {
			return i, nil
		}
		index[name] = len(n.Places)
		n.Places = append(n.Places, name)
		return index[name], nil
	}
	places := func(list string) ([]int, error) {
		list = strings.TrimSpace(list)
		if list == "" {
			return nil, nil
		}
		var out []int
		for _, p := range strings.Split(list, ",") {
			i, err := place(p)
			if err != nil {
				return nil, err
			}
			out = append(out, i)
		}
		return out, nil
	}
	ids := map[string]bool{}
	for _, line := range s.Transitions {
		head, arcs, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("transition %q: missing ':'", line)
		}
		fields := strings.Fields(head)
		if len(fields) != 2 {
			return nil, fmt.Errorf("transition %q: want '<id> <label>'", line)
		}
		in, out, ok := strings.Cut(arcs, "->")
		if !ok {
			return nil, fmt.Errorf("transition %q: missing '->'", line)
		}
		if ids[fields[0]] {
			return nil, fmt.Errorf("duplicate transition id %q", fields[0])
		}
		ids[fields[0]] = true
		t := Transition{ID: fields[0], Label: fields[1]}
		if t.Label == "tau" {
			t.Label, t.Silent = "", true
		}
		var err error
		if t.In, err = places(in); err != nil {
			return nil, fmt.Errorf("transition %q: %w", line, err)
		}
		if t.Out, err = places(out); err != nil {
			return nil, fmt.Errorf("transition %q: %w", line, err)
		}
		if len(t.In) == 0 {
			return nil, fmt.Errorf("transition %q: no input places", line)
		}
		n.Transitions = append(n.Transitions, t)
	}
	// Places named only in a marking are isolated places; create them so
	// that markings never refer to unknown places.
	for _, list := range [][]string{s.Initial, s.Final} {
		for _, p := range list {
			if _, err := place(p); err != nil {
				return nil, err
			}
		}
	}
	mark := func(list []string, what string) (Marking, error) {
		m := make(Marking, len(n.Places))
		for _, p := range list {
			i, ok := index[strings.TrimSpace(p)]
			if !ok {
				return nil, fmt.Errorf("%s marking names unknown place %q", what, p)
			}
			m[i]++
		}
		return m, nil
	}
	var err error
	if n.Initial, err = mark(s.Initial, "initial"); err != nil {
		return nil, err
	}
	if n.Final, err = mark(s.Final, "final"); err != nil {
		return nil, err
	}
	return n, nil
}

// MustBuild is Build that panics; for tests.
func (s Spec) MustBuild() *Net {
	n, err := s.Build()
	if err != nil {
		panic(err)
	}
	return n
}
