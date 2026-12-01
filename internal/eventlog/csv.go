package eventlog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

// Mapping tells the CSV loader which columns hold which event fields.
type Mapping struct {
	Case       string   // required
	Activity   string   // required
	Timestamp  string   // required
	Resource   string   // optional
	Attributes []string // optional extra columns kept as event attributes
	TimeLayout string   // optional; when empty DefaultTimeLayouts are tried
}

// DefaultMapping matches the column names written by tmgen.
var DefaultMapping = Mapping{Case: "case", Activity: "activity", Timestamp: "timestamp", Resource: "resource"}

// DefaultTimeLayouts are tried in order when Mapping.TimeLayout is empty.
var DefaultTimeLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02 15:04:05.000",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
}

// LoadCSV reads a header-first CSV file into a Log.
func LoadCSV(r io.Reader, m Mapping) (*Log, error) {
	if m.Case == "" || m.Activity == "" || m.Timestamp == "" {
		return nil, errors.New("csv mapping: case, activity and timestamp columns are required")
	}
	cr := csv.NewReader(r)
	cr.ReuseRecord = true
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("csv: reading header: %w", err)
	}
	cols := make(map[string]int, len(header))
	for i, h := range header {
		cols[strings.TrimSpace(h)] = i
	}
	find := func(name string, required bool) (int, error) {
		if name == "" && !required {
			return -1, nil
		}
		i, ok := cols[name]
		if !ok {
			return -1, fmt.Errorf("csv: column %q not found in header", name)
		}
		return i, nil
	}
	ci, err := find(m.Case, true)
	if err != nil {
		return nil, err
	}
	actIdx, err := find(m.Activity, true)
	if err != nil {
		return nil, err
	}
	ti, err := find(m.Timestamp, true)
	if err != nil {
		return nil, err
	}
	ri, err := find(m.Resource, false)
	if err != nil {
		return nil, err
	}
	attrIdx := make([]int, len(m.Attributes))
	for k, a := range m.Attributes {
		if attrIdx[k], err = find(a, true); err != nil {
			return nil, err
		}
	}
	layouts := DefaultTimeLayouts
	if m.TimeLayout != "" {
		layouts = []string{m.TimeLayout}
	}

	b := NewBuilder()
	line := 1
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, fmt.Errorf("csv line %d: %w", line, err)
		}
		ts, err := parseTime(rec[ti], layouts)
		if err != nil {
			return nil, fmt.Errorf("csv line %d: %w", line, err)
		}
		ev := Event{Case: rec[ci], Activity: rec[actIdx], Time: ts}
		if ev.Case == "" || ev.Activity == "" {
			return nil, fmt.Errorf("csv line %d: empty case or activity", line)
		}
		if ri >= 0 {
			ev.Resource = rec[ri]
		}
		if len(attrIdx) > 0 {
			ev.Attrs = make(map[string]string, len(attrIdx))
			for k, idx := range attrIdx {
				ev.Attrs[m.Attributes[k]] = rec[idx]
			}
		}
		b.Add(ev)
	}
	return b.Build(), nil
}

func parseTime(s string, layouts []string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognised timestamp %q", s)
}

// WriteCSV writes the log with the DefaultMapping column names.
func WriteCSV(w io.Writer, l *Log) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"case", "activity", "timestamp", "resource"}); err != nil {
		return err
	}
	rec := make([]string, 4)
	for c := 0; c < l.NumCases(); c++ {
		start, end := l.CaseSpan(c)
		for e := start; e < end; e++ {
			rec[0] = l.CaseID(c)
			rec[1] = l.activities.Name(l.act[e])
			rec[2] = time.UnixMilli(l.ts[e]).UTC().Format("2006-01-02T15:04:05.000Z07:00")
			rec[3] = ""
			if l.res[e] != NoResource {
				rec[3] = l.resources.Name(l.res[e])
			}
			if err := cw.Write(rec); err != nil {
				return err
			}
		}
	}
	cw.Flush()
	return cw.Error()
}
