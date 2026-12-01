package eventlog

import (
	"io"

	"tracemine/internal/stub"
)

// XESOptions controls XES import (SPEC §2.4).
type XESOptions struct {
	// ClassifierKeys build the activity name from these event keys,
	// joined by "+". Defaults to concept:name.
	ClassifierKeys []string
	// LifecycleFilter keeps only events with these lifecycle transitions.
	// Defaults to "complete".
	LifecycleFilter []string
}

// LoadXES reads an XES document. Streaming parsing, extensions, global
// attributes and classifiers are specified in SPEC §2.4.
func LoadXES(r io.Reader, opts XESOptions) (*Log, error) {
	_ = r
	_ = opts
	return nil, stub.NotImplemented("T-104", "XES import")
}
