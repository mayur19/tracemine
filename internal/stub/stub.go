// Package stub provides the error used by every unfinished part of the
// engine. Each stub names the task in docs/tasks that will replace it, so a
// failing call always points at the work that is still open.
package stub

import (
	"errors"
	"fmt"
)

// ErrNotImplemented is the sentinel wrapped by every NotImplementedError.
var ErrNotImplemented = errors.New("not implemented")

// NotImplementedError reports a feature that is specified but not built.
type NotImplementedError struct {
	Task    string // task identifier, e.g. "T-401"
	Feature string // short human description
}

func (e *NotImplementedError) Error() string {
	return fmt.Sprintf("%s: not implemented (see %s in docs/tasks)", e.Feature, e.Task)
}

// Unwrap lets callers use errors.Is(err, ErrNotImplemented).
func (e *NotImplementedError) Unwrap() error { return ErrNotImplemented }

// NotImplemented builds the error for a stubbed feature.
func NotImplemented(task, feature string) error {
	return &NotImplementedError{Task: task, Feature: feature}
}
