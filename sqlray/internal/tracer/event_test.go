package tracer

import (
	"encoding/binary"
	"testing"
)

func TestDecodeEvent(t *testing.T) {
	raw := make([]byte, EventSize)
	binary.LittleEndian.PutUint32(raw[0:], 1234)
	binary.LittleEndian.PutUint32(raw[4:], 9)
	binary.LittleEndian.PutUint32(raw[8:], 7)
	copy(raw[12:], "SELECT 1\x00")

	event, err := DecodeEvent(raw)
	if err != nil {
		t.Fatal(err)
	}
	if event.Pid != 1234 {
		t.Errorf("Pid = %d, want 1234", event.Pid)
	}
	if event.Len != 9 {
		t.Errorf("Len = %d, want 9", event.Len)
	}
	if event.EventType != 7 {
		t.Errorf("EventType = %d, want 7", event.EventType)
	}
	if got := string(event.Payload()); got != "SELECT 1\x00" {
		t.Errorf("Payload() = %q, want %q", got, "SELECT 1\x00")
	}
}

func TestDecodeEventTooShort(t *testing.T) {
	_, err := DecodeEvent([]byte{1, 2, 3})
	if err == nil {
		t.Fatal("expected error for short input")
	}
}

func TestPayloadClampsOverlongLen(t *testing.T) {
	event := &Event{Len: MaxSQLLen * 2}
	if got := len(event.Payload()); got != MaxSQLLen {
		t.Errorf("len(Payload()) = %d, want %d", got, MaxSQLLen)
	}
}
