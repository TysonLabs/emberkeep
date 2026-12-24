package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The creatures of a quest: a defeat step's, the waves of a protect step and
// those of a scene. They are a run of their own, in the world the step is in,
// and only the keepers in it see them, are hurt by them and may hurt them: a
// keeper on another step who stands there sees an empty meadow. They are as
// strong as the lowest of those keepers can take, and give no XP and drop
// nothing, for the quest does.
//
// Nobody can lose: who is down gets up by themselves, and what was calmed
// stays calmed, through a rest at home and a restart as well.

const (
	fightNear  = 8.0  // a fight begins with a keeper this near its place, past its reach
	fightFar   = 24.0 // and a keeper this far out of it has left it
	fightQuiet = 10.0 // it is over when nobody was near for so long
	fightMost  = 6    // the most creatures out at once
	fightRest  = 1.5  // seconds between two waves
	fightKeep  = 4.0  // how far out of the place its creatures may go
)

// questFight is what a run of a quest's creatures has.
type questFight struct {
	q      *quest.Quest
	step   *quest.Step
	i      int
	at     [3]float64
	within float64
	spots  [][3]float64 // where they come up, if the scene says
	list   []quest.Foe  // one for each creature of this wave
	next   int          // the next of them to come
	wave   int
	rest   float64 // nobody comes before this
	level  int
	mended map[int]bool // the spots of the scene's thirsty things that are glad (#468)
	halfTo bool         // half of its creatures' health is gone, and that was said
}

// foesOf gives the creatures of a step, a wave for each time they come: one
// for all but a protect step. None is a step with no fight.
func foesOf(st *quest.Step) [][]quest.Foe {
	switch {
	case st.Defeat != nil:
		return [][]quest.Foe{st.Defeat.Foes}
	case st.Protect != nil:
		return st.Protect.Waves
	case st.Scene != nil && len(st.Scene.Foes) > 0:
		return [][]quest.Foe{st.Scene.Foes}
	}
	return nil
}

func oneByOne(fs []quest.Foe) []quest.Foe {
	var out []quest.Foe
	for _, f := range fs {
		for range f.Count {
			out = append(out, f)
		}
	}
	return out
}

// questFightOf gives the run of a quest's creatures a keeper is in, or nil.
func (s *Server) questFightOf(p *player) *run {
	for _, r := range s.questFights {
		if r.has(p) {
			return r
		}
	}
	return nil
}

// fightPlace gives where the creatures of a step are for a keeper.
func (s *Server) fightPlace(p *player, v questView) (questSpot, bool) {
	scene := v.q.SceneOf(v.i)
	switch {
	case v.s.Defeat != nil:
		return s.questPlace(p, v.q, scene, v.s.Defeat.At)
	case v.s.Protect != nil:
		return s.questPlace(p, v.q, scene, v.s.Protect.At)
	case v.s.Scene != nil:
		c := p.q.scene
		if c == nil || c.quest != v.q.ID || c.id != scene {
			return questSpot{}, false
		}
		size := c.stage.Size
		mid := [3]float64{float64(size[0]) / 2, c.stage.Start.At[1], float64(size[2]) / 2}
		return questSpot{in: c.in, at: mid, reach: float64(max(size[0], size[2]))/2 - fightKeep}, true
	}
	return questSpot{}, false
}

// holder says whether a keeper is on the step of a fight themselves.
func (f *questFight) holder(p *player) bool {
	e, ok := p.journal.Quest(f.q.ID)
	return ok && !e.Done && e.Step == f.step.ID
}

// left gives the least that any keeper of a fight has done of its step, or
// false when it is done for all.
func (r *run) left() (int, bool) {
	least, any := 0, false
	for _, p := range r.players {
		if !r.quest.holder(p) {
			continue
		}
		if e, _ := p.journal.Quest(r.quest.q.ID); !any || e.Count < least {
			least, any = e.Count, true
		}
	}
	return least, any
}

// load brings a fight to where the keepers are in their step.
func (f *questFight) load(count int) {
	waves := foesOf(f.step)
	if f.step.Protect != nil {
		f.wave = min(count, len(waves)-1)
		f.list, f.next = oneByOne(waves[f.wave]), 0
		return
	}
	f.list = oneByOne(waves[0])
	f.next = min(count, len(f.list))
	if f.dodging() {
		f.next = 0 // they come again until they were dodged often enough
	}
}

// questFightTick moves the fights of the quests on: who is in them, who comes
// out, and whether they are over.
func (s *Server) questFightTick() {
	for _, p := range s.players {
		if p.here && !p.down && s.questFightOf(p) == nil {
			s.joinFight(p)
		}
	}
	for _, r := range slices.Clone(s.questFights) {
		s.fightOn(r)
	}
}

// joinFight takes a keeper into the fight of their step, if they are near:
// that of a friend, or a new one.
func (s *Server) joinFight(p *player) {
	if s.sparring(p) || inDungeon(p.in) || workshopOwner(p.in) > 0 {
		return
	}
	for _, r := range s.questFights {
		f := r.quest
		if r.in != p.in || !isNear(p.pos, f.at, f.within+fightNear) || !slices.ContainsFunc(r.players, func(o *player) bool { return slices.Contains(partyOf(p), o) }) {
			continue
		}
		// A friend on the step, or one who did the quest and lends a hand.
		if f.holder(p) || p.journal.Done(f.q.ID) {
			s.intoFight(p, r)
			return
		}
	}
	v, ok := s.current(p)
	if !ok || v.of != p || foesOf(v.s) == nil {
		return
	}
	at, ok := s.fightPlace(p, v)
	if !ok || at.in != p.in || !isNear(p.pos, at.at, at.reach+fightNear) {
		return
	}
	f := &questFight{q: v.q, step: v.s, i: v.i, at: at.at, within: at.reach, rest: s.now}
	if c := p.q.scene; c != nil {
		f.spots = c.stage.Foes
	}
	f.load(v.e.Count)
	r := &run{in: p.in, quest: f, ticked: s.now}
	s.questFights = append(s.questFights, r)
	s.intoFight(p, r)
}

func (s *Server) intoFight(p *player, r *run) {
	r.players = append(r.players, p)
	slices.SortFunc(r.players, func(a, b *player) int { return a.number - b.number })
	r.quest.level = 0 // counted again
	for _, t := range r.foes {
		p.out = append(p.out, t.said())
	}
	if p.inWard == nil {
		p.resetVitals()
		s.tellIn(p.in, nil, p.vitals())
	}
	if c := p.q.scene; c != nil && c.phase != 1 {
		c.phase = 1
		s.tellScene(c, s.now, 0)
	}
}

// outOfFight takes a keeper out of a fight: they walked off, it is over, or
// they left the world. They are up and whole.
func (s *Server) outOfFight(p *player, r *run) {
	r.players = slices.DeleteFunc(r.players, func(o *player) bool { return o == p })
	for _, t := range r.foes {
		if t.brain.target == p {
			t.brain.target = nil
		}
	}
	if !p.here {
		return
	}
	for _, t := range r.foes {
		p.out = append(p.out, proto.Vanished{ID: t.id, At: s.now})
	}
	s.untaunt(p)
	if p.inWard != nil {
		return // the ward has them
	}
	wasDown := p.down
	p.resetVitals()
	if wasDown {
		p.safeUntil = s.now + s.revive().Safe
		s.tellIn(p.in, nil, proto.Up{Who: p.number, Pos: p.pos, Yaw: p.yaw, Health: p.health, SafeUntil: p.safeUntil})
	}
	s.tellIn(p.in, nil, p.vitals())
}

// leaveFight takes a keeper out of the fight they are in, if there is one.
func (s *Server) leaveFight(p *player) {
	r := s.questFightOf(p)
	if r == nil {
		return
	}
	s.outOfFight(p, r)
	if len(r.players) == 0 {
		s.endFight(r)
	}
}

func (s *Server) endFight(r *run) {
	for _, p := range slices.Clone(r.players) {
		s.outOfFight(p, r)
	}
	for _, t := range r.foes {
		s.removeThing(t)
	}
	r.foes = nil
	s.questFights = slices.DeleteFunc(s.questFights, func(o *run) bool { return o == r })
}

// fightOn moves one fight on to now.
func (s *Server) fightOn(r *run) {
	f := r.quest
	s.rise(r)
	for _, p := range slices.Clone(r.players) {
		stays := p.here && p.in == r.in && !s.sparring(p) && isNear(p.pos, f.at, f.within+fightFar) && (f.holder(p) || p.journal.Done(f.q.ID))
		if !stays {
			s.outOfFight(p, r)
		}
	}
	count, on := r.left()
	if !on {
		s.endFight(r)
		return
	}
	s.questHalf(r) // #468
	if len(r.foes) == 0 && f.next >= len(f.list) {
		// All that came are calm, and somebody has more to do: one who came
		// late, or the next wave.
		f.load(count)
		if f.dodging() {
			f.rest = s.now + fightRest
		}
		if f.next >= len(f.list) {
			f.next = 0
		}
	}
	if s.now < f.rest || s.now < r.calm {
		return
	}
	for f.next < len(f.list) && len(r.foes) < fightMost {
		s.questFoe(r, f.list[f.next], f.next)
		f.next++
	}
}

// questFoe brings one creature of a quest out, where it can stand.
func (s *Server) questFoe(r *run, foe quest.Foe, i int) {
	f, tier := r.quest, s.tier()
	id := foe.Kind
	kind, ok := kindNumbers[id]
	if _, there := tier.Enemies[id]; !ok || !there || id == dungeon.NatureElemental {
		// A kind that is not in the game, or fights by rules of its own,
		// would leave a quest without an end.
		id, kind = dungeon.Sproutling, proto.Sproutling
	}
	if f.level == 0 {
		for _, p := range r.players {
			if f.level == 0 || p.char.Level < f.level {
				f.level = p.char.Level
			}
		}
		f.level = max(1, f.level)
	}
	n := tier.Enemies[id]
	more, harm := tier.Band(f.level)
	party := s.wardRules().PartyHealth
	health := max(1, int(math.Round(float64(n.Health)*more*party[max(1, min(len(r.players), len(party)))-1]*max(1, foe.Tough))))
	at := s.foeSpot(r, i)
	s.lastID++
	t := &thing{
		in: r.in, id: s.lastID, kind: kind, pos: at, yaw: math.Atan2(f.at[2]-at[2], f.at[0]-at[0]),
		health: health, most: health, girth: foes[kind].girth, since: s.now, run: r, power: harm, level: f.level,
		brain: &brain{at: s.now + sparCue, turn: float64(1 - 2*(i%2)), harm: n.Harm, speed: n.Speed, reach: n.Range, wait: n.Wait},
	}
	s.things = append(s.things, t)
	r.foes = append(r.foes, t)
	s.tellOf(r, t.said())
}

// foeSpot gives where the i-th creature comes up: at the scene's own places,
// else round the middle on a floor a keeper can come to as well.
func (s *Server) foeSpot(r *run, i int) [3]float64 {
	f := r.quest
	if len(f.spots) > 0 {
		return s.onFloor(r.in, f.spots[i%len(f.spots)], 4)
	}
	far := max(2.5, min(f.within*0.6, 9))
	for try := range 12 {
		if to, ok := s.stepTo(r.in, s.onFloor(r.in, f.at, 12), float64(i)*2.4+float64(try)*0.6, far); ok {
			return to
		}
	}
	return s.onFloor(r.in, f.at, 12)
}

// questCalm is a creature of a quest beaten: it counts for every keeper in
// the fight who is on the step.
func (s *Server) questCalm(r *run, t *thing) {
	f := r.quest
	r.foes = slices.DeleteFunc(r.foes, func(o *thing) bool { return o == t })
	waveOver := f.step.Protect != nil && len(r.foes) == 0 && f.next >= len(f.list)
	v := questView{q: f.q, i: f.i, s: f.step}
	for _, p := range slices.Clone(r.players) {
		e, _ := p.journal.Quest(f.q.ID)
		switch {
		case !f.holder(p):
		case waveOver && e.Count == f.wave:
			s.apply(p, p, v, quest.Did{What: quest.DidWave})
		case f.step.Protect == nil:
			s.apply(p, p, v, quest.Did{What: quest.DidCalm, N: 1})
		}
	}
	if waveOver {
		f.rest = s.now + fightRest
	}
}

// questCounts counts a creature of the world or of a dungeon that was beaten
// for the keepers who are to calm that kind there: nobody has to look for the
// right one of two that are the same.
func (s *Server) questCounts(r *run, t *thing) {
	if r == nil || r.quest != nil || r == s.spar {
		return
	}
	for _, p := range slices.Clone(r.players) {
		for _, v := range s.views(p) {
			if v.of != p || v.s.Defeat == nil {
				continue
			}
			same := slices.ContainsFunc(v.s.Defeat.Foes, func(f quest.Foe) bool {
				return f.Name == "" && kindNumbers[f.Kind] == t.kind
			})
			if !same {
				continue
			}
			if at := v.s.Defeat.At; at.In == quest.InDungeon {
				if r.delve == nil || r.delve.d.ID != at.ID {
					continue
				}
			} else if g, ok := s.fightPlace(p, v); !ok || g.in != t.in || !isNear(t.pos, g.at, g.reach+fightKeep) {
				continue
			}
			s.apply(p, p, v, quest.Did{What: quest.DidCalm, N: 1})
		}
	}
}

// questKeep gives where a creature of a quest that wants to go to a place may
// stand: near where it belongs, a step up or down from where it is.
func (s *Server) questKeep(t *thing, to [3]float64) [3]float64 {
	f := t.run.quest
	if d, most := flat(to, f.at), f.within+fightKeep; d > most {
		if flat(t.pos, f.at) > most && d < flat(t.pos, f.at) {
			// It is out already, and on its way back.
		} else {
			return t.pos
		}
	}
	x, z, feet := int(math.Floor(to[0])), int(math.Floor(to[2])), int(math.Round(t.pos[1]))
	for _, dy := range [...]int{0, 1, -1, -2} {
		if s.standsIn(t.in, x, feet+dy, z) {
			to[1] = float64(feet + dy)
			return to
		}
	}
	return t.pos
}
