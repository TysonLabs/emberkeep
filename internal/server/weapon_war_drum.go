package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The War Drum (#469, docs/storyboards/war-drum.md): what its own parts do
// (combat's weapon_war_drum.go).

// drums is what the parts keep.
type drums struct {
	rounds map[*player]float64  // the round of the beat each drummer was told of last
	steps  map[*player]inStep   // who marches
	hurry  map[*player]float64  // when each keeper's waits were last hurried
	walked map[*spot][3]float64 // where a march left its last footprint
	stamps map[*spot]float64    // the big beat a march's boot was last put up for
	prints []footprint
	boots  []stamp
	small  []*smallDrum
	soft   []*softGround
}

type inStep struct{ harder, until float64 }

type footprint struct {
	in    int
	by    *player
	area  combat.Area
	step  combat.InStep
	haste combat.Haste
	until float64
	shown int
}

type stamp struct {
	in   int
	by   *player
	area combat.Area
	def  combat.Boots
	at   float64
	// shown is its picture's id, as that of the others here.
	shown int
}

// smallDrum beats by itself round a keeper.
type smallDrum struct {
	on, by      *player
	b           blow
	in          int
	radius      float64
	next, until float64
	shown       int
}

type softGround struct {
	in          int
	by          *player
	area        combat.Area
	def         combat.SoftGround
	next, until float64
	shown       int
}

func (s *Server) drums() *drums {
	d := keeps[drums](s)
	if d.rounds == nil {
		*d = drums{rounds: map[*player]float64{}, steps: map[*player]inStep{}, hurry: map[*player]float64{},
			walked: map[*spot][3]float64{}, stamps: map[*spot]float64{}}
	}
	return d
}

var (
	_ = doesOwn("on_beat", ownHooks{Strikes: (*Server).drumOnBeat, Hit: (*Server).drumBoom, Tick: (*Server).tellBeat})
	_ = doesOwn("in_step", ownHooks{Strikes: (*Server).stepStrikes, Hit: (*Server).paradeSteps, Tick: (*Server).tickMarch, Drop: (*Server).dropDrums})
	_ = doesOwn("footprints", ownHooks{Tick: (*Server).tickPrints})
	_ = doesOwn("boot_stamps", ownHooks{Tick: (*Server).tickBoots})
	_ = doesOwn("hurry", ownHooks{Hit: (*Server).rollHurries})
	_ = doesOwn("small_drums", ownHooks{LetGo: (*Server).giveDrums, Tick: (*Server).tickSmallDrums})
	_ = doesOwn("soft_ground", ownHooks{Hit: (*Server).softens, Tick: (*Server).tickSoftGround})
)

// keepersIn calls do for every keeper up in a world whose body is on some ground.
func (s *Server) keepersIn(in int, area combat.Area, do func(*player)) {
	for _, p := range s.players {
		if p.here && p.in == in && !p.down && s.inside(p.in, area, p.pos, physics.HalfWidth) {
			do(p)
		}
	}
}

// tellBeat shows each drummer's square, once each round: it closes in on
// their feet until the big beat. It also keeps their game's clock on the
// server's.
func (s *Server) tellBeat() {
	d := s.drums()
	round := math.Floor(s.now / combat.DrumRound)
	for _, p := range s.players {
		if !p.here || !p.fighting || p.down || p.char.Hand != progress.WarDrum {
			delete(d.rounds, p)
			continue
		}
		if was, ok := d.rounds[p]; ok && was == round {
			continue
		}
		d.rounds[p] = round
		e := areaSpot(p, progress.WarDrum, 0, 0, combat.Area{Form: combat.Circle, At: p.pos, Radius: combat.DrumSquare}, round*combat.DrumRound, (round+1)*combat.DrumRound)
		e.Follow = p.number
		s.tellSpot(p.in, p, e)
	}
}

// drumOnBeat makes a Boom begun on the big beat the big one.
func (s *Server) drumOnBeat(_ *player, _ proto.Strike, k *combat.Skill) *combat.Skill {
	if o, ok := combat.Own[combat.OnBeat](k); ok && o.Hits(s.now) {
		return o.Bigger(k)
	}
	return k
}

// drumBoom shows everyone a Boom as it hits, as far as it reaches: that says
// whether it was a big one.
func (s *Server) drumBoom(p *player, b blow) bool {
	if b.skill.Fan != nil {
		s.showArea(p.in, p, b.family, b.n, 0, combat.Area{Form: combat.Sector, At: p.pos, Radius: b.skill.Fan.Reach, Arc: b.skill.Fan.Arc, Facing: b.yaw}, b.lands, b.lands+burstShown)
	}
	return false
}

// step puts a keeper in the march until some seconds after a moment.
func (d *drums) step(p *player, o combat.InStep, at float64) {
	was := d.steps[p]
	if at >= was.until {
		was.harder = 0
	}
	d.steps[p] = inStep{max(was.harder, o.Harder), max(was.until, at+o.Seconds)}
}

// stepStrikes is a blow of a keeper who marches.
func (s *Server) stepStrikes(p *player, _ proto.Strike, k *combat.Skill) *combat.Skill {
	if st, ok := s.drums().steps[p]; ok && s.now < st.until {
		return combat.Stronger(k, 100*(st.harder-1))
	}
	return k
}

// tickMarch keeps everyone in a march in step.
func (s *Server) tickMarch() {
	d := s.drums()
	for _, g := range s.spots {
		if o, ok := combat.Own[combat.InStep](g.skill); ok && s.now >= g.from && s.now <= g.until {
			s.keepersIn(g.in, g.area(), func(p *player) { d.step(p, o, s.now) })
		}
	}
	for p, st := range d.steps {
		if s.now >= st.until {
			delete(d.steps, p)
		}
	}
	for g := range d.walked {
		if s.now > g.until {
			delete(d.walked, g)
		}
	}
	for g := range d.stamps {
		if s.now > g.until {
			delete(d.stamps, g)
		}
	}
}

// paradeSteps lets everyone in the parade's way march along (The Whole
// Parade).
func (s *Server) paradeSteps(p *player, b blow) bool {
	o, ok := combat.Own[combat.InStep](b.skill)
	if w := b.skill.Wave; ok && w != nil && w.Length > 0 {
		area := combat.Area{Form: combat.Strip, At: p.pos, Length: w.Length, Width: w.Width, Facing: b.yaw}
		s.keepersIn(p.in, area, func(f *player) {
			s.drums().step(f, o, b.lands)
			if o.Faster > 1 {
				s.giveHaste(f, p, &combat.Haste{Share: o.Faster, Seconds: o.Seconds}, b.lands)
			}
		})
	}
	return false
}

// tickPrints lets a march leave footprints, and keeps who stands on one in
// the march.
func (s *Server) tickPrints() {
	d := s.drums()
	for _, g := range s.spots {
		o, ok := combat.Own[combat.Footprints](g.skill)
		if !ok || s.now < g.from || s.now > g.until || g.by.down {
			continue
		}
		last, walked := d.walked[g]
		if walked && flat(last, g.at) < o.Apart {
			continue
		}
		d.walked[g] = g.at
		yaw := g.by.yaw
		if walked {
			yaw = math.Atan2(g.at[2]-last[2], g.at[0]-last[0])
		}
		f := footprint{in: g.in, by: g.by, area: combat.Area{Form: combat.Circle, At: g.at, Radius: o.Radius}, until: s.now + o.Seconds}
		f.step, _ = combat.Own[combat.InStep](g.skill)
		if h := g.skill.Spot.Haste; h != nil {
			f.haste = *h
		}
		e := areaSpot(g.by, g.family, g.n, twistLook(g.skill), f.area, s.now, f.until)
		e.Yaw = yaw
		f.shown = s.tellSpot(g.in, g.by, e)
		d.prints = append(d.prints, f)
	}
	d.prints = keepIf(d.prints, func(f footprint) bool {
		if s.now >= f.until {
			return false
		}
		s.keepersIn(f.in, f.area, func(p *player) {
			d.step(p, f.step, s.now)
			if p.parts.hasteUntil < s.now+f.haste.Seconds/2 { // not a word of it each tick
				s.giveHaste(p, f.by, &f.haste, s.now)
			}
		})
		return true
	})
}

// beside is how far from the drummer a boot stamps with no enemy near.
const bootBeside = 2.5

// tickBoots puts up a boot a beat before each big beat of a march, and lets
// it stamp on it.
func (s *Server) tickBoots() {
	d := s.drums()
	for _, g := range s.spots {
		o, ok := combat.Own[combat.Boots](g.skill)
		if !ok || s.now < g.from {
			continue
		}
		at := s.now - combat.DrumOff(s.now) // the nearest big beat
		if was, up := d.stamps[g]; at < s.now || at > g.until || at-s.now > combat.DrumBeat || up && at-was < combat.DrumBeat {
			continue
		}
		d.stamps[g] = at
		sin, cos := math.Sincos(g.by.yaw)
		to, near := [3]float64{g.at[0] - sin*bootBeside, g.at[1], g.at[2] + cos*bootBeside}, o.Reach
		for _, t := range s.things {
			if away := flat(t.pos, g.at) - t.girth; s.mayHurt(g.by, t, s.now) && away <= near {
				to, near = t.pos, away
			}
		}
		b := stamp{in: g.in, by: g.by, def: o, at: at, area: combat.Area{Form: combat.Circle, At: to, Radius: o.Radius}}
		b.shown = s.showArea(g.in, g.by, g.family, g.n, twistLook(g.skill), b.area, s.now, at+burstShown)
		d.boots = append(d.boots, b)
	}
	d.boots = keepIf(d.boots, func(b stamp) bool {
		if s.now < b.at {
			return true
		}
		if b.by.here && b.by.in == b.in {
			s.strikeArea(b.by, b.area, b.def.Harm, b.at, proto.CauseSpot, func(t *thing) { s.toss(t, b.def.Toss, b.at) })
		}
		return false
	})
}

// hurried makes the waits of a keeper's skills run faster for one beat of a
// drum roll. The waits are the keeper's own game's: it takes this Spot, a
// small clock over them, for the word to (Fighter.Hurry). Two drums do not
// add up.
func (s *Server) hurried(p, by *player, b blow, at float64) {
	d := s.drums()
	if last, ok := d.hurry[p]; ok && at-last < b.skill.Held.Every*0.9 {
		return
	}
	d.hurry[p] = at
	e := areaSpot(by, b.family, b.n, twistLook(b.skill), combat.Area{Form: combat.Circle, At: p.pos, Radius: combat.DrumMark}, at, at+b.skill.Held.Every)
	e.Follow = p.number
	s.tellSpot(p.in, by, e)
}

// rollHurries is a beat of a drum roll.
func (s *Server) rollHurries(p *player, b blow) bool {
	if b.skill.Held != nil {
		s.keepersIn(p.in, combat.Area{Form: combat.Circle, At: p.pos, Radius: b.skill.Around}, func(f *player) { s.hurried(f, p, b, b.lands) })
	}
	return false
}

// giveDrums gives everyone in the circle a small drum as the roll ends.
func (s *Server) giveDrums(p *player, b blow) {
	o, ok := combat.Own[combat.SmallDrums](b.skill)
	if !ok || p.down {
		return
	}
	d := s.drums()
	s.keepersIn(p.in, combat.Area{Form: combat.Circle, At: p.pos, Radius: b.skill.Around}, func(f *player) {
		e := areaSpot(p, b.family, b.n, twistLook(b.skill), combat.Area{Form: combat.Circle, At: f.pos, Radius: o.Radius}, s.now, s.now+o.Seconds)
		e.Follow = f.number
		d.small = append(d.small, &smallDrum{on: f, by: p, b: b, in: p.in, radius: o.Radius, next: s.now + b.skill.Held.Every, until: s.now + o.Seconds, shown: s.tellSpot(p.in, p, e)})
	})
}

func (s *Server) tickSmallDrums() {
	d := s.drums()
	d.small = keepIf(d.small, func(o *smallDrum) bool {
		if !o.on.here || o.on.in != o.in || o.on.down {
			s.endShown(o.shown, s.now)
			return false
		}
		for ; o.next <= min(s.now, o.until+1e-9); o.next += o.b.skill.Held.Every {
			at := o.next
			s.keepersIn(o.in, combat.Area{Form: combat.Circle, At: o.on.pos, Radius: o.radius}, func(f *player) { s.hurried(f, o.by, o.b, at) })
		}
		return s.now < o.until
	})
}

// softens leaves the ground bouncy where a circle hits.
func (s *Server) softens(p *player, b blow) bool {
	o, ok := combat.Own[combat.SoftGround](b.skill)
	if !ok {
		return false
	}
	g := &softGround{in: p.in, by: p, def: o, area: combat.Area{Form: combat.Circle, At: p.pos, Radius: b.skill.Around}, next: b.lands + o.Every, until: b.lands + o.Seconds}
	d := s.drums()
	d.soft = append(d.soft, g)
	g.shown = s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), g.area, b.lands, g.until)
	return false
}

func (s *Server) tickSoftGround() {
	d := s.drums()
	d.soft = keepIf(d.soft, func(g *softGround) bool {
		for ; g.next <= min(s.now, g.until+1e-9); g.next += g.def.Every {
			at := g.next
			if g.by.here && g.by.in == g.in {
				s.strikeArea(g.by, g.area, g.def.Harm, at, proto.CauseSpot, func(t *thing) { s.toss(t, g.def.Toss, at) })
			}
		}
		return s.now < g.until
	})
}

// dropDrums is a keeper who fell or left: nobody marches lying down, and
// what they drummed up goes with them.
func (s *Server) dropDrums(p *player) {
	d := s.drums()
	delete(d.rounds, p)
	delete(d.steps, p)
	delete(d.hurry, p)
	stays := func(shown int, theirs bool) bool {
		if theirs {
			s.endShown(shown, s.now)
		}
		return !theirs
	}
	d.prints = keepIf(d.prints, func(f footprint) bool { return stays(f.shown, f.by == p) })
	d.boots = keepIf(d.boots, func(b stamp) bool { return stays(b.shown, b.by == p) })
	d.small = keepIf(d.small, func(o *smallDrum) bool { return stays(o.shown, o.by == p || o.on == p) })
	d.soft = keepIf(d.soft, func(g *softGround) bool { return stays(g.shown, g.by == p) })
}
