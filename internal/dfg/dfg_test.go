package dfg

import (
	"strings"
	"testing"

	"tracemine/internal/eventlog"
)

// Counts below were tallied by hand from the log.
const log = `case,activity,timestamp
1,a,2024-01-01T00:00:00Z
1,b,2024-01-01T00:10:00Z
1,c,2024-01-01T00:40:00Z
2,a,2024-01-01T01:00:00Z
2,c,2024-01-01T01:05:00Z
2,b,2024-01-01T01:25:00Z
3,a,2024-01-01T02:00:00Z
3,b,2024-01-01T02:30:00Z
3,c,2024-01-01T02:31:00Z
4,b,2024-01-01T03:00:00Z
`

func TestBuildHandCounted(t *testing.T) {
	l, err := eventlog.LoadCSV(strings.NewReader(log), eventlog.Mapping{Case: "case", Activity: "activity", Timestamp: "timestamp"})
	if err != nil {
		t.Fatal(err)
	}
	g := Build(l)
	want := map[string][4]int{"a": {3, 3, 0}, "b": {4, 1, 2}, "c": {3, 0, 2}}
	for _, n := range g.Nodes {
		w := want[n.Activity]
		if n.Count != w[0] || n.StartCount != w[1] || n.EndCount != w[2] {
			t.Errorf("node %s = %+v", n.Activity, n)
		}
	}
	type key struct{ from, to string }
	edges := map[key]Edge{}
	for _, e := range g.Edges {
		edges[key{g.Nodes[e.From].Activity, g.Nodes[e.To].Activity}] = e
	}
	if len(edges) != 4 {
		t.Fatalf("got %d edges", len(edges))
	}
	ab := edges[key{"a", "b"}]
	if ab.Count != 2 || ab.MinMs != 600000 || ab.MaxMs != 1800000 || ab.MeanMs() != 1200000 {
		t.Errorf("a->b = %+v", ab)
	}
	bc := edges[key{"b", "c"}]
	if bc.Count != 2 || bc.TotalMs != 1800000+60000 {
		t.Errorf("b->c = %+v", bc)
	}
	if edges[key{"a", "c"}].Count != 1 || edges[key{"c", "b"}].Count != 1 {
		t.Errorf("a->c or c->b wrong")
	}
}
