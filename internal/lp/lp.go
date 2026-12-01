// Package lp is a small linear programming solver used by the alignment
// heuristic (SPEC §5.4). It solves
//
//	minimise c·x  subject to  A x = b,  0 <= x <= upper
package lp

import "tracemine/internal/stub"

// Problem is a linear program in equality form.
type Problem struct {
	C     []float64
	A     [][]float64
	B     []float64
	Upper []float64 // +Inf for unbounded variables
}

// Status reports the outcome of a solve.
type Status int

const (
	Optimal Status = iota
	Infeasible
	Unbounded
)

// Solution is an optimal point and its objective value.
type Solution struct {
	Status Status
	X      []float64
	Value  float64
}

// Solve runs the bounded simplex method.
func Solve(p Problem) (Solution, error) {
	_ = p
	return Solution{}, stub.NotImplemented("T-603", "simplex solver")
}
