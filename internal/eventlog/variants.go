package eventlog

import (
	"sort"
	"strings"
)

// Variant is a distinct activity sequence and the cases that follow it.
type Variant struct {
	Activities []string
	Cases      []int // case indices in log order
}

// Count reports how many cases follow the variant.
func (v Variant) Count() int { return len(v.Cases) }

// Variants groups cases by activity sequence (SPEC §7.1). Variants are
// ordered by descending case count, then by sequence text.
func Variants(l *Log) []Variant {
	index := make(map[string]int)
	var out []Variant
	var key strings.Builder
	for c := 0; c < l.NumCases(); c++ {
		key.Reset()
		for _, code := range l.TraceCodes(c) {
			var buf [4]byte
			buf[0], buf[1], buf[2], buf[3] = byte(code>>24), byte(code>>16), byte(code>>8), byte(code)
			key.Write(buf[:])
		}
		k := key.String()
		if i, ok := index[k]; ok {
			out[i].Cases = append(out[i].Cases, c)
			continue
		}
		index[k] = len(out)
		out = append(out, Variant{Activities: l.Trace(c), Cases: []int{c}})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if len(out[i].Cases) != len(out[j].Cases) {
			return len(out[i].Cases) > len(out[j].Cases)
		}
		return strings.Join(out[i].Activities, "\x00") < strings.Join(out[j].Activities, "\x00")
	})
	return out
}
