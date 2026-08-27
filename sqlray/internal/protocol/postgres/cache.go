package postgres

import "container/list"

// defaultCacheSize bounds how many prepared statement templates are held
// across all traced processes.
const defaultCacheSize = 4096

type stmtKey struct {
	pid  uint32
	name string
}

type stmtEntry struct {
	key   stmtKey
	query string
}

// stmtCache maps a prepared statement to the query template its Parse message
// declared. Entries survive execution — a named statement is normally executed
// many times — and are evicted least-recently-used once the cache is full, so
// that processes which exit without an explicit forget cannot grow it without
// bound.
type stmtCache struct {
	max     int
	order   *list.List
	entries map[stmtKey]*list.Element
}

func newStmtCache(max int) *stmtCache {
	if max <= 0 {
		max = defaultCacheSize
	}
	return &stmtCache{
		max:     max,
		order:   list.New(),
		entries: make(map[stmtKey]*list.Element),
	}
}

func (c *stmtCache) put(key stmtKey, query string) {
	if el, ok := c.entries[key]; ok {
		el.Value.(*stmtEntry).query = query
		c.order.MoveToFront(el)
		return
	}

	c.entries[key] = c.order.PushFront(&stmtEntry{key: key, query: query})
	for c.order.Len() > c.max {
		c.remove(c.order.Back())
	}
}

func (c *stmtCache) get(key stmtKey) (string, bool) {
	el, ok := c.entries[key]
	if !ok {
		return "", false
	}
	c.order.MoveToFront(el)
	return el.Value.(*stmtEntry).query, true
}

func (c *stmtCache) forget(pid uint32) {
	for el := c.order.Front(); el != nil; {
		next := el.Next()
		if el.Value.(*stmtEntry).key.pid == pid {
			c.remove(el)
		}
		el = next
	}
}

func (c *stmtCache) len() int { return c.order.Len() }

func (c *stmtCache) remove(el *list.Element) {
	if el == nil {
		return
	}
	c.order.Remove(el)
	delete(c.entries, el.Value.(*stmtEntry).key)
}
