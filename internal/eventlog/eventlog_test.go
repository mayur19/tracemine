package eventlog

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"tracemine/internal/stub"
)

const sample = `case,activity,timestamp,resource,region
c1,register,2024-03-01T09:00:00Z,r1,north
c2,register,2024-03-01T09:05:00Z,r2,south
c1,check,2024-03-01T09:30:00Z,r3,north
c1,approve,2024-03-01T10:00:00Z,,north
c2,reject,2024-03-01T09:20:00Z,r3,south
c3,register,2024-03-01T11:00:00Z,r1,east
c3,check,2024-03-01T11:10:00Z,r3,east
c3,approve,2024-03-01T11:40:00Z,r4,east
`

func load(t *testing.T) *Log {
	t.Helper()
	m := DefaultMapping
	m.Attributes = []string{"region"}
	l, err := LoadCSV(strings.NewReader(sample), m)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestLoadCSVGroupsAndOrders(t *testing.T) {
	l := load(t)
	if l.NumCases() != 3 || l.NumEvents() != 8 {
		t.Fatalf("got %d cases %d events", l.NumCases(), l.NumEvents())
	}
	if got := strings.Join(l.Trace(0), ","); got != "register,check,approve" {
		t.Errorf("case c1 trace = %s", got)
	}
	if got := strings.Join(l.Trace(1), ","); got != "register,reject" {
		t.Errorf("case c2 trace = %s", got)
	}
	if l.CaseID(2) != "c3" {
		t.Errorf("case order not first-appearance")
	}
	s, e := l.CaseSpan(0)
	if l.ResourceCode(e-1) != NoResource {
		t.Errorf("empty resource should be NoResource")
	}
	if v, ok := l.Attr(s, "region"); !ok || v != "north" {
		t.Errorf("attr = %q %v", v, ok)
	}
}

func TestStableTimestampTies(t *testing.T) {
	in := "case,activity,timestamp\nx,a,2024-01-01T00:00:00Z\nx,b,2024-01-01T00:00:00Z\nx,c,2023-12-31T00:00:00Z\n"
	l, err := LoadCSV(strings.NewReader(in), Mapping{Case: "case", Activity: "activity", Timestamp: "timestamp"})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(l.Trace(0), ","); got != "c,a,b" {
		t.Errorf("got %s", got)
	}
}

func TestLoadCSVErrors(t *testing.T) {
	cases := map[string]string{
		"missing column": "case,activity\nc,a\n",
		"bad time":       "case,activity,timestamp\nc,a,yesterday\n",
		"empty case":     "case,activity,timestamp\n,a,2024-01-01T00:00:00Z\n",
	}
	for name, in := range cases {
		if _, err := LoadCSV(strings.NewReader(in), DefaultMapping); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestCSVRoundTrip(t *testing.T) {
	l := load(t)
	var buf bytes.Buffer
	if err := WriteCSV(&buf, l); err != nil {
		t.Fatal(err)
	}
	l2, err := LoadCSV(&buf, DefaultMapping)
	if err != nil {
		t.Fatal(err)
	}
	for c := 0; c < l.NumCases(); c++ {
		if strings.Join(l.Trace(c), ",") != strings.Join(l2.Trace(c), ",") {
			t.Fatalf("case %d differs", c)
		}
		s1, _ := l.CaseSpan(c)
		s2, _ := l2.CaseSpan(c)
		if l.TimeMs(s1) != l2.TimeMs(s2) {
			t.Fatalf("time differs")
		}
	}
}

func TestVariants(t *testing.T) {
	v := Variants(load(t))
	if len(v) != 2 {
		t.Fatalf("got %d variants", len(v))
	}
	if v[0].Count() != 2 || strings.Join(v[0].Activities, ",") != "register,check,approve" {
		t.Errorf("top variant = %v x%d", v[0].Activities, v[0].Count())
	}
}

func TestXESStub(t *testing.T) {
	_, err := LoadXES(strings.NewReader(""), XESOptions{})
	if !errors.Is(err, stub.ErrNotImplemented) {
		t.Fatalf("want not implemented, got %v", err)
	}
}
