package server

import (
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Blueprints (protocol 8): a player saves what is built in their workshop
// to one of build.Slots slots, and places copies of it with Stamp, on
// their land or in their workshop. DeleteBlueprint empties a slot
// (protocol 10). Blueprints are saved with the world, and so is what is
// built in each workshop (save form 3, #296).

// setBlueprint keeps a blueprint in a slot, with its name, or empties the
// slot for nil data. It reports false for bytes that are not a blueprint,
// or a name that is not one as CleanName keeps it.
func (p *player) setBlueprint(slot int, name string, data []byte) bool {
	if data == nil {
		p.blueprints[slot], p.shapes[slot], p.names[slot] = nil, nil, ""
		return true
	}
	if clean, ok := CleanName(name); !ok || clean != name {
		return false
	}
	shape, err := build.ReadBlueprint(data)
	if err != nil || shape == nil {
		return false
	}
	p.blueprints[slot], p.shapes[slot], p.names[slot] = data, shape, name
	return true
}

// toldBlueprints adds to events a Blueprint for each slot the player has
// filled.
func (p *player) toldBlueprints(events []proto.Event) []proto.Event {
	for slot, data := range p.blueprints {
		if data != nil {
			events = append(events, proto.Blueprint{Slot: slot, Name: p.names[slot], Data: data})
		}
	}
	return events
}

// saveBlueprint keeps what is built in the player's workshop in a slot,
// named as CleanName keeps the name. It is done only in the player's own
// workshop, and not with a name that is not one. An empty workshop saves
// nothing: only deleteBlueprint empties a slot (protocol 10).
func (s *Server) saveBlueprint(p *player, slot int, name string) {
	if workshopOwner(p.in) != p.number || slot < 0 || slot >= build.Slots {
		return
	}
	data := build.TakeBlueprint(s.workshops[p.number], workshop.Chunk)
	if data == nil {
		// The game may have emptied its copy of the slot while it waited:
		// tell it what the slot still holds.
		p.out = append(p.out, proto.Blueprint{Slot: slot, Name: p.names[slot], Data: p.blueprints[slot]})
		return
	}
	name, ok := CleanName(name)
	if !ok {
		p.out = append(p.out, proto.Blueprint{Slot: slot, Name: p.names[slot], Data: p.blueprints[slot]})
		return
	}
	if !p.setBlueprint(slot, name, data) {
		return // a workshop chunk is always a blueprint: this does not happen
	}
	s.dirty = true
	p.out = append(p.out, proto.Blueprint{Slot: slot, Name: p.names[slot], Data: data})
}

// loadBlueprint puts a blueprint back in the player's workshop, in place
// of what is built there, so it can be changed and saved again. It is done
// only in the player's own workshop, from a filled slot, and not while a
// solid block of it would be in the player's body.
func (s *Server) loadBlueprint(p *player, slot int) {
	if workshopOwner(p.in) != p.number || slot < 0 || slot >= build.Slots || p.shapes[slot] == nil {
		return
	}
	w, c := s.workshops[p.number], workshop.Chunk
	before := s.roomBytes(p.number)
	if p.shapes[slot].InTheWay(roomShape(before), c, s.bodies(p.in)...) {
		p.out = append(p.out, proto.StepAside{})
		return
	}
	if w.LoadChunk(c[0], c[1], c[2], p.blueprints[slot]) != nil {
		return // a blueprint was read when it was kept: this does not happen
	}
	// Loading is a step of its own, to undo.
	p.history.push(before)
	p.history.open = false
	s.dirty = true // the workshop's build is saved with the world
	// The workshop is the player's alone: only they see it change.
	p.out = sendChunk(p.out, proto.Chunk{At: c, Data: w.AppendChunk(nil, c[0], c[1], c[2])})
}

// deleteBlueprint empties one of the player's blueprint slots, from any
// world. An empty slot stays empty and nothing is saved again.
func (s *Server) deleteBlueprint(p *player, slot int) {
	if slot < 0 || slot >= build.Slots || p.blueprints[slot] == nil {
		return
	}
	p.setBlueprint(slot, "", nil)
	s.dirty = true
	p.out = append(p.out, proto.Blueprint{Slot: slot})
	p.emptyOnBar(proto.BarBlueprint, slot)
}

// renameBlueprint gives a filled slot a new name, as CleanName keeps it,
// from any world. A name that is not one changes nothing.
func (s *Server) renameBlueprint(p *player, slot int, name string) {
	if slot < 0 || slot >= build.Slots || p.blueprints[slot] == nil {
		return
	}
	name, ok := CleanName(name)
	if !ok {
		return
	}
	if name != p.names[slot] {
		p.names[slot] = name
		s.dirty = true
	}
	p.out = append(p.out, proto.Blueprint{Slot: slot, Name: name, Data: p.blueprints[slot]})
}

// duplicateBlueprint copies a filled slot into the player's first empty
// slot, under the same name, from any world. With no empty slot nothing is
// done.
func (s *Server) duplicateBlueprint(p *player, slot int) {
	if slot < 0 || slot >= build.Slots || p.blueprints[slot] == nil {
		return
	}
	to := FirstEmpty(p.shapes[:])
	if to < 0 {
		return
	}
	// A blueprint's bytes are never changed once made: they may be shared.
	p.blueprints[to], p.shapes[to], p.names[to] = p.blueprints[slot], p.shapes[slot], p.names[slot]
	s.dirty = true
	p.out = append(p.out, proto.Blueprint{Slot: to, Name: p.names[to], Data: p.blueprints[to]})
}

// FirstEmpty gives the first empty slot of a player's blueprints, or -1.
// The game uses it too, to say where a copy goes.
func FirstEmpty[T any](slots []*T) int {
	for i, v := range slots {
		if v == nil {
			return i
		}
	}
	return -1
}

// resendStamp gives the player every chunk a stamp's place touches, as it
// is now, so a game that stamped its own copy first is put right.
func (s *Server) resendStamp(p *player, w *world.World, shape *build.Shape, at [3]int, turn int) {
	size := shape.Size(((turn % 4) + 4) % 4)
	lo := [3]int{at[0] - size[0]/2, at[1], at[2] - size[2]/2}
	if size == [3]int{1, 1, 1} {
		s.resend(p, w, lo, 1)
		return
	}
	seen := map[[3]int]bool{}
	for y := lo[1] - 1; y <= lo[1]+size[1]; y += 1 {
		for z := lo[2] - 1; z <= lo[2]+size[2]; z++ {
			for x := lo[0] - 1; x <= lo[0]+size[0]; x++ {
				if !world.InWorld(x, y, z) {
					continue
				}
				c := [3]int{x / world.ChunkSize, y / world.ChunkSize, z / world.ChunkSize}
				if !seen[c] {
					seen[c] = true
					p.out = sendChunk(p.out, proto.Chunk{At: c, Data: w.AppendChunk(nil, c[0], c[1], c[2])})
				}
			}
		}
	}
}
