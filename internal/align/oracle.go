package align

import (
	"errors"
	"fmt"
	"strings"

	"tracemine/internal/pnet"
)

// ErrOracleLimit is returned when exhaustive enumeration exceeds its limit.
var ErrOracleLimit = errors.New("exhaustive checker exceeded state limit")

// ExhaustiveCost computes the optimal unit-cost alignment cost by brute
// force, independently of the A* implementation (SPEC §5.6). It is only
// meant for small nets and traces.
//
// With unit costs, aligning trace s with a visible model run g costs
// |s| + |g| - 2*LCS(s, g). Let k be the fewest visible steps of any
// complete run. Aligning with that run costs at most |s| + k, while any run
// with more than 2|s| + k visible steps costs more than that, so only runs
// of at most 2|s| + k visible steps need to be enumerated.
func ExhaustiveCost(net *pnet.Net, trace []string, stateLimit int) (int, error) {
	k, err := shortestVisibleRun(net, stateLimit)
	if err != nil {
		return 0, err
	}
	bound := 2*len(trace) + k
	best := len(trace) + k
	seen := map[string]struct{}{}
	states := 0
	var dfs func(m pnet.Marking, run []string) error
	dfs = func(m pnet.Marking, run []string) error {
		key := m.Key() + "|" + strings.Join(run, "\x00")
		if _, ok := seen[key]; ok {
			return nil
		}
		seen[key] = struct{}{}
		states++
		if states > stateLimit {
			return ErrOracleLimit
		}
		if m.Equal(net.Final) {
			if c := len(trace) + len(run) - 2*lcs(trace, run); c < best {
				best = c
			}
		}
		for _, t := range net.EnabledSet(m) {
			tr := net.Transitions[t]
			next := net.Fire(m, t)
			if tr.Silent {
				if err := dfs(next, run); err != nil {
					return err
				}
				continue
			}
			if len(run) == bound {
				continue
			}
			if err := dfs(next, append(run[:len(run):len(run)], tr.Label)); err != nil {
				return err
			}
		}
		return nil
	}
	if err := dfs(net.Initial, nil); err != nil {
		return 0, err
	}
	return best, nil
}

// shortestVisibleRun finds the fewest visible steps of any run from the
// initial to the final marking, using 0-1 breadth-first search.
func shortestVisibleRun(net *pnet.Net, stateLimit int) (int, error) {
	dist := map[string]int{net.Initial.Key(): 0}
	type item struct {
		m pnet.Marking
		d int
	}
	deque := []item{{net.Initial, 0}}
	for len(deque) > 0 {
		cur := deque[0]
		deque = deque[1:]
		if cur.d > dist[cur.m.Key()] {
			continue
		}
		if cur.m.Equal(net.Final) {
			return cur.d, nil
		}
		for _, t := range net.EnabledSet(cur.m) {
			next := net.Fire(cur.m, t)
			w := 1
			if net.Transitions[t].Silent {
				w = 0
			}
			key := next.Key()
			if d, ok := dist[key]; ok && d <= cur.d+w {
				continue
			}
			dist[key] = cur.d + w
			if len(dist) > stateLimit {
				return 0, ErrOracleLimit
			}
			if w == 0 {
				deque = append([]item{{next, cur.d}}, deque...)
			} else {
				deque = append(deque, item{next, cur.d + 1})
			}
		}
	}
	return 0, fmt.Errorf("final marking is not reachable")
}

// lcs returns the length of the longest common subsequence.
func lcs(a, b []string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			switch {
			case a[i-1] == b[j-1]:
				cur[j] = prev[j-1] + 1
			case prev[j] >= cur[j-1]:
				cur[j] = prev[j]
			default:
				cur[j] = cur[j-1]
			}
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}
