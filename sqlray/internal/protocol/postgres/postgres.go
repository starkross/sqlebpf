// Package postgres parses the PostgreSQL v3 frontend wire protocol.
package postgres

import (
	"bytes"
	"fmt"

	"sqlray/internal/protocol"
	"sqlray/internal/sink"
)

// Name is the protocol's registered name.
const Name = "postgres"

// Opcodes assigned by the BPF probe. They must match the EventType values in
// sqlray-ebpf.
const (
	// OpQuery is a simple-protocol Query message ('Q').
	OpQuery uint32 = iota
	// OpParse is an extended-protocol Parse message ('P').
	OpParse
	// OpBind is an extended-protocol Bind message ('B').
	OpBind
)

func init() {
	protocol.Register(protocol.Postgres, Name, func() protocol.Parser { return New() })
}

// Parser reconstructs SQL statements from PostgreSQL frontend messages. Simple
// Query messages carry their SQL directly; extended-protocol statements arrive
// split across Parse (the template) and Bind (the parameters), so Parse
// templates are cached until a Bind names them.
type Parser struct {
	stmts *stmtCache
}

// New returns a Parser with an empty statement cache.
func New() *Parser {
	return &Parser{stmts: newStmtCache(defaultCacheSize)}
}

func (p *Parser) ID() protocol.ID { return protocol.Postgres }

func (p *Parser) Name() string { return Name }

func (p *Parser) OnMessage(pid uint32, opcode uint32, payload []byte, out sink.Sink) error {
	switch opcode {
	case OpQuery:
		out.Statement(sink.Statement{
			PID:      pid,
			Protocol: Name,
			SQL:      TrimNull(payload),
		})

	case OpParse:
		stmtName, query := ExtractQuery(payload)
		if query != "" {
			p.stmts.put(stmtKey{pid: pid, name: stmtName}, query)
		}

	case OpBind:
		stmtName, params, err := ParseBindMessage(payload)
		if err != nil {
			return fmt.Errorf("bind: %w", err)
		}
		// A Bind for a statement we never saw Parsed is expected after a
		// restart or when the cache has evicted it; there is nothing to
		// reconstruct, so drop it silently.
		tmpl, ok := p.stmts.get(stmtKey{pid: pid, name: stmtName})
		if !ok {
			return nil
		}
		out.Statement(sink.Statement{
			PID:      pid,
			Protocol: Name,
			SQL:      SubstituteParams(tmpl, params),
			Params:   params,
		})

	default:
		return fmt.Errorf("unknown opcode %d", opcode)
	}

	return nil
}

func (p *Parser) Forget(pid uint32) {
	p.stmts.forget(pid)
}

// ExtractQuery splits a Parse message body into the statement name and the
// query template it declares.
func ExtractQuery(data []byte) (stmtName, query string) {
	stmtEnd := bytes.IndexByte(data, 0)
	if stmtEnd < 0 || stmtEnd+1 >= len(data) {
		return "", ""
	}
	stmtName = string(data[:stmtEnd])
	queryData := data[stmtEnd+1:]
	queryEnd := bytes.IndexByte(queryData, 0)
	if queryEnd <= 0 {
		return stmtName, ""
	}
	return stmtName, string(queryData[:queryEnd])
}

// TrimNull drops the C-string terminator PostgreSQL appends to query text, plus
// any zero padding left in the event buffer.
func TrimNull(data []byte) string {
	return string(bytes.TrimRight(data, "\x00"))
}
