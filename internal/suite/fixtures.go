// Package suite loads the conformance fixtures under testdata/conformance
// and runs them against the engine (SPEC §10).
package suite

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"

	"tracemine/internal/generate"
	"tracemine/internal/pnet"
	"tracemine/internal/ptree"
)

// AlignmentFile is testdata/conformance/alignment/cases.json.
type AlignmentFile struct {
	Suite string               `json:"suite"`
	Nets  map[string]pnet.Spec `json:"nets"`
	Cases []AlignmentCase      `json:"cases"`
}

// AlignmentCase is one trace with its hand-worked optimal cost.
type AlignmentCase struct {
	ID    string   `json:"id"`
	Net   string   `json:"net"`
	Trace []string `json:"trace"`
	Cost  int      `json:"cost"`
	Why   string   `json:"why"`
}

// RediscoveryFile is testdata/conformance/rediscovery/cases.json.
type RediscoveryFile struct {
	Suite    string            `json:"suite"`
	Defaults RediscoveryCase   `json:"defaults"`
	Cases    []RediscoveryCase `json:"cases"`
}

// RandomSpec asks for a random ground-truth tree.
type RandomSpec struct {
	Seed       int64 `json:"seed"`
	Activities int   `json:"activities"`
}

// RediscoveryCase is one ground-truth model and its bar.
type RediscoveryCase struct {
	ID              string          `json:"id"`
	Tree            string          `json:"tree,omitempty"`
	Random          *RandomSpec     `json:"random,omitempty"`
	Cases           int             `json:"cases,omitempty"`
	MaxLen          int             `json:"max_len,omitempty"`
	MaxTraces       int             `json:"max_traces,omitempty"`
	RedoProbability float64         `json:"redo_probability,omitempty"`
	Noise           *generate.Noise `json:"noise,omitempty"`
	MinFitness      float64         `json:"min_fitness,omitempty"`
	MinPrecision    float64         `json:"min_precision,omitempty"`
}

// Noisy reports whether the case is judged by thresholds, not equivalence.
func (c RediscoveryCase) Noisy() bool { return c.Noise != nil }

// withDefaults fills unset fields from d.
func (c RediscoveryCase) withDefaults(d RediscoveryCase) RediscoveryCase {
	if c.Cases == 0 {
		c.Cases = d.Cases
	}
	if c.MaxLen == 0 {
		c.MaxLen = d.MaxLen
	}
	if c.MaxTraces == 0 {
		c.MaxTraces = d.MaxTraces
	}
	if c.RedoProbability == 0 {
		c.RedoProbability = d.RedoProbability
	}
	return c
}

// GroundTruth builds the case's source tree.
func (c RediscoveryCase) GroundTruth() (*ptree.Node, error) {
	switch {
	case c.Tree != "" && c.Random != nil:
		return nil, fmt.Errorf("%s: give either tree or random, not both", c.ID)
	case c.Tree != "":
		return ptree.Parse(c.Tree)
	case c.Random != nil:
		o := ptree.DefaultRandom
		o.Activities = c.Random.Activities
		return ptree.RandomTree(rand.New(rand.NewSource(c.Random.Seed)), o)
	}
	return nil, fmt.Errorf("%s: no ground-truth model", c.ID)
}

// Seed derives the log seed from the case ID so every case is reproducible.
func (c RediscoveryCase) Seed() int64 {
	var h int64 = 1469598103934665603
	for _, b := range []byte(c.ID) {
		h = (h ^ int64(b)) * 1099511628211
	}
	return h
}

// Playout returns the playout options for the case.
func (c RediscoveryCase) Playout() ptree.PlayoutOptions {
	return ptree.PlayoutOptions{RedoProbability: c.RedoProbability, MaxLoopIterations: 8}
}

// LoadAlignment reads the alignment suite from dir.
func LoadAlignment(dir string) (*AlignmentFile, error) {
	var f AlignmentFile
	if err := readJSON(filepath.Join(dir, "alignment", "cases.json"), &f); err != nil {
		return nil, err
	}
	for _, c := range f.Cases {
		if _, ok := f.Nets[c.Net]; !ok {
			return nil, fmt.Errorf("alignment case %s: unknown net %q", c.ID, c.Net)
		}
	}
	return &f, nil
}

// LoadRediscovery reads the rediscovery suite from dir with defaults applied.
func LoadRediscovery(dir string) (*RediscoveryFile, error) {
	var f RediscoveryFile
	if err := readJSON(filepath.Join(dir, "rediscovery", "cases.json"), &f); err != nil {
		return nil, err
	}
	for i := range f.Cases {
		f.Cases[i] = f.Cases[i].withDefaults(f.Defaults)
	}
	return &f, nil
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading fixtures: %w", err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("parsing %s: %w", path, err)
	}
	return nil
}
