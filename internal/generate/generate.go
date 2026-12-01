// Package generate simulates event logs from ground-truth models (SPEC §8).
// The same configuration and seed always produce the same log.
package generate

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"time"

	"tracemine/internal/eventlog"
	"tracemine/internal/pnet"
	"tracemine/internal/ptree"
)

// Model produces one random trace per call.
type Model interface {
	Play(rng *rand.Rand) ([]string, error)
	Alphabet() []string
}

// TreeModel plays out a process tree.
type TreeModel struct {
	Tree    *ptree.Node
	Options ptree.PlayoutOptions
}

// Play implements Model.
func (m TreeModel) Play(rng *rand.Rand) ([]string, error) {
	return ptree.Play(m.Tree, rng, m.Options), nil
}

// Alphabet implements Model.
func (m TreeModel) Alphabet() []string { return m.Tree.Activities() }

// NetModel plays out a place/transition net.
type NetModel struct {
	Net      *pnet.Net
	MaxSteps int
}

// Play implements Model.
func (m NetModel) Play(rng *rand.Rand) ([]string, error) {
	steps := m.MaxSteps
	if steps == 0 {
		steps = 1000
	}
	return m.Net.Play(rng, steps)
}

// Alphabet implements Model.
func (m NetModel) Alphabet() []string { return m.Net.Labels() }

// Noise gives per-case probabilities of one random distortion of each kind.
type Noise struct {
	Swap   float64 `json:"swap"`   // swap two adjacent events
	Remove float64 `json:"remove"` // drop one event
	Insert float64 `json:"insert"` // insert one random activity of the alphabet
}

// Config controls simulation.
type Config struct {
	Cases int
	Seed  int64
	// Start is the arrival time of the first case. Defaults to 2024-01-01 UTC.
	Start time.Time
	// MeanArrival is the mean time between case arrivals (exponential).
	MeanArrival time.Duration
	// DurationSigma is the log-normal spread of activity durations.
	DurationSigma float64
	Noise         Noise
}

func (c Config) withDefaults() Config {
	if c.Start.IsZero() {
		c.Start = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	if c.MeanArrival == 0 {
		c.MeanArrival = 10 * time.Minute
	}
	if c.DurationSigma == 0 {
		c.DurationSigma = 0.5
	}
	return c
}

// MeanDuration is the deterministic mean duration of an activity, between
// 5 and 120 minutes, derived from its label.
func MeanDuration(activity string) time.Duration {
	return time.Duration(5+hash(activity)%116) * time.Minute
}

// PoolSize is the deterministic number of resources (2 to 5) able to
// perform an activity.
func PoolSize(activity string) int { return 2 + int(hash(activity)>>8)%4 }

func hash(s string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(s))
	return h.Sum32()
}

// Log simulates cfg.Cases cases of the model.
func Log(m Model, cfg Config) (*eventlog.Log, error) {
	b, err := build(m, cfg)
	if err != nil {
		return nil, err
	}
	return b.Build(), nil
}

// Traces simulates cases and returns only the activity sequences, which is
// faster when timestamps are not needed.
func Traces(m Model, cfg Config) ([][]string, error) {
	if cfg.Cases < 0 {
		return nil, errors.New("generate: negative case count")
	}
	rng := rand.New(rand.NewSource(cfg.Seed))
	alphabet := m.Alphabet()
	out := make([][]string, cfg.Cases)
	for i := range out {
		tr, err := m.Play(rng)
		if err != nil {
			return nil, fmt.Errorf("generate: case %d: %w", i, err)
		}
		out[i] = distort(tr, alphabet, cfg.Noise, rng)
	}
	return out, nil
}

func build(m Model, cfg Config) (*eventlog.Builder, error) {
	if cfg.Cases < 0 {
		return nil, errors.New("generate: negative case count")
	}
	cfg = cfg.withDefaults()
	rng := rand.New(rand.NewSource(cfg.Seed))
	alphabet := m.Alphabet()
	pools := make(map[string][]string, len(alphabet))
	next := 1
	for _, a := range alphabet {
		n := PoolSize(a)
		pool := make([]string, n)
		for i := range pool {
			pool[i] = fmt.Sprintf("R%03d", next)
			next++
		}
		pools[a] = pool
	}
	b := eventlog.NewBuilder()
	arrival := cfg.Start
	width := len(fmt.Sprint(cfg.Cases))
	for c := 0; c < cfg.Cases; c++ {
		arrival = arrival.Add(time.Duration(rng.ExpFloat64() * float64(cfg.MeanArrival)))
		tr, err := m.Play(rng)
		if err != nil {
			return nil, fmt.Errorf("generate: case %d: %w", c, err)
		}
		tr = distort(tr, alphabet, cfg.Noise, rng)
		id := fmt.Sprintf("case-%0*d", width, c+1)
		t := arrival
		for _, a := range tr {
			mean := float64(MeanDuration(a))
			z := rng.NormFloat64()
			d := mean * math.Exp(cfg.DurationSigma*z-cfg.DurationSigma*cfg.DurationSigma/2)
			t = t.Add(time.Duration(d))
			pool := pools[a]
			res := ""
			if len(pool) > 0 {
				res = pool[rng.Intn(len(pool))]
			}
			b.Add(eventlog.Event{Case: id, Activity: a, Resource: res, Time: t})
		}
	}
	return b, nil
}

// distort applies each kind of noise at most once, returning a new slice.
func distort(tr, alphabet []string, n Noise, rng *rand.Rand) []string {
	out := make([]string, len(tr))
	copy(out, tr)
	if len(out) >= 2 && rng.Float64() < n.Swap {
		i := rng.Intn(len(out) - 1)
		out[i], out[i+1] = out[i+1], out[i]
	}
	if len(out) >= 1 && rng.Float64() < n.Remove {
		i := rng.Intn(len(out))
		out = append(out[:i], out[i+1:]...)
	}
	if len(alphabet) > 0 && rng.Float64() < n.Insert {
		i := rng.Intn(len(out) + 1)
		a := alphabet[rng.Intn(len(alphabet))]
		out = append(out[:i], append([]string{a}, out[i:]...)...)
	}
	return out
}
