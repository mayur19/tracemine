package ptree

import (
	"fmt"
	"strings"
	"unicode"
)

// Parse reads the textual notation:
//
//	node  := label | "tau" | op "(" node { "," node } ")"
//	op    := "seq" | "xor" | "and" | "loop"
//	label := one or more letters, digits, '_', '-', '.' or quoted "..."
//
// The words seq, xor, and, loop and tau are reserved and must be quoted to
// be used as activity labels.
func Parse(s string) (*Node, error) {
	p := &parser{src: s}
	n, err := p.node()
	if err != nil {
		return nil, err
	}
	p.skip()
	if p.pos != len(p.src) {
		return nil, p.errf("unexpected %q after tree", p.src[p.pos:])
	}
	return n, nil
}

// MustParse panics on error; for tests and built-in fixtures.
func MustParse(s string) *Node {
	n, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return n
}

type parser struct {
	src string
	pos int
}

func (p *parser) errf(format string, args ...any) error {
	return fmt.Errorf("process tree at offset %d: %s", p.pos, fmt.Sprintf(format, args...))
}

func (p *parser) skip() {
	for p.pos < len(p.src) && unicode.IsSpace(rune(p.src[p.pos])) {
		p.pos++
	}
}

func isLabelByte(c byte) bool {
	return c == '_' || c == '-' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func (p *parser) node() (*Node, error) {
	p.skip()
	if p.pos >= len(p.src) {
		return nil, p.errf("unexpected end of input")
	}
	if p.src[p.pos] == '"' {
		end := strings.IndexByte(p.src[p.pos+1:], '"')
		if end < 0 {
			return nil, p.errf("unterminated quoted label")
		}
		label := p.src[p.pos+1 : p.pos+1+end]
		p.pos += end + 2
		if label == "" {
			return nil, p.errf("empty label")
		}
		return Act(label), nil
	}
	start := p.pos
	for p.pos < len(p.src) && isLabelByte(p.src[p.pos]) {
		p.pos++
	}
	word := p.src[start:p.pos]
	if word == "" {
		return nil, p.errf("expected label or operator, found %q", p.src[p.pos:p.pos+1])
	}
	var op Op
	switch word {
	case "tau":
		return Silent(), nil
	case "seq":
		op = Seq
	case "xor":
		op = Xor
	case "and":
		op = And
	case "loop":
		op = Loop
	default:
		return Act(word), nil
	}
	p.skip()
	if p.pos >= len(p.src) || p.src[p.pos] != '(' {
		return nil, p.errf("expected '(' after %s", word)
	}
	p.pos++
	var kids []*Node
	for {
		c, err := p.node()
		if err != nil {
			return nil, err
		}
		kids = append(kids, c)
		p.skip()
		if p.pos >= len(p.src) {
			return nil, p.errf("unexpected end of input in %s", word)
		}
		if p.src[p.pos] == ',' {
			p.pos++
			continue
		}
		if p.src[p.pos] == ')' {
			p.pos++
			break
		}
		return nil, p.errf("expected ',' or ')' in %s", word)
	}
	n, err := NewOp(op, kids...)
	if err != nil {
		return nil, p.errf("%v", err)
	}
	return n, nil
}
