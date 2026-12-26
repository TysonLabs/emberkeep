package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The keeper's own body in a fight (#635): the untouchable middle of a
// dodge roll, and a melee hit in the fall of a jump. The game moves the
// body and the server believes where it says it is, but the server alone
// decides what a roll or a jump is worth. The numbers are in the roll and
// jump_crit blocks of data/movement/fluidity.json.

// rollSlack is how much sooner than physics.RollGap after the last dodge
// roll the next may be heard, in seconds: the word of one may take that
// much longer on its way than the word of the next.
const rollSlack = 0.2

// dodgeRoll takes a dodge roll that starts now. One that comes too soon
// after the last gives no untouchable middle, and nothing else happens to
// it: the keeper's body rolls all the same.
func (s *Server) dodgeRoll(p *player) {
	s.unblock(p)
	s.delveRoll(p) // each roll counts for Brave and bold (#325), also one that cancels nothing
	if p.hasRolled && s.now-p.rolled < physics.RollGap-rollSlack {
		return
	}
	w := s.blocksOf(p.in)
	if w == nil || !physics.CanRoll(w, p.pos, s.onSolid(p, p.pos)) {
		return
	}
	p.rolled, p.hasRolled = s.now, true
}

// untouchable says whether a player is in the middle of a dodge roll at a
// moment, where no attack touches them.
func (p *player) untouchable(at float64) bool {
	r := fluidity.Tuned().Roll
	from := p.rolled + r.UntouchableStartMS/1000
	return p.hasRolled && at >= from && at < from+r.UntouchableMS/1000
}

// leap is a player's way through the air, from what their game says of
// where they are. A body that never stood since it was put somewhere, or
// that came out of water, has none.
type leap struct {
	stood  bool    // they stood on the ground since: from is good
	from   float64 // how high the ground was that they stood on last
	off    bool    // they are off it
	offAt  float64 // since when, by the server's time
	top    float64 // the highest they were since
	falls  bool    // their last word took them down
	toldAt float64 // when that was
}

const (
	// leapStale is how old the last word of where a falling player is may
	// be, in seconds: a game says it every 0.05 s.
	leapStale = 0.25
	// leapSlack is how much longer or shorter than it was a jump may look
	// by when its words came, in seconds.
	leapSlack = 0.15
	// leapOver is how much higher than a jump's own way a body may be, in
	// blocks.
	leapOver = 0.1
)

// leaps follows a player through the air, as their game says they are at a
// place now. It comes before p.pos changes.
func (s *Server) leaps(p *player, pos [3]float64) {
	l := &p.leap
	defer func() { l.toldAt = s.now }()
	w := s.blocksOf(p.in)
	if w == nil {
		*l = leap{}
		return
	}
	ground, water := physics.Stands(w, pos)
	switch {
	case water || s.onSolid(p, pos):
		*l = leap{}
	case ground:
		*l = leap{stood: true, from: pos[1]}
	case l.stood:
		if !l.off {
			l.off, l.offAt, l.top = true, s.now, pos[1]
		}
		l.top = math.Max(l.top, pos[1])
		l.falls = pos[1] < p.pos[1]
	}
}

// onSolid says whether a player at a place stands on a raised thing, or is
// carried up by one: in their game it may still be on its way.
func (s *Server) onSolid(p *player, pos [3]float64) bool {
	for _, o := range s.parts.solids {
		area := o.area
		area.At[1] = pos[1]
		if o.in == p.in && s.now >= o.from && s.now < o.until && pos[1] <= o.area.At[1]+o.height+leapOver && area.Inside(pos, physics.HalfWidth) {
			return true
		}
	}
	return false
}

// jumpFalls says whether a player falls from a jump at the hit. They went up by
// more than a step and come down, no later than a jump of physics would: a
// step down, a fall off a ledge and a body held in the air are none. The
// words come late or early, so the jump may look leapSlack longer or
// shorter.
func (s *Server) jumpFalls(p *player, at float64) bool {
	l := p.leap
	if !l.off || !l.falls || at < l.toldAt || at-l.toldAt > leapStale || at-l.offAt < physics.JumpRise-leapSlack || !(l.top > l.from+physics.StepHeight) {
		return false
	}
	t := math.Max(physics.JumpRise, l.toldAt-l.offAt-leapSlack)
	return p.pos[1] <= l.from+physics.JumpHeight(t)+leapOver
}

// critical gives the harm of a player's melee hit at its landing time, and what
// kind of critical hit it is: proto.CritJump in the fall of a jump, else
// proto.CritNone. The counter after a perfect parry goes before both.
func (s *Server) critical(p *player, harm int, at float64) (int, int) {
	if harm > 0 && p.char.Hand == progress.SwordShield && at < p.block.counter {
		return int(math.Round(float64(harm) * fluidity.Tuned().Block.CounterHarmFactor)), proto.CritCounter
	}
	return s.jumpCritical(p, harm, at)
}

// A circle skill can land a jump strike, but never a counter.
func (s *Server) jumpCritical(p *player, harm int, at float64) (int, int) {
	f := fluidity.Tuned().JumpCrit.HarmFactor
	if harm <= 0 || f <= 1 || !s.jumpFalls(p, at) {
		return harm, proto.CritNone
	}
	return int(math.Round(float64(harm) * f)), proto.CritJump
}
