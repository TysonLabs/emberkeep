package audio

import "sync/atomic"

// mailbox hands the newest value from one goroutine to another. Neither
// ever waits for the other, nothing is allocated, and values that were
// overtaken by a newer one are never seen. One goroutine puts, one gets.
//
// It has three places: one the putter writes in, one the getter reads
// from, and one between them that they swap theirs with.
type mailbox[T any] struct {
	buf         [3]T
	between     atomic.Uint32 // which place is between them, and fresh
	write, read uint32
}

// fresh marks a value between them that the getter has not seen.
const fresh = 4

// init must come before the mailbox is used.
func (m *mailbox[T]) init() {
	m.write, m.read = 0, 1
	m.between.Store(2)
}

func (m *mailbox[T]) put(v T) {
	m.buf[m.write] = v
	m.write = m.between.Swap(m.write|fresh) &^ fresh
}

// get gives the newest value and whether it is a new one. The value is the
// getter's until its next get.
func (m *mailbox[T]) get() (*T, bool) {
	if m.between.Load()&fresh == 0 {
		return &m.buf[m.read], false
	}
	m.read = m.between.Swap(m.read) &^ fresh
	return &m.buf[m.read], true
}
