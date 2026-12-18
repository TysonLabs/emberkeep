package server

import (
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Blueprints (protocol 8): a player saves what is built in their workshop
// to one of build.Slots slots, and places copies of it with Stamp, on
// their land or in their workshop. Blueprints are saved with the world.

// setBlueprint keeps a blueprint in a slot, nil to empty it. It reports
// false for bytes that are not a blueprint.
func (p *player) setBlueprint(slot int, data []byte) bool {
	if data == nil {
		p.blueprints[slot], p.shapes[slot] = nil, nil
		return true
	}
	shape, err := build.ReadBlueprint(data)
	if err != nil || shape == nil {
		return false
	}
	p.blueprints[slot], p.shapes[slot] = data, shape
	return true
}

// toldBlueprints adds to events a Blueprint for each slot the player has
// filled.
func (p *player) toldBlueprints(events []proto.Event) []proto.Event {
	for slot, data := range p.blueprints {
		if data != nil {
			events = append(events, proto.Blueprint{Slot: slot, Data: data})
		}
	}
	return events
}

// saveBlueprint keeps what is built in the player's workshop in a slot.
// It is done only in the player's own workshop.
func (s *Server) saveBlueprint(p *player, slot int) {
	if workshopOwner(p.in) != p.number || slot < 0 || slot >= build.Slots {
		return
	}
	data := build.TakeBlueprint(s.workshops[p.number], workshop.Chunk)
	if !p.setBlueprint(slot, data) {
		return // a workshop chunk is always a blueprint: this does not happen
	}
	s.dirty = true
	p.out = append(p.out, proto.Blueprint{Slot: slot, Data: data})
}

// resendStamp gives the player every chunk a stamp's place touches, as it
// is now, so a game that stamped its own copy first is put right.
func (s *Server) resendStamp(p *player, w *world.World, shape *build.Shape, at [3]int, turn int) {
	size := shape.Size(((turn % 4) + 4) % 4)
	lo := [3]int{at[0] - size[0]/2, at[1], at[2] - size[2]/2}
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
