package protocol_test

import (
	"testing"

	"sqlray/internal/protocol"
	_ "sqlray/internal/protocol/postgres"
)

func TestNewDefault(t *testing.T) {
	p, err := protocol.New(protocol.Default)
	if err != nil {
		t.Fatal(err)
	}
	if p.ID() != protocol.Postgres {
		t.Errorf("ID = %d, want %d", p.ID(), protocol.Postgres)
	}
	if p.Name() != "postgres" {
		t.Errorf("Name = %q, want %q", p.Name(), "postgres")
	}
}

func TestNewByName(t *testing.T) {
	p, err := protocol.NewByName("postgres")
	if err != nil {
		t.Fatal(err)
	}
	if p.ID() != protocol.Postgres {
		t.Errorf("ID = %d, want %d", p.ID(), protocol.Postgres)
	}
}

func TestNewReturnsIndependentParsers(t *testing.T) {
	a, err := protocol.New(protocol.Postgres)
	if err != nil {
		t.Fatal(err)
	}
	b, err := protocol.New(protocol.Postgres)
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Error("New returned a shared parser; state would leak between tracers")
	}
}

func TestNewUnknown(t *testing.T) {
	if _, err := protocol.New(protocol.ID(999)); err == nil {
		t.Error("expected error for unknown id")
	}
	if _, err := protocol.NewByName("mysql"); err == nil {
		t.Error("expected error for unregistered name")
	}
}

func TestNames(t *testing.T) {
	names := protocol.Names()
	if len(names) != 1 || names[0] != "postgres" {
		t.Errorf("Names = %v, want [postgres]", names)
	}
}
