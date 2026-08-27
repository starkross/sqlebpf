package postgres

import "testing"

func TestStmtCachePutGet(t *testing.T) {
	c := newStmtCache(4)
	c.put(stmtKey{1, "s"}, "SELECT 1")

	got, ok := c.get(stmtKey{1, "s"})
	if !ok || got != "SELECT 1" {
		t.Errorf("get = (%q, %v), want (%q, true)", got, ok, "SELECT 1")
	}
	if _, ok := c.get(stmtKey{2, "s"}); ok {
		t.Error("get for another pid returned a hit")
	}
}

func TestStmtCacheOverwrite(t *testing.T) {
	c := newStmtCache(4)
	c.put(stmtKey{1, "s"}, "SELECT 1")
	c.put(stmtKey{1, "s"}, "SELECT 2")

	if got, _ := c.get(stmtKey{1, "s"}); got != "SELECT 2" {
		t.Errorf("get = %q, want %q", got, "SELECT 2")
	}
	if c.len() != 1 {
		t.Errorf("len = %d, want 1", c.len())
	}
}

func TestStmtCacheEvictsLeastRecentlyUsed(t *testing.T) {
	c := newStmtCache(2)
	c.put(stmtKey{1, "a"}, "A")
	c.put(stmtKey{1, "b"}, "B")

	// Touch "a" so "b" becomes the eviction candidate.
	if _, ok := c.get(stmtKey{1, "a"}); !ok {
		t.Fatal("expected a to be cached")
	}
	c.put(stmtKey{1, "c"}, "C")

	if c.len() != 2 {
		t.Errorf("len = %d, want 2", c.len())
	}
	if _, ok := c.get(stmtKey{1, "b"}); ok {
		t.Error("b should have been evicted")
	}
	if _, ok := c.get(stmtKey{1, "a"}); !ok {
		t.Error("a should have been retained")
	}
	if _, ok := c.get(stmtKey{1, "c"}); !ok {
		t.Error("c should have been retained")
	}
}

func TestStmtCacheForget(t *testing.T) {
	c := newStmtCache(8)
	c.put(stmtKey{1, "a"}, "A")
	c.put(stmtKey{1, "b"}, "B")
	c.put(stmtKey{2, "a"}, "A2")

	c.forget(1)

	if c.len() != 1 {
		t.Errorf("len = %d, want 1", c.len())
	}
	if _, ok := c.get(stmtKey{1, "a"}); ok {
		t.Error("pid 1 entries should be gone")
	}
	if got, ok := c.get(stmtKey{2, "a"}); !ok || got != "A2" {
		t.Errorf("pid 2 entry = (%q, %v), want (%q, true)", got, ok, "A2")
	}
}

func TestStmtCacheStaysBounded(t *testing.T) {
	c := newStmtCache(16)
	for pid := range uint32(100) {
		c.put(stmtKey{pid, "s"}, "SELECT 1")
	}
	if c.len() != 16 {
		t.Errorf("len = %d, want 16", c.len())
	}
	if len(c.entries) != 16 {
		t.Errorf("len(entries) = %d, want 16", len(c.entries))
	}
}
