package align

import (
	"errors"
	"testing"

	"tracemine/internal/pnet"
	"tracemine/internal/stub"
)

func TestLCS(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"abc", "abc", 3}, {"ac", "abc", 2}, {"cba", "abc", 1}, {"", "abc", 0},
		{"dcba", "acbd", 2}, {"bcbcb", "abcbcbd", 5},
	}
	split := func(s string) []string {
		out := make([]string, len(s))
		for i := range s {
			out[i] = s[i : i+1]
		}
		return out
	}
	for _, c := range cases {
		if got := lcs(split(c.a), split(c.b)); got != c.want {
			t.Errorf("lcs(%s,%s)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestExhaustiveSequence(t *testing.T) {
	net := pnet.Spec{Transitions: []string{"t1 a: p0 -> p1", "t2 b: p1 -> p2", "t3 c: p2 -> p3"}, Initial: []string{"p0"}, Final: []string{"p3"}}.MustBuild()
	for trace, want := range map[string]int{"abc": 0, "ac": 1, "abbc": 1, "cba": 4, "": 3} {
		tr := make([]string, len(trace))
		for i := range trace {
			tr[i] = trace[i : i+1]
		}
		got, err := ExhaustiveCost(net, tr, 100000)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("trace %q: cost %d want %d", trace, got, want)
		}
	}
}

func TestExhaustiveUnreachableFinal(t *testing.T) {
	net := pnet.Spec{Transitions: []string{"t1 a: p0 -> p1"}, Initial: []string{"p0"}, Final: []string{"p9"}}.MustBuild()
	if _, err := ExhaustiveCost(net, []string{"a"}, 1000); err == nil {
		t.Fatal("expected error")
	}
}

func TestAlignStub(t *testing.T) {
	net := pnet.Spec{Transitions: []string{"t1 a: p0 -> p1"}, Initial: []string{"p0"}, Final: []string{"p1"}}.MustBuild()
	if _, err := Align(net, []string{"a"}, UnitCosts, Options{}); !errors.Is(err, stub.ErrNotImplemented) {
		t.Fatal(err)
	}
}
