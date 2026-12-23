package world

import "maps"

// Clone gives a copy of the world that shares nothing with it: a change to
// either leaves the other as it was. The copy watches nothing (Watch).
func (w *World) Clone() *World {
	c := &World{parted: w.parted}
	for i, ch := range w.chunks {
		if ch != nil {
			c.chunks[i] = ch.clone()
		}
	}
	if w.parts != nil {
		c.parts = make(map[[3]int32]*Part, len(w.parts))
		for k, p := range w.parts {
			q := *p
			c.parts[k] = &q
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

// clone gives a copy of the chunk that shares nothing with it.
func (c *Chunk) clone() *Chunk {
	d := &Chunk{fill: c.fill, glows: c.glows, custom: maps.Clone(c.custom)}
	if c.blocks != nil {
		b := *c.blocks
		d.blocks = &b
	}
	return d
}
