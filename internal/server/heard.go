package server

import (
	"encoding/binary"
	"math"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What only a sound needs (protocol 29, #461): the server passes on what a
// keeper's body does and what they build. Of these only a jump (a quest's)
// and a dodge roll decide anything.

// motion tells the others that a player jumped, landed or started a dodge
// roll, and takes the roll for what it does (dodge.go).
func (s *Server) motion(p *player, r proto.Motion) {
	if r.What < 0 || r.What >= proto.Motions || !finite(r.Force) || p.down {
		return
	}
	if r.What == proto.MotionJump {
		s.questJump(p)
	}
	if r.What == proto.MotionRoll {
		s.dodgeRoll(p) // #635
	}
	s.tell(p, proto.Motioned{Who: p.number, What: r.What, Force: max(0, min(1, r.Force)), Pos: p.pos, At: s.now})
}

// hold tells the others that a player holds a skill's button, or lets go,
// which ends a held skill (#469: combat.Held).
func (s *Server) hold(p *player, r proto.Hold) {
	if r.On && (!p.fighting || p.down || !p.char.Hand.Built() || s.weaponOf(p.char.Hand).Blow(r.Skill, 0, fluidity.Tuned()) == nil || !s.onBar(p, r.Skill)) {
		return
	}
	if !r.On {
		s.letGo(p, r.Skill)
	}
	s.tell(p, proto.Holding{Who: p.number, Skill: r.Skill, On: r.On, At: s.now})
}

// built keeps what an edit of a player's did, for tellBuilt: a brush off
// the grid is several edits, and a chunk that waits to be sent must not
// have another event after it (sendChunk).
func (s *Server) built(p *player, r proto.Request, changed int, step build.Step) {
	b := proto.Built{Who: p.number, Count: p.built.Count + changed}
	switch r := r.(type) {
	case proto.Place:
		b.Block = r.Block
	case proto.PlacePiece:
		b.Block = r.Block
	case proto.PlaceFitting:
	case proto.Paint:
		b.What, b.Block = proto.BuiltPaint, r.Block
	case proto.Break, proto.BreakPiece, proto.TakeFitting, proto.Chip:
		b.What = proto.BuiltBreak
		if len(step.Cells) > 0 {
			// The block as it was: AppendCell's second number.
			id, _ := binary.Uvarint(step.Was[0][1:])
			b.Block = world.BlockID(id)
		}
	default: // a stamp, and a step undone or redone
		b.What = proto.BuiltStamp
	}
	if len(step.Cells) == 0 {
		return
	}
	lo, hi := step.Cells[0], step.Cells[0]
	for _, c := range step.Cells {
		for i := range c {
			lo[i], hi[i] = min(lo[i], c[i]), max(hi[i], c[i])
		}
	}
	for i := range b.Pos {
		b.Pos[i] = float64(lo[i]+hi[i]+1) / 2
	}
	p.built = b
}

// tellBuilt tells the others what each player built since the last Tick,
// as one.
func (s *Server) tellBuilt() {
	for _, p := range s.players {
		if p.built.Count > 0 {
			s.tell(p, p.built)
			p.built = proto.Built{}
		}
	}
}

// ends notes on a shot what it ends on, for its ShotEnded.
func (f *shot) ends(hit, thing int, block world.BlockID) {
	f.hitOn = proto.ShotEnded{Hit: hit, Thing: thing, Block: block}
}

// blockFrom gives the solid block a shot that goes along dir met at at: the
// one just past that place.
func blockFrom(w *world.World, at, dir [3]float64) world.BlockID {
	var c [3]int
	for i := range c {
		c[i] = int(math.Floor(at[i] + dir[i]*1e-6))
	}
	if !world.InWorld(c[0], c[1], c[2]) {
		return world.Air
	}
	return w.At(c[0], c[1], c[2])
}
