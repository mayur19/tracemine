package ptree

import (
	"errors"
	"math/rand"
	"strings"
	"testing"

	"tracemine/internal/stub"
)

func TestParseRoundTrip(t *testing.T) {
	for _, s := range []string{
		"a",
		"tau",
		"seq(a, b, c)",
		"seq(a, xor(b, tau), and(c, loop(d, e)), f)",
		`seq("check in", "seq")`,
	} {
		n, err := Parse(s)
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		if n.String() != s {
			t.Errorf("round trip %q -> %q", s, n.String())
		}
	}
}

func TestParseErrors(t *testing.T) {
	for _, s := range []string{"", "seq(a)", "loop(a,b,c)", "seq(a,b", "xor()", "a b", `"unterminated`} {
		if _, err := Parse(s); err == nil {
			t.Errorf("%q: expected error", s)
		}
	}
}

func langStrings(t *testing.T, s string, k int) string {
	t.Helper()
	l, err := Language(MustParse(s), k, 100000)
	if err != nil {
		t.Fatal(err)
	}
	parts := make([]string, len(l))
	for i, tr := range l {
		parts[i] = "<" + strings.Join(tr, "") + ">"
	}
	return strings.Join(parts, " ")
}

// Expected languages below were enumerated by hand.
func TestLanguageHandChecked(t *testing.T) {
	cases := []struct {
		tree string
		k    int
		want string
	}{
		{"seq(a, b, c)", 5, "<abc>"},
		{"xor(a, b, tau)", 5, "<> <a> <b>"},
		{"and(a, b)", 5, "<ab> <ba>"},
		{"and(a, seq(b, c))", 5, "<abc> <bac> <bca>"},
		{"seq(a, and(b, c), d)", 5, "<abcd> <acbd>"},
		{"loop(a, b)", 5, "<a> <aba> <ababa>"},
		{"loop(a, tau)", 3, "<a> <aa> <aaa>"},
		{"loop(tau, a)", 2, "<> <a> <aa>"},
		{"seq(a, xor(b, c), d)", 5, "<abd> <acd>"},
		{"seq(a, loop(b, c), d)", 5, "<abcbd> <abd>"},
		{"and(a, b, c)", 3, "<abc> <acb> <bac> <bca> <cab> <cba>"},
		{"seq(a, xor(b, tau), c)", 5, "<abc> <ac>"},
		{"loop(seq(a, b), c)", 5, "<ab> <abcab>"},
		{"and(loop(a, tau), b)", 3, "<aab> <ab> <aba> <ba> <baa>"},
		{"seq(a, b, c)", 2, ""},
	}
	for _, c := range cases {
		if got := langStrings(t, c.tree, c.k); got != c.want {
			t.Errorf("%s (k=%d): got %s want %s", c.tree, c.k, got, c.want)
		}
	}
}

func TestLanguageLimit(t *testing.T) {
	_, err := Language(MustParse("and(a, b, c, d, e, f, g)"), 7, 100)
	if !errors.Is(err, ErrLanguageTooLarge) {
		t.Fatalf("want ErrLanguageTooLarge, got %v", err)
	}
}

func TestEquivalent(t *testing.T) {
	eq, _, err := Equivalent(MustParse("xor(a, b)"), MustParse("xor(b, a)"), 4, 1000)
	if err != nil || !eq {
		t.Errorf("xor commutativity: %v %v", eq, err)
	}
	eq, diff, _ := Equivalent(MustParse("seq(a, b)"), MustParse("and(a, b)"), 4, 1000)
	if eq || diff != "<b,a> only in second" {
		t.Errorf("seq vs and: %v %q", eq, diff)
	}
}

func TestPlayoutStaysInLanguage(t *testing.T) {
	tree := MustParse("seq(a, xor(b, tau), and(c, loop(d, e)), f)")
	lang, err := Language(tree, 40, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	set := map[string]bool{}
	for _, tr := range lang {
		set[strings.Join(tr, ",")] = true
	}
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 2000; i++ {
		tr := Play(tree, rng, PlayoutOptions{RedoProbability: 0.3, MaxLoopIterations: 4})
		if !set[strings.Join(tr, ",")] {
			t.Fatalf("playout produced %v outside the language", tr)
		}
	}
}

func TestInterleavingIsUniform(t *testing.T) {
	tree := MustParse("and(seq(a, b), seq(c, d))")
	rng := rand.New(rand.NewSource(7))
	counts := map[string]int{}
	const n = 60000
	for i := 0; i < n; i++ {
		counts[strings.Join(Play(tree, rng, DefaultPlayout), "")]++
	}
	if len(counts) != 6 {
		t.Fatalf("want 6 interleavings, got %d", len(counts))
	}
	for k, c := range counts {
		if c < n/6*9/10 || c > n/6*11/10 {
			t.Errorf("interleaving %s seen %d times, expected about %d", k, c, n/6)
		}
	}
}

func TestRandomTreeDeterministic(t *testing.T) {
	o := DefaultRandom
	o.Activities = 12
	a, _ := RandomTree(rand.New(rand.NewSource(42)), o)
	b, _ := RandomTree(rand.New(rand.NewSource(42)), o)
	if a.String() != b.String() {
		t.Fatal("same seed gave different trees")
	}
	if got := len(a.Activities()); got != 12 {
		t.Errorf("want 12 activities, got %d (%s)", got, a)
	}
	if _, err := Parse(a.String()); err != nil {
		t.Errorf("random tree does not reparse: %v", err)
	}
}

func TestCanonicalStub(t *testing.T) {
	if _, err := Canonical(Act("a")); !errors.Is(err, stub.ErrNotImplemented) {
		t.Fatal(err)
	}
}
