package postgres

import (
	"bytes"
	"encoding/binary"
	"testing"

	"sqlray/internal/sink"
)

// recorder collects statements so tests can assert on them without capturing
// stdout.
type recorder struct {
	stmts []sink.Statement
}

func (r *recorder) Statement(s sink.Statement) { r.stmts = append(r.stmts, s) }

func (r *recorder) sql() []string {
	out := make([]string, len(r.stmts))
	for i, s := range r.stmts {
		out[i] = s.SQL
	}
	return out
}

func parseMsg(stmtName, query string) []byte {
	return []byte(stmtName + "\x00" + query + "\x00\x00\x00")
}

func bindMsg(portal, stmtName string, params []string) []byte {
	var b bytes.Buffer
	b.WriteString(portal)
	b.WriteByte(0)
	b.WriteString(stmtName)
	b.WriteByte(0)
	b.Write([]byte{0, 0}) // 0 format codes
	binary.Write(&b, binary.BigEndian, uint16(len(params)))
	for _, p := range params {
		binary.Write(&b, binary.BigEndian, int32(len(p)))
		b.WriteString(p)
	}
	b.Write([]byte{0, 0}) // 0 result format codes
	return b.Bytes()
}

func TestOnMessageSimpleQuery(t *testing.T) {
	p, rec := New(), &recorder{}

	if err := p.OnMessage(1234, OpQuery, []byte("SELECT 1\x00"), rec); err != nil {
		t.Fatal(err)
	}

	if len(rec.stmts) != 1 {
		t.Fatalf("got %d statements, want 1", len(rec.stmts))
	}
	if rec.stmts[0].SQL != "SELECT 1" {
		t.Errorf("SQL = %q, want %q", rec.stmts[0].SQL, "SELECT 1")
	}
	if rec.stmts[0].PID != 1234 {
		t.Errorf("PID = %d, want 1234", rec.stmts[0].PID)
	}
	if rec.stmts[0].Protocol != Name {
		t.Errorf("Protocol = %q, want %q", rec.stmts[0].Protocol, Name)
	}
}

func TestOnMessageParseEmitsNothing(t *testing.T) {
	p, rec := New(), &recorder{}

	if err := p.OnMessage(1, OpParse, parseMsg("s1", "SELECT $1"), rec); err != nil {
		t.Fatal(err)
	}
	if len(rec.stmts) != 0 {
		t.Errorf("Parse emitted %d statements, want 0", len(rec.stmts))
	}
}

func TestOnMessageMultiplePreparedStatements(t *testing.T) {
	p, rec := New(), &recorder{}
	const pid = 1234

	if err := p.OnMessage(pid, OpParse, parseMsg("s1", "SELECT $1"), rec); err != nil {
		t.Fatal(err)
	}
	if err := p.OnMessage(pid, OpParse, parseMsg("s2", "SELECT $1, $2"), rec); err != nil {
		t.Fatal(err)
	}

	if err := p.OnMessage(pid, OpBind, bindMsg("", "s1", []string{"hello"}), rec); err != nil {
		t.Fatal(err)
	}
	if err := p.OnMessage(pid, OpBind, bindMsg("", "s2", []string{"a", "b"}), rec); err != nil {
		t.Fatal(err)
	}

	want := []string{"SELECT 'hello'", "SELECT 'a', 'b'"}
	got := rec.sql()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("statement %d = %q, want %q", i, got[i], want[i])
		}
	}
}

// A named prepared statement is normally executed many times; the template
// must survive the first Bind.
func TestOnMessageRepeatedBindKeepsTemplate(t *testing.T) {
	p, rec := New(), &recorder{}
	const pid = 42

	if err := p.OnMessage(pid, OpParse, parseMsg("s1", "SELECT $1"), rec); err != nil {
		t.Fatal(err)
	}
	for _, param := range []string{"a", "b", "c"} {
		if err := p.OnMessage(pid, OpBind, bindMsg("", "s1", []string{param}), rec); err != nil {
			t.Fatal(err)
		}
	}

	want := []string{"SELECT 'a'", "SELECT 'b'", "SELECT 'c'"}
	got := rec.sql()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("statement %d = %q, want %q", i, got[i], want[i])
		}
	}
}

// The same statement name in two processes must not collide.
func TestOnMessageSeparatesPIDs(t *testing.T) {
	p, rec := New(), &recorder{}

	if err := p.OnMessage(1, OpParse, parseMsg("s", "SELECT $1"), rec); err != nil {
		t.Fatal(err)
	}
	if err := p.OnMessage(2, OpParse, parseMsg("s", "DELETE FROM t WHERE id = $1"), rec); err != nil {
		t.Fatal(err)
	}
	if err := p.OnMessage(2, OpBind, bindMsg("", "s", []string{"7"}), rec); err != nil {
		t.Fatal(err)
	}

	if len(rec.stmts) != 1 {
		t.Fatalf("got %d statements, want 1", len(rec.stmts))
	}
	if rec.stmts[0].SQL != "DELETE FROM t WHERE id = '7'" {
		t.Errorf("SQL = %q, want %q", rec.stmts[0].SQL, "DELETE FROM t WHERE id = '7'")
	}
}

func TestOnMessageBindWithoutParse(t *testing.T) {
	p, rec := New(), &recorder{}

	if err := p.OnMessage(1, OpBind, bindMsg("", "unknown", []string{"x"}), rec); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rec.stmts) != 0 {
		t.Errorf("got %d statements, want 0", len(rec.stmts))
	}
}

func TestOnMessageMalformedBind(t *testing.T) {
	p, rec := New(), &recorder{}

	if err := p.OnMessage(1, OpBind, []byte{0}, rec); err == nil {
		t.Fatal("expected error for malformed bind")
	}
	if len(rec.stmts) != 0 {
		t.Errorf("got %d statements, want 0", len(rec.stmts))
	}
}

func TestOnMessageUnknownOpcode(t *testing.T) {
	p, rec := New(), &recorder{}

	if err := p.OnMessage(1, 99, []byte("x"), rec); err == nil {
		t.Fatal("expected error for unknown opcode")
	}
}

func TestForgetDropsPIDState(t *testing.T) {
	p, rec := New(), &recorder{}
	const pid = 5

	if err := p.OnMessage(pid, OpParse, parseMsg("s", "SELECT $1"), rec); err != nil {
		t.Fatal(err)
	}
	p.Forget(pid)
	if err := p.OnMessage(pid, OpBind, bindMsg("", "s", []string{"x"}), rec); err != nil {
		t.Fatal(err)
	}

	if len(rec.stmts) != 0 {
		t.Errorf("got %d statements after Forget, want 0", len(rec.stmts))
	}
}

func TestExtractQueryEmptyStmtName(t *testing.T) {
	data := []byte("\x00SELECT $1\x00\x00\x01\x00\x00\x00\x00")
	name, got := ExtractQuery(data)
	if name != "" {
		t.Errorf("stmt name = %q, want empty", name)
	}
	if got != "SELECT $1" {
		t.Errorf("got %q, want %q", got, "SELECT $1")
	}
}

func TestExtractQueryNamedStmt(t *testing.T) {
	data := append([]byte("my_stmt\x00"), []byte("SELECT $1\x00\x00\x01\x00\x00\x00\x00")...)
	name, got := ExtractQuery(data)
	if name != "my_stmt" {
		t.Errorf("stmt name = %q, want %q", name, "my_stmt")
	}
	if got != "SELECT $1" {
		t.Errorf("got %q, want %q", got, "SELECT $1")
	}
}

func TestExtractQueryEmpty(t *testing.T) {
	data := []byte("\x00\x00")
	_, got := ExtractQuery(data)
	if got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

func TestTrimNull(t *testing.T) {
	tests := []struct {
		in   []byte
		want string
	}{
		{[]byte("hello\x00\x00\x00"), "hello"},
		{[]byte("hello"), "hello"},
		{[]byte("\x00"), ""},
		{[]byte{}, ""},
	}
	for _, tt := range tests {
		if got := TrimNull(tt.in); got != tt.want {
			t.Errorf("TrimNull(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
