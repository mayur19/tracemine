package ptree

import "tracemine/internal/stub"

// Canonical returns the reduced canonical form of a tree (SPEC §3.6):
// flattened nested operators of the same kind, sorted children of xor and
// and, removed redundant tau children, and normalised loops. Two trees with
// the same canonical form have the same language.
func Canonical(n *Node) (*Node, error) {
	_ = n
	return nil, stub.NotImplemented("T-405", "process tree canonicalisation")
}
