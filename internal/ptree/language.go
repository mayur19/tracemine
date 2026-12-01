package ptree

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// ErrLanguageTooLarge is returned when enumeration exceeds its trace limit.
var ErrLanguageTooLarge = errors.New("language enumeration exceeded trace limit")

// sep joins labels into set keys; labels never contain NUL.
const sep = "\x00"

type traceSet map[string][]string

func (s traceSet) add(t []string) bool {
	k := strings.Join(t, sep)
	if _, ok := s[k]; ok {
		return false
	}
	s[k] = t
	return true
}

// Language enumerates every trace of the tree with at most maxLen visible
// events (SPEC §3.3). Traces are returned sorted. It fails with
// ErrLanguageTooLarge if more than maxTraces traces are produced at any
// intermediate step.
func Language(n *Node, maxLen, maxTraces int) ([][]string, error) {
	set, err := lang(n, maxLen, maxTraces)
	if err != nil {
		return nil, err
	}
	out := make([][]string, 0, len(set))
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		out = append(out, set[k])
	}
	return out, nil
}

func lang(n *Node, maxLen, limit int) (traceSet, error) {
	check := func(s traceSet) error {
		if len(s) > limit {
			return ErrLanguageTooLarge
		}
		return nil
	}
	switch n.Op {
	case Tau:
		return traceSet{"": {}}, nil
	case Activity:
		if maxLen < 1 {
			return traceSet{}, nil
		}
		return traceSet{n.Label: {n.Label}}, nil
	case Xor:
		out := traceSet{}
		for _, c := range n.Children {
			s, err := lang(c, maxLen, limit)
			if err != nil {
				return nil, err
			}
			for _, t := range s {
				out.add(t)
			}
			if err := check(out); err != nil {
				return nil, err
			}
		}
		return out, nil
	case Seq, And:
		acc := traceSet{"": {}}
		for _, c := range n.Children {
			s, err := lang(c, maxLen, limit)
			if err != nil {
				return nil, err
			}
			next := traceSet{}
			for _, x := range acc {
				for _, y := range s {
					if len(x)+len(y) > maxLen {
						continue
					}
					if n.Op == Seq {
						next.add(concat(x, y))
					} else {
						shuffle(x, y, nil, next)
					}
				}
				if err := check(next); err != nil {
					return nil, err
				}
			}
			acc = next
		}
		return acc, nil
	case Loop:
		do, err := lang(n.Children[0], maxLen, limit)
		if err != nil {
			return nil, err
		}
		redo, err := lang(n.Children[1], maxLen, limit)
		if err != nil {
			return nil, err
		}
		out := traceSet{}
		var frontier [][]string
		for _, t := range do {
			if out.add(t) {
				frontier = append(frontier, t)
			}
		}
		for len(frontier) > 0 {
			var next [][]string
			for _, f := range frontier {
				for _, r := range redo {
					for _, d := range do {
						if len(f)+len(r)+len(d) > maxLen {
							continue
						}
						t := concat(concat(f, r), d)
						if out.add(t) {
							next = append(next, t)
						}
					}
				}
				if err := check(out); err != nil {
					return nil, err
				}
			}
			frontier = next
		}
		return out, nil
	}
	return nil, fmt.Errorf("unknown operator %d", n.Op)
}

func concat(a, b []string) []string {
	out := make([]string, 0, len(a)+len(b))
	return append(append(out, a...), b...)
}

// shuffle adds every interleaving of a and b (prefixed by pre) to out.
func shuffle(a, b, pre []string, out traceSet) {
	if len(a) == 0 || len(b) == 0 {
		out.add(concat(concat(pre, a), b))
		return
	}
	shuffle(a[1:], b, append(pre[:len(pre):len(pre)], a[0]), out)
	shuffle(a, b[1:], append(pre[:len(pre):len(pre)], b[0]), out)
}

// Equivalent reports whether two trees have the same language up to maxLen
// visible events. When they differ, diff names one trace that only one of
// them accepts.
func Equivalent(a, b *Node, maxLen, maxTraces int) (equal bool, diff string, err error) {
	la, err := lang(a, maxLen, maxTraces)
	if err != nil {
		return false, "", err
	}
	lb, err := lang(b, maxLen, maxTraces)
	if err != nil {
		return false, "", err
	}
	for k, t := range la {
		if _, ok := lb[k]; !ok {
			return false, fmt.Sprintf("<%s> only in first", strings.Join(t, ",")), nil
		}
	}
	for k, t := range lb {
		if _, ok := la[k]; !ok {
			return false, fmt.Sprintf("<%s> only in second", strings.Join(t, ",")), nil
		}
	}
	return true, "", nil
}
