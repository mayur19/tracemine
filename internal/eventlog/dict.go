package eventlog

// Dict interns strings as dense uint32 codes. Codes are assigned in order of
// first appearance, which keeps encodings deterministic for a given input.
type Dict struct {
	index map[string]uint32
	names []string
}

func newDict() *Dict { return &Dict{index: make(map[string]uint32)} }

// intern returns the code for s, assigning a new one if needed.
func (d *Dict) intern(s string) uint32 {
	if c, ok := d.index[s]; ok {
		return c
	}
	c := uint32(len(d.names))
	d.index[s] = c
	d.names = append(d.names, s)
	return c
}

// Len reports the number of distinct strings.
func (d *Dict) Len() int { return len(d.names) }

// Name returns the string for a code. It panics on an unknown code, which
// always indicates a programming error.
func (d *Dict) Name(code uint32) string { return d.names[code] }

// Code looks up the code for s.
func (d *Dict) Code(s string) (uint32, bool) {
	c, ok := d.index[s]
	return c, ok
}

// Names returns a copy of all interned strings in code order.
func (d *Dict) Names() []string {
	out := make([]string, len(d.names))
	copy(out, d.names)
	return out
}
