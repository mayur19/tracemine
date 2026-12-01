// Package analytics computes performance views over an event log
// (SPEC §7).
package analytics

import (
	"sort"

	"tracemine/internal/eventlog"
	"tracemine/internal/stub"
)

// Summary describes a distribution of durations in milliseconds.
type Summary struct {
	Count  int     `json:"count"`
	MeanMs float64 `json:"meanMs"`
	MinMs  int64   `json:"minMs"`
	P50Ms  int64   `json:"p50Ms"`
	P90Ms  int64   `json:"p90Ms"`
	MaxMs  int64   `json:"maxMs"`
}

// Summarise computes a Summary. Percentiles use the nearest-rank method.
// The input is not modified.
func Summarise(values []int64) Summary {
	if len(values) == 0 {
		return Summary{}
	}
	v := make([]int64, len(values))
	copy(v, values)
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	var sum float64
	for _, x := range v {
		sum += float64(x)
	}
	rank := func(p float64) int64 {
		i := int(p*float64(len(v))+0.999999999) - 1
		if i < 0 {
			i = 0
		}
		return v[i]
	}
	return Summary{Count: len(v), MeanMs: sum / float64(len(v)), MinMs: v[0], P50Ms: rank(0.5), P90Ms: rank(0.9), MaxMs: v[len(v)-1]}
}

// ThroughputTimes returns, per case, the time from first to last event.
func ThroughputTimes(l *eventlog.Log) []int64 {
	out := make([]int64, l.NumCases())
	for c := range out {
		s, e := l.CaseSpan(c)
		if e > s {
			out[c] = l.TimeMs(e-1) - l.TimeMs(s)
		}
	}
	return out
}

// Bottleneck is one ranked slow spot in the process.
type Bottleneck struct {
	From, To string
	Impact   float64 // total excess waiting time attributable, in ms
	Summary  Summary
}

// Bottlenecks ranks transitions and activities by their contribution to
// throughput time (SPEC §7.3).
func Bottlenecks(l *eventlog.Log, top int) ([]Bottleneck, error) {
	_, _ = l, top
	return nil, stub.NotImplemented("T-803", "bottleneck detection")
}

// WaitingTimes splits case time into waiting and service time using
// lifecycle information (SPEC §7.2).
func WaitingTimes(l *eventlog.Log) (map[string]Summary, error) {
	_ = l
	return nil, stub.NotImplemented("T-802", "waiting time analysis")
}

// Handover counts work handed from one resource to the next within cases.
func Handover(l *eventlog.Log) (map[[2]string]int, error) {
	_ = l
	return nil, stub.NotImplemented("T-806", "handover-of-work network")
}
