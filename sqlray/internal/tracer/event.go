package tracer

import (
	"encoding/binary"
	"fmt"
)

// MaxSQLLen is the payload capacity of a single event. It must match
// MAX_SQL_LEN in sqlray-ebpf.
const MaxSQLLen = 512

// Event is the record the BPF probe writes to the SQL_EVENTS ring buffer. It
// is protocol-agnostic: EventType is a protocol-local opcode that only the
// matching protocol.Parser knows how to interpret.
type Event struct {
	Pid       uint32
	Len       uint32
	EventType uint32
	Buf       [MaxSQLLen]byte
}

// EventSize is the on-wire size of Event, which must match the layout of
// struct SqlEvent in sqlray-ebpf.
const EventSize = 4 + 4 + 4 + MaxSQLLen

func DecodeEvent(raw []byte) (*Event, error) {
	if len(raw) < EventSize {
		return nil, fmt.Errorf("event too short: %d bytes", len(raw))
	}
	event := &Event{
		Pid:       binary.LittleEndian.Uint32(raw[0:4]),
		Len:       binary.LittleEndian.Uint32(raw[4:8]),
		EventType: binary.LittleEndian.Uint32(raw[8:12]),
	}
	copy(event.Buf[:], raw[12:])
	return event, nil
}

// Payload returns the message body carried by the event, bounded by the
// buffer capacity in case a malformed Len outruns it.
func (e *Event) Payload() []byte {
	return e.Buf[:min(e.Len, MaxSQLLen)]
}
