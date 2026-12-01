// Package eventlog holds the in-memory event log: a columnar, immutable
// store of events grouped by case and ordered by time within each case.
package eventlog

import (
	"sort"
	"time"
)

// NoResource marks an event without a resource.
const NoResource = ^uint32(0)

// Event is the row-oriented form used to build a log.
type Event struct {
	Case     string
	Activity string
	Resource string // empty means no resource
	Time     time.Time
	Attrs    map[string]string // optional event attributes
}

// Log is an immutable columnar event log (SPEC §2). Events of one case are
// contiguous and sorted by timestamp; ties keep input order.
type Log struct {
	activities *Dict
	resources  *Dict
	caseIDs    []string
	caseStart  []int // len(caseIDs)+1 offsets into the event columns
	act        []uint32
	res        []uint32
	ts         []int64 // Unix milliseconds
	attrs      map[string][]string
}

// NumCases reports the number of cases.
func (l *Log) NumCases() int { return len(l.caseIDs) }

// NumEvents reports the number of events.
func (l *Log) NumEvents() int { return len(l.act) }

// Activities is the activity dictionary.
func (l *Log) Activities() *Dict { return l.activities }

// Resources is the resource dictionary.
func (l *Log) Resources() *Dict { return l.resources }

// CaseID returns the external identifier of case c.
func (l *Log) CaseID(c int) string { return l.caseIDs[c] }

// CaseSpan returns the half-open event range [start, end) of case c.
func (l *Log) CaseSpan(c int) (start, end int) { return l.caseStart[c], l.caseStart[c+1] }

// ActivityCode returns the activity code of event e.
func (l *Log) ActivityCode(e int) uint32 { return l.act[e] }

// ResourceCode returns the resource code of event e, or NoResource.
func (l *Log) ResourceCode(e int) uint32 { return l.res[e] }

// TimeMs returns the timestamp of event e in Unix milliseconds.
func (l *Log) TimeMs(e int) int64 { return l.ts[e] }

// Attr returns attribute key of event e and whether the log has that column.
func (l *Log) Attr(e int, key string) (string, bool) {
	col, ok := l.attrs[key]
	if !ok {
		return "", false
	}
	return col[e], true
}

// AttrKeys lists the attribute columns in sorted order.
func (l *Log) AttrKeys() []string {
	keys := make([]string, 0, len(l.attrs))
	for k := range l.attrs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// TraceCodes returns the activity codes of case c. The returned slice
// aliases log storage and must be treated as read-only.
func (l *Log) TraceCodes(c int) []uint32 {
	return l.act[l.caseStart[c]:l.caseStart[c+1]]
}

// Trace returns the activity names of case c as a fresh slice.
func (l *Log) Trace(c int) []string {
	codes := l.TraceCodes(c)
	out := make([]string, len(codes))
	for i, code := range codes {
		out[i] = l.activities.Name(code)
	}
	return out
}

// Builder accumulates events and produces an immutable Log.
type Builder struct {
	activities *Dict
	resources  *Dict
	caseIndex  map[string]int
	caseIDs    []string
	rows       []row
	attrKeys   map[string]struct{}
	attrRows   []map[string]string
}

type row struct {
	c   int
	seq int
	act uint32
	res uint32
	ts  int64
}

// NewBuilder returns an empty builder.
func NewBuilder() *Builder {
	return &Builder{
		activities: newDict(),
		resources:  newDict(),
		caseIndex:  make(map[string]int),
		attrKeys:   make(map[string]struct{}),
	}
}

// Add appends one event.
func (b *Builder) Add(ev Event) {
	c, ok := b.caseIndex[ev.Case]
	if !ok {
		c = len(b.caseIDs)
		b.caseIndex[ev.Case] = c
		b.caseIDs = append(b.caseIDs, ev.Case)
	}
	res := NoResource
	if ev.Resource != "" {
		res = b.resources.intern(ev.Resource)
	}
	b.rows = append(b.rows, row{c: c, seq: len(b.rows), act: b.activities.intern(ev.Activity), res: res, ts: ev.Time.UnixMilli()})
	if len(ev.Attrs) > 0 {
		for len(b.attrRows) < len(b.rows)-1 {
			b.attrRows = append(b.attrRows, nil)
		}
		cp := make(map[string]string, len(ev.Attrs))
		for k, v := range ev.Attrs {
			cp[k] = v
			b.attrKeys[k] = struct{}{}
		}
		b.attrRows = append(b.attrRows, cp)
	}
}

// Build sorts the events and returns the finished log. The builder must not
// be reused afterwards.
func (b *Builder) Build() *Log {
	rows := b.rows
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].c != rows[j].c {
			return rows[i].c < rows[j].c
		}
		return rows[i].ts < rows[j].ts
	})
	n := len(rows)
	l := &Log{
		activities: b.activities,
		resources:  b.resources,
		caseIDs:    b.caseIDs,
		caseStart:  make([]int, len(b.caseIDs)+1),
		act:        make([]uint32, n),
		res:        make([]uint32, n),
		ts:         make([]int64, n),
	}
	for i, r := range rows {
		l.act[i], l.res[i], l.ts[i] = r.act, r.res, r.ts
		l.caseStart[r.c+1]++
	}
	for c := 1; c < len(l.caseStart); c++ {
		l.caseStart[c] += l.caseStart[c-1]
	}
	if len(b.attrKeys) > 0 {
		l.attrs = make(map[string][]string, len(b.attrKeys))
		for k := range b.attrKeys {
			col := make([]string, n)
			for i, r := range rows {
				if r.seq < len(b.attrRows) && b.attrRows[r.seq] != nil {
					col[i] = b.attrRows[r.seq][k]
				}
			}
			l.attrs[k] = col
		}
	}
	return l
}
