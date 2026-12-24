package world

import "maps"

// Clone gives a copy of the world that shares nothing that can change: a change to
// either leaves the other as it was. The copy watches nothing (Watch).
func (w *World) Clone() *World {
	c := new(World)
	for i, ch := range w.chunks {
		if ch != nil {
			c.chunks[i] = ch.clone()
		}
	}
	if w.fittings != nil {
		c.fittings = make(map[int32]fittingMap, len(w.fittings))
		for k, m := range w.fittings {
			c.fittings[k] = maps.Clone(m) // the lists are never changed
		}
	}
	return c
}

// clone gives a copy of the chunk that shares only what is never changed:
// its Parts and its written bytes.
func (c *Chunk) clone() *Chunk {
	d := &Chunk{fill: c.fill, glows: c.glows, custom: maps.Clone(c.custom), parts: maps.Clone(c.parts)}
	d.written.Store(c.written.Load())
	if c.blocks != nil {
		b := *c.blocks
		d.blocks = &b
	}
	return d
}
