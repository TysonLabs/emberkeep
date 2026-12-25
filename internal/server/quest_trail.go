package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The trail of the wool and the way over the roofs (#473): a thing that leads
// a keeper on and grows (quest.Follow.Prop), lamps that are lit as a keeper
// comes to them (quest.Go.Lights), a slip that costs only time (quest.Go.Back)
// and the high lantern. Group B of docs/quests/needs-2.5.md owns this file.

const (
	slipFar     = 3.5  // a fall of more blocks than this is a slip: a jump goes up less
	slipWide    = 10.0 // and one who is farther off than this did not fall there
	lanternNear = 4.0  // how near one of the high lanterns a keeper must be
)

// questSlip is how far a keeper is along a way whose step takes them back
// when they slip. It is of the moment: after a restart they are at the last
// lamp that was lit.
type questSlip struct {
	quest string
	in    int
	at    int        // how many places of the way they are past
	foot  [3]float64 // where they last stood
	stood bool
}

// --- A thing that leads the way ---

// trailProp says how a thing is that leads the way or is lit on it, as step k
// has it, and whether it is there at all.
func (s *Server) trailProp(p *player, v questView, k int, use stepUse, scene string, e *proto.QuestProp, here *questSpot, ok *bool) bool {
	over := v.over(k)
	if use == propLit {
		if over || e.Spot <= v.q.Part(v.e, k).Count {
			e.State = proto.PropDone
		}
		return true
	}
	if e.Spot > 1 {
		return false
	}
	e.Look = grownLook(v, e.Prop)
	path := v.q.Steps[k].Follow.Path
	w := p.q.walk
	switch {
	case over:
		*here, *ok = s.questPlace(p, v.q, scene, path[len(path)-1])
		e.State = proto.PropDone
	case w != nil && w.key == v.key() && k == v.i:
		*here, *ok = questSpot{in: w.in, at: s.onFloor(w.in, w.pos, 5)}, true
		e.Yaw = w.yaw
	default:
		*here, *ok = s.questPlace(p, v.q, scene, path[max(0, v.q.Part(v.e, k).Count-1)])
	}
	e.Pos = here.at
	return true
}

// looksGrown is how many looks a thing has that grows as it leads the way.
const looksGrown = 3

// grownLook gives which of its looks a thing has that led the way, or leads it
// now: the way is as many equal parts as it has looks.
func grownLook(v questView, prop string) int {
	for k := range v.q.Steps[:v.i+1] {
		if use, _ := uses(&v.q.Steps[k], prop); use == propLed {
			if v.over(k) {
				return looksGrown - 1
			}
			return min(looksGrown-1, v.q.Part(v.e, k).Count*looksGrown/len(v.q.Steps[k].Follow.Path))
		}
	}
	return 0
}

// --- A way with slips ---

// slipWay gives the step whose way a keeper is on, its places in turn and how
// many are behind them: the step they look at, or the last before it in the
// same set piece, as they still stand on its roofs then.
func slipWay(v questView) (st *quest.Step, way []quest.Place, past int) {
	scene := v.q.SceneOf(v.i)
	for k := v.i; k >= 0; k-- {
		g := v.q.Steps[k].Go
		if k < v.i && (scene == "" || v.q.SceneOf(k) != scene) {
			break
		}
		if g == nil || !g.Back {
			continue
		}
		way = append(append(way, g.Through...), g.To)
		if past = len(way); k == v.i {
			past = min(v.e.Count, len(g.Through))
		}
		return &v.q.Steps[k], way, past
	}
	return nil, nil, 0
}

// startOf gives where a keeper comes into the set piece of their step: at the
// last lamp that was lit, else where its file says.
func startOf(c *questScene, v questView) quest.StageSpot {
	if _, way, past := slipWay(v); past > 0 {
		at := c.stage.At(*way[past-1].At)
		to := at
		if past < len(way) {
			to = *way[past].At
		} else if past > 1 {
			from := *way[past-2].At
			to = [3]float64{2*at[0] - from[0], at[1], 2*at[2] - from[2]} // on, the way they came
		}
		return quest.StageSpot{At: at, Yaw: math.Atan2(to[2]-at[2], to[0]-at[0]) * 180 / math.Pi}
	}
	return c.stage.StartFor(v.q, v.i)
}

// slips looks whether a keeper fell off the way of their step, and puts them
// back at the last of its places they were at. Nobody else goes anywhere, and
// what is lit stays lit. It says whether they are back.
func (s *Server) slips(p *player, v questView) bool {
	st, way, past := slipWay(v)
	if st == nil || p.down || p.settling {
		p.q.slip.stood = false
		return false
	}
	l := &p.q.slip
	if l.quest != v.q.ID || l.in != p.in {
		*l = questSlip{quest: v.q.ID, in: p.in, at: past}
	}
	scene := v.q.SceneOf(v.i)
	for i := past; i > l.at; i-- {
		if at, ok := s.questPlace(p, v.q, scene, way[i-1]); ok && at.in == p.in && isNear(p.pos, at.at, at.reach+1) {
			l.at = i
			break
		}
	}
	if l.stood && p.pos[1] < l.foot[1]-slipFar && flat(p.pos, l.foot) <= slipWide {
		to, ok := quest.StageSpot{}, false
		if l.at > 0 {
			var at questSpot
			at, ok = s.questPlace(p, v.q, scene, way[l.at-1])
			to.At, to.Yaw = at.at, p.yaw
			if next, is := s.questPlace(p, v.q, scene, way[min(l.at, len(way)-1)]); is && next.at != at.at {
				to.Yaw = math.Atan2(next.at[2]-at.at[2], next.at[0]-at.at[0])
			}
		} else if c := p.q.scene; c != nil {
			to, ok = c.stage.StartFor(v.q, v.i), true
			to.Yaw *= math.Pi / 180
		}
		l.stood = false
		if !ok {
			return false
		}
		s.putAt(p, to.At, to.Yaw)
		v.s = st // its words are said as small bubbles, whatever they do now
		s.sayMid(p, v, st.Slipped())
		return true
	}
	if s.onFoot(p) {
		l.foot, l.stood = p.pos, true
	}
	return false
}

// onFoot says whether a keeper stands on something, with any part of them.
func (s *Server) onFoot(p *player) bool {
	w := s.blocksOf(p.in)
	if w == nil {
		return false
	}
	y := int(math.Floor(p.pos[1] - 0.1))
	for _, dx := range [2]float64{-0.45, 0.45} {
		for _, dz := range [2]float64{-0.45, 0.45} {
			if w.At(int(math.Floor(p.pos[0]+dx)), y, int(math.Floor(p.pos[2]+dz))).Solid() {
				return true
			}
		}
	}
	return false
}

// --- The high lantern ---

// useHighLantern takes a keeper from the foot of the great stair to the
// wall-walk over the middle gate, or back, and says whether they were at one
// of the two lanterns. It is a way of light: no block changes, so nobody
// else's way is another one.
func (s *Server) useHighLantern(p *player) bool {
	if p.in != proto.Land || !s.land.HasKeep() || p.settling || s.questFightOf(p) != nil {
		return false
	}
	x, y, z := s.land.KeepOrigin()
	at := func(l quest.StageSpot) [3]float64 {
		return [3]float64{l.At[0] + float64(x), l.At[1] + float64(y), l.At[2] + float64(z)}
	}
	for i, l := range quest.HighLanterns {
		if !isNear(p.pos, at(l), lanternNear) {
			continue
		}
		to := quest.HighLanterns[1-i]
		sin, cos := math.Sincos(to.Yaw * math.Pi / 180)
		by := at(to)
		by[0], by[2] = by[0]+cos*1.5, by[2]+sin*1.5 // in front of it, not in it
		if p.q.hand != nil {
			s.dropThing(p)
		}
		s.putAt(p, by, to.Yaw*math.Pi/180)
		return true
	}
	return false
}
