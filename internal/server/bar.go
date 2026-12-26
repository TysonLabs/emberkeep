package server

import (
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Each player's build bar (#311, protocol 11): 8 slots, each empty or
// holding a built-in block, one of the player's own blocks, one of their
// blueprints or one of the Keep's free pieces (#637). It is saved with the world (save form 5). A slot never names
// an empty blueprint or own block slot: one is emptied on the bar when it
// is emptied, so a blueprint or block saved there later does not appear on
// the bar by itself.

// barSlotOK reports whether a slot is one a bar may hold at all: a known
// kind with an index in range. Whether the slot it names is filled is
// another question (keptBar).
func barSlotOK(b proto.BarSlot) bool {
	switch b.Kind {
	case proto.BarEmpty:
		return b.Index == 0
	case proto.BarBlock:
		return b.Index >= 0 && b.Index < len(build.Palette)
	case proto.BarMyBlock:
		return b.Index >= 0 && b.Index < world.CustomSlots
	case proto.BarBlueprint:
		return b.Index >= 0 && b.Index < build.Slots || keepplan.Free(b.Index) != nil
	case proto.BarFitting:
		c, err := fitting.Shipped()
		return err == nil && b.Index > 0 && b.Index < int(world.FittingEnd) && c.Spec(world.FittingID(b.Index)) != nil
	}
	return false
}

// keptBar is bar as the player may keep it: a slot that names an empty
// blueprint or own block slot is empty. Every slot must be barSlotOK.
func (p *player) keptBar(bar [proto.BarSlots]proto.BarSlot) [proto.BarSlots]proto.BarSlot {
	for i, b := range bar {
		switch {
		case b.Kind == proto.BarMyBlock && p.blocks[b.Index] == nil,
			b.Kind == proto.BarBlueprint && b.Index < build.Slots && p.blueprints[b.Index] == nil:
			bar[i] = proto.BarSlot{}
		}
	}
	return bar
}

// setBar keeps a SetBar's slots as the player's bar, from any world. A bar
// with a slot that is not one changes nothing; a slot naming an empty
// blueprint or own block slot is kept empty. When what is kept is not
// what was asked, the game is told the bar, with the request's Seq.
func (s *Server) setBar(p *player, seq int, bar [proto.BarSlots]proto.BarSlot) {
	p.barSeq = seq
	asked := bar
	for _, b := range bar {
		if !barSlotOK(b) {
			p.out = append(p.out, proto.Bar{Seq: seq, Slots: p.bar})
			return
		}
	}
	bar = p.keptBar(bar)
	if bar != p.bar {
		p.bar = bar
		s.dirty = true
	}
	if bar != asked {
		p.out = append(p.out, proto.Bar{Seq: seq, Slots: bar})
	}
}

// emptyOnBar empties every slot of the player's bar that holds the
// blueprint or own block of kind in slot, which has just been emptied, and
// tells the player's game when one was.
func (p *player) emptyOnBar(kind proto.BarKind, slot int) {
	changed := false
	for i, b := range p.bar {
		if b.Kind == kind && b.Index == slot {
			p.bar[i] = proto.BarSlot{}
			changed = true
		}
	}
	if changed {
		p.out = append(p.out, proto.Bar{Seq: p.barSeq, Slots: p.bar})
	}
}
