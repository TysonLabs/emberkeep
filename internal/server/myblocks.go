package server

import (
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The players' own blocks (My Blocks, #297). Each player has
// world.CustomSlots of them. Every player is told every block, so all see
// the same blocks; a block is placed only by its owner, and only while it
// is painted.

// paintBlock keeps a painted block in one of the player's slots, from any
// world, and tells everyone. A picture that is not one, or a name that is
// not one, changes nothing.
func (s *Server) paintBlock(p *player, slot int, b myblock.Block) {
	if slot < 0 || slot >= world.CustomSlots || b.Check() != nil {
		return
	}
	name, ok := CleanName(b.Name)
	if !ok {
		return
	}
	b.Name = name
	p.blocks[slot] = &b
	s.dirty = true
	s.tellEveryone(proto.MyBlock{Who: p.number, Slot: slot, Block: b})
}

// forgetBlock empties one of the player's slots and tells everyone. Blocks
// of it already placed stay, and look like an unpainted block.
func (s *Server) forgetBlock(p *player, slot int) {
	if slot < 0 || slot >= world.CustomSlots || p.blocks[slot] == nil {
		return
	}
	p.blocks[slot] = nil
	s.dirty = true
	s.tellEveryone(proto.MyBlock{Who: p.number, Slot: slot})
	p.emptyOnBar(proto.BarMyBlock, slot)
}

// mayUse reports whether the player may put the block down: any built-in
// block, and their own blocks that are painted.
func (s *Server) mayUse(p *player, b world.BlockID) bool {
	owner, slot, custom := b.CustomOf()
	if !custom {
		return true
	}
	return owner == p.number-1 && p.blocks[slot] != nil
}

// tellEveryone queues an event for every player who is here, in any world.
func (s *Server) tellEveryone(e proto.Event) {
	for _, o := range s.players {
		if o.here {
			o.out = append(o.out, e)
		}
	}
}

// toldBlocks adds to events a MyBlock for each painted block of every
// player, for a player who joins.
func (s *Server) toldBlocks(events []proto.Event) []proto.Event {
	for _, o := range s.players {
		for slot, b := range o.blocks {
			if b != nil {
				events = append(events, proto.MyBlock{Who: o.number, Slot: slot, Block: *b})
			}
		}
	}
	return events
}
