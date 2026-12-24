package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The straw keepers (#484): a row of friends made of straw in the training
// grounds, one for each skill that lies or stands on the ground and is the
// first of a mix. Whoever stands by one asks with Touch, and it does its skill in
// front of itself, as theirs, so that one player can find every mix. A
// straw keeper is also a hurt friend for an arrow that carries a mend.
// They stand aside while a Sparring run goes on.

const (
	strawFar   = 10.5 // how far from the middle they stand, in blocks
	strawApart = 12 * math.Pi / 180
	strawAhead = 4.5 // how far in front of it a straw keeper puts a circle, in blocks
	// StrawReach is how near a player stands to ask one, in blocks.
	StrawReach = 3.0
	strawRest  = 3.0 // seconds before one does its skill again
	// strawIDs is the first one's ID, far above what a world counts to. How
	// many there are then never moves the ID of a creature, which says the
	// way it wanders: one more mix changes no fight.
	strawIDs = 1 << 30
	// strawIDsOnce is how many IDs they took when they were counted with the
	// rest. They are still left out: the Twists' balance was measured so
	// (TestThrowingAxesBalanceOfTheTwists).
	strawIDsOnce = 7
)

// strawSize is how big one is: across, high and deep.
var strawSize = [3]float64{0.9, 2.3, 0.9}

// straw is one straw keeper.
type straw struct {
	said  proto.Laid
	skill *combat.Skill
	next  float64 // when it may do its skill again
}

// openStraws stands the straw keepers in the training grounds: an arc
// beside where a player arrives, each facing the middle.
func (s *Server) openStraws() {
	s.mixes.straws = nil
	s.lastID += strawIDsOnce
	for _, m := range s.mixTable() {
		if m.Within > 0 {
			continue
		}
		f, _ := progress.TypeByID(m.First.Weapon)
		w := combat.Of(f)
		for n := 1; n <= len(w.Skills); n++ {
			if k := &w.Skills[n-1]; m.First.Is(f, k) && !s.strawHas(f, n) {
				s.mixes.straws = append(s.mixes.straws, &straw{skill: k, said: proto.Laid{ID: strawIDs + len(s.mixes.straws), What: proto.LaidStandIn, Type: f, Skill: n, Size: strawSize, Until: math.MaxFloat32}})
			}
		}
	}
	for i, o := range s.mixes.straws {
		sin, cos := math.Sincos(math.Pi + strawApart*(float64(i)-float64(len(s.mixes.straws)-1)/2))
		o.said.Pos = [3]float64{groundsDummy[0] + strawFar*cos, groundsFloor, groundsDummy[2] + strawFar*sin}
		o.said.Yaw = math.Atan2(-sin, -cos)
	}
}

func (s *Server) strawHas(f progress.Type, n int) bool {
	for _, o := range s.mixes.straws {
		if o.said.Type == f && o.said.Skill == n {
			return true
		}
	}
	return false
}

// tellStraws tells a player who came to the training grounds of them.
func (s *Server) tellStraws(p *player) {
	if p.in != proto.Grounds {
		return
	}
	for _, o := range s.mixes.straws {
		p.out = append(p.out, o.said)
	}
}

// askStraw lets a player ask the straw keeper they stand by for its skill. It
// is the plain skill, with no levels or gear in it.
func (s *Server) askStraw(p *player, id int) {
	if p.in != proto.Grounds || p.down || s.spar != nil {
		return
	}
	for _, o := range s.mixes.straws {
		if o.said.ID != id || s.now < o.next || !(dist3(p.pos, o.said.Pos) <= StrawReach) {
			continue
		}
		o.next = s.now + strawRest
		sin, cos := math.Sincos(o.said.Yaw)
		at := o.said.Pos
		if sp := o.skill.Spot; sp == nil || !sp.AtSelf && sp.Strip == nil {
			at[0], at[2] = at[0]+cos*strawAhead, at[2]+sin*strawAhead
			if sp != nil && sp.Sleep != nil {
				at = groundsDummy // somebody has to nod off (#469: Tucked In)
			}
		}
		s.seesSkill(p, o.said.Type, o.said.Skill)
		b := blow{skill: o.skill, n: o.said.Skill, family: o.said.Type, point: at, yaw: o.said.Yaw, lands: s.now}
		if r := o.skill.Raise; r != nil { // #469: Up You Go, Hold the Line
			was := p.pos
			if r.Ahead > 0 { // it goes up before the straw keeper, not before who asks
				p.pos = [3]float64{at[0] - cos*r.Ahead, at[1], at[2] - sin*r.Ahead}
			}
			s.raiseSolid(p, b)
			p.pos = was
			continue
		}
		s.placeAt(p, b, at)
	}
}
