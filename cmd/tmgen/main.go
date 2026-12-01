// Command tmgen writes a simulated event log as CSV.
//
//	tmgen -tree "seq(a, xor(b, c), d)" -cases 1000 -seed 7 -out log.csv
//	tmgen -activities 20 -tree-seed 3 -cases 500000 -noise-swap 0.05
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"

	"tracemine/internal/eventlog"
	"tracemine/internal/generate"
	"tracemine/internal/ptree"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "tmgen:", err)
		os.Exit(1)
	}
}

func run() error {
	treeText := flag.String("tree", "", "ground-truth process tree; random when empty")
	acts := flag.Int("activities", 12, "activities in a random tree")
	treeSeed := flag.Int64("tree-seed", 1, "seed for the random tree")
	cases := flag.Int("cases", 1000, "number of cases")
	seed := flag.Int64("seed", 1, "seed for the simulation")
	swap := flag.Float64("noise-swap", 0, "per-case chance of swapping two adjacent events")
	remove := flag.Float64("noise-remove", 0, "per-case chance of dropping an event")
	insert := flag.Float64("noise-insert", 0, "per-case chance of inserting a random event")
	out := flag.String("out", "-", "output file, - for stdout")
	printTree := flag.Bool("print-tree", false, "print the ground-truth tree to stderr")
	flag.Parse()

	var tree *ptree.Node
	var err error
	if *treeText != "" {
		tree, err = ptree.Parse(*treeText)
	} else {
		o := ptree.DefaultRandom
		o.Activities = *acts
		tree, err = ptree.RandomTree(rand.New(rand.NewSource(*treeSeed)), o)
	}
	if err != nil {
		return err
	}
	if *printTree {
		fmt.Fprintln(os.Stderr, tree)
	}
	l, err := generate.Log(generate.TreeModel{Tree: tree}, generate.Config{
		Cases: *cases, Seed: *seed,
		Noise: generate.Noise{Swap: *swap, Remove: *remove, Insert: *insert},
	})
	if err != nil {
		return err
	}
	var w io.Writer = os.Stdout
	if *out != "-" {
		f, err := os.Create(*out)
		if err != nil {
			return err
		}
		defer f.Close()
		w = f
	}
	bw := bufio.NewWriterSize(w, 1<<20)
	if err := eventlog.WriteCSV(bw, l); err != nil {
		return err
	}
	return bw.Flush()
}
