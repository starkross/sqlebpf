package sink

import (
	"bytes"
	"testing"
)

func TestTextStatement(t *testing.T) {
	var buf bytes.Buffer
	NewText(&buf).Statement(Statement{PID: 1234, Protocol: "postgres", SQL: "SELECT 1"})

	want := "[PID 1234] SQL: SELECT 1\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTextStatementsAreLineDelimited(t *testing.T) {
	var buf bytes.Buffer
	s := NewText(&buf)
	s.Statement(Statement{PID: 1, SQL: "SELECT 1"})
	s.Statement(Statement{PID: 2, SQL: "SELECT 2"})

	want := "[PID 1] SQL: SELECT 1\n[PID 2] SQL: SELECT 2\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
