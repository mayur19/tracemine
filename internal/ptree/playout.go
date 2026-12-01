package ptree

import "math/rand"

// PlayoutOptions tunes random execution of a tree (SPEC §3.4).
type PlayoutOptions struct {
	// RedoProbability is the chance of taking another loop iteration.
	RedoProbability float64
	// MaxLoopIterations caps redo iterations per loop execution.
	MaxLoopIterations int
}

// DefaultPlayout is used when options are zero.
var DefaultPlayout = PlayoutOptions{RedoProbability: 0.3, MaxLoopIterations: 8}

// Play returns one random trace of the tree. Exclusive choices are uniform.
// Concurrent branches are executed independently and merged by a uniformly
// random interleaving.
func Play(n *Node, rng *rand.Rand, opts PlayoutOptions) []string {
	if opts.MaxLoopIterations == 0 {
		opts = DefaultPlayout
	}
	return play(n, rng, opts)
}

func play(n *Node, rng *rand.Rand, o PlayoutOptions) []string {
	switch n.Op {
	case Activity:
		return []string{n.Label}
	case Tau:
		return nil
	case Seq:
		var out []string
		for _, c := range n.Children {
			out = append(out, play(c, rng, o)...)
		}
		return out
	case Xor:
		return play(n.Children[rng.Intn(len(n.Children))], rng, o)
	case And:
		parts := make([][]string, len(n.Children))
		total := 0
		for i, c := range n.Children {
			parts[i] = play(c, rng, o)
			total += len(parts[i])
		}
		return interleave(parts, total, rng)
	case Loop:
		out := play(n.Children[0], rng, o)
		for i := 0; i < o.MaxLoopIterations && rng.Float64() < o.RedoProbability; i++ {
			out = append(out, play(n.Children[1], rng, o)...)
			out = append(out, play(n.Children[0], rng, o)...)
		}
		return out
	}
	return nil
}

// interleave merges sequences by picking the next sequence with probability
// proportional to its remaining length, which yields a uniform random
// interleaving.
func interleave(parts [][]string, total int, rng *rand.Rand) []string {
	out := make([]string, 0, total)
	idx := make([]int, len(parts))
	for remaining := total; remaining > 0; remaining-- {
		r := rng.Intn(remaining)
		for i, p := range parts {
			left := len(p) - idx[i]
			if r < left {
				out = append(out, p[idx[i]])
				idx[i]++
				break
			}
			r -= left
		}
	}
	return out
}
