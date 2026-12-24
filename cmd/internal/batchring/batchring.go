// Package batchring gives the flat shapes a program draws a ring of
// buffers on the graphics card, in place of raylib's single one.
//
// raylib queues rl.DrawTriangle3D, rl.Begin and the like, and sends the
// queue with every change of blending, depth or shader (a flush). It
// writes each queue into the same buffer. When an earlier flush of the
// frame is still to be drawn from that buffer, the driver has to break off
// or wait. On a Mac four players casting over two telegraphs cost 4 ms a
// frame that way, in a small window as in a large one, and the Effects
// setting saved almost none of it: it draws less, in as many flushes
// (docs/skills.md, "What effects cost").
//
// With a ring each flush writes a buffer that nothing is drawn from any
// more. raylib steps through the ring by itself.
package batchring

import (
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	// Buffers is how many buffers the ring has. It must be more than the
	// flushes of a frame, and best more than those of the frames the card
	// has still to draw (Flushes).
	Buffers = 192
	// Quads is how many quads one buffer holds. raylib flushes by itself
	// when it is full, into the next. A buffer takes about 340 KB with its
	// copy in memory at this size.
	Quads = 1024
)

// Ring is the buffers in use.
type Ring struct {
	batch *rl.RenderBatch
	pin   runtime.Pinner // raylib keeps the pointer to batch
	last  int32
}

// Use makes the ring and has raylib draw with it. The window must be
// open. Without a graphics card to put it on, raylib keeps its own buffer.
func Use() *Ring {
	b := rl.LoadRenderBatch(Buffers, Quads)
	r := &Ring{}
	if b.VertexBuffer == nil {
		return r
	}
	r.batch = &b
	r.pin.Pin(r.batch)
	rl.SetRenderBatchActive(r.batch)
	return r
}

// Close gives raylib its own buffer back and takes the ring off the card.
// Call it before the window closes.
func (r *Ring) Close() {
	if r.batch == nil {
		return
	}
	rl.SetRenderBatchActive(nil) // sends what is queued first
	rl.UnloadRenderBatch(*r.batch)
	r.pin.Unpin()
	r.batch = nil
}

// Flushes gives how many flushes there were since it was last called.
// Called once a frame, it is the frame's: it can count to Buffers - 1.
func (r *Ring) Flushes() int {
	if r.batch == nil {
		return 0
	}
	now := r.batch.CurrentBuffer
	n := stepped(r.last, now)
	r.last = now
	return n
}

// stepped is how many places round the ring it is from one to another.
func stepped(from, to int32) int { return int((to - from + Buffers) % Buffers) }
