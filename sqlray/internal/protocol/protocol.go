// Package protocol defines the seam between the BPF transport and the
// database wire protocols it captures.
//
// The BPF probe is responsible for framing only: it walks the byte stream a
// traced process reads, recognizes the messages that carry SQL, and emits each
// one tagged with a protocol-local opcode. Everything that requires knowing
// what those bytes mean — prepared statement caches, parameter decoding,
// placeholder substitution — lives behind Parser.
package protocol

import (
	"fmt"
	"slices"

	"sqlray/internal/sink"
)

// ID identifies a wire protocol. Values are part of the BPF event ABI: the
// probe tags each event with the protocol that framed it, so they must not be
// renumbered once released.
type ID uint32

const (
	// Postgres is the PostgreSQL v3 frontend protocol.
	Postgres ID = 0
)

// Default is the protocol used when none is selected explicitly.
const Default = Postgres

// Parser turns wire-protocol messages captured by the BPF probe into SQL
// statements. Implementations hold per-process state and are not safe for
// concurrent use; construct one per tracer.
type Parser interface {
	ID() ID
	Name() string

	// OnMessage handles a single message received by pid. opcode is the
	// protocol-local message kind assigned by the probe, and payload is the
	// message body with its framing header already stripped. Statements
	// decoded from the message are handed to out; a message that only
	// updates parser state produces none.
	OnMessage(pid uint32, opcode uint32, payload []byte, out sink.Sink) error

	// Forget drops all state held for pid.
	Forget(pid uint32)
}

// Factory constructs a new Parser with empty state.
type Factory func() Parser

type registration struct {
	name    string
	factory Factory
}

var registry = map[ID]registration{}

// Register makes a protocol available to New and NewByName. It is meant to be
// called from a parser package's init, and panics on a duplicate ID or name so
// that a collision surfaces at startup rather than as a misrouted event.
func Register(id ID, name string, factory Factory) {
	if _, dup := registry[id]; dup {
		panic(fmt.Sprintf("protocol: id %d already registered", id))
	}
	if slices.Contains(Names(), name) {
		panic(fmt.Sprintf("protocol: name %q already registered", name))
	}
	registry[id] = registration{name: name, factory: factory}
}

// New constructs the parser registered for id.
func New(id ID) (Parser, error) {
	r, ok := registry[id]
	if !ok {
		return nil, fmt.Errorf("protocol: unknown id %d", id)
	}
	return r.factory(), nil
}

// NewByName constructs the parser registered under name.
func NewByName(name string) (Parser, error) {
	for _, r := range registry {
		if r.name == name {
			return r.factory(), nil
		}
	}
	return nil, fmt.Errorf("protocol: unknown protocol %q (available: %v)", name, Names())
}

// Names lists the registered protocol names in sorted order.
func Names() []string {
	names := make([]string, 0, len(registry))
	for _, r := range registry {
		names = append(names, r.name)
	}
	slices.Sort(names)
	return names
}
