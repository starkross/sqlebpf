// Package sink delivers captured SQL statements to an output.
package sink

import (
	"fmt"
	"io"
)

// Statement is one SQL statement observed on the wire.
type Statement struct {
	// PID is the process that received the statement.
	PID uint32
	// Protocol names the wire protocol it was captured from.
	Protocol string
	// SQL is the statement text, with parameters substituted when the
	// protocol carries them separately from the query template.
	SQL string
	// Params holds the raw bound parameters, nil for unparameterized
	// statements.
	Params []string
}

// Sink receives statements as they are captured. Implementations are called
// from the event-reading goroutine, one statement at a time.
type Sink interface {
	Statement(Statement)
}

// Text writes statements in the human-readable one-line form.
type Text struct {
	w io.Writer
}

// NewText returns a Sink that writes to w.
func NewText(w io.Writer) *Text {
	return &Text{w: w}
}

func (t *Text) Statement(s Statement) {
	fmt.Fprintf(t.w, "[PID %d] SQL: %s\n", s.PID, s.SQL)
}
