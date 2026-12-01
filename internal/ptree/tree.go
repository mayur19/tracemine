// Package ptree implements block-structured process trees (SPEC §3): leaves
// are activities or the silent step tau, inner nodes are sequence (seq),
// exclusive choice (xor), concurrency (and) and structured loop (loop).
//
// Trees are immutable after construction; every operation returns new nodes.
package ptree

import (
	"fmt"
	"sort"
	"strings"
)

// Op is the node operator.
type Op int

const (
	Activity Op = iota
	Tau
	Seq
	Xor
	And
	Loop
)

var opNames = map[Op]string{Seq: "seq", Xor: "xor", And: "and", Loop: "loop"}

// Node is one process tree node. Construct nodes with the helpers below
// or with Parse; do not modify a node after it has been shared.
type Node struct {
	Op       Op
	Label    string  // only for Activity
	Children []*Node // only for operators
}

// Act returns an activity leaf.
func Act(label string) *Node { return &Node{Op: Activity, Label: label} }

// Silent returns a tau leaf.
func Silent() *Node { return &Node{Op: Tau} }

// NewOp returns an operator node. Loop takes exactly two children: the do
// part and the redo part. Other operators take at least two children.
func NewOp(op Op, children ...*Node) (*Node, error) {
	switch op {
	case Seq, Xor, And:
		if len(children) < 2 {
			return nil, fmt.Errorf("%s needs at least two children, got %d", opNames[op], len(children))
		}
	case Loop:
		if len(children) != 2 {
			return nil, fmt.Errorf("loop needs exactly two children (do, redo), got %d", len(children))
		}
	default:
		return nil, fmt.Errorf("operator %d is not an inner node operator", op)
	}
	cp := make([]*Node, len(children))
	copy(cp, children)
	return &Node{Op: op, Children: cp}, nil
}

// MustOp is NewOp that panics on error; for tests and fixed fixtures.
func MustOp(op Op, children ...*Node) *Node {
	n, err := NewOp(op, children...)
	if err != nil {
		panic(err)
	}
	return n
}

// String prints the tree in the notation accepted by Parse.
func (n *Node) String() string {
	var b strings.Builder
	n.write(&b)
	return b.String()
}

func (n *Node) write(b *strings.Builder) {
	switch n.Op {
	case Activity:
		b.WriteString(quoteLabel(n.Label))
	case Tau:
		b.WriteString("tau")
	default:
		b.WriteString(opNames[n.Op])
		b.WriteByte('(')
		for i, c := range n.Children {
			if i > 0 {
				b.WriteString(", ")
			}
			c.write(b)
		}
		b.WriteByte(')')
	}
}

// Activities returns the distinct activity labels in sorted order.
func (n *Node) Activities() []string {
	set := map[string]struct{}{}
	var walk func(*Node)
	walk = func(x *Node) {
		if x.Op == Activity {
			set[x.Label] = struct{}{}
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(n)
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Size counts all nodes in the tree.
func (n *Node) Size() int {
	s := 1
	for _, c := range n.Children {
		s += c.Size()
	}
	return s
}

// quoteLabel quotes labels that are reserved words or contain characters
// outside the bare label alphabet.
func quoteLabel(l string) string {
	switch l {
	case "tau", "seq", "xor", "and", "loop":
		return `"` + l + `"`
	}
	for i := 0; i < len(l); i++ {
		if !isLabelByte(l[i]) {
			return `"` + l + `"`
		}
	}
	return l
}
