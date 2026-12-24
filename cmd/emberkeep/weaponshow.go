package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// showLater stages a skill of a later weapon for a picture (-skill-fx with
// its id and dashes, #469): the weapon at its top level with the skill on the
// bar, its clip played to just after its hit, and what a server would tell of
// the shapes its data has. A weapon whose own part shows more has a show of
// its own (weaponLook).
func showLater(g *game, f progress.Type, place int, now float64) {
	c := &g.progress.Character
	c.Weapons[f].Unlocked, c.Weapons[f].Level = true, progress.MaxLevel
	c.Loadout[f] = [progress.BarSlots]uint8{uint8(combat.Of(f).Pick(place).Level)} // by skill level
	g.wield(f)
	s := combat.Of(f).Twisted(c.Weapons[f].Twists).Pick(place)
	if l := lookAt(f); l != nil && l.show != nil && l.show(g, s, place) {
		return
	}
	g.showClip(s, place, s.Act.HitTime()+0.12)
	g.showShapes(f, s, place, now)
	g.warmAbilities(0.4)
}

// showClip starts a skill as its key does and lets it run for some seconds.
func (g *game) showClip(s *combat.Skill, place int, seconds float64) {
	if s.Self {
		g.tryAim(place)
	} else if !g.fight.Aim(place) || !g.attack() {
		return
	}
	fxHold = fxHold || s.Held != nil
	for t := 0.0; t < seconds; t += 1.0 / 60 {
		g.animate(1.0 / 60)
	}
	g.passShapes(seconds)
}

// showShapes tells the game of a skill's shapes as a server would, a moment
// after they came.
func (g *game) showShapes(f progress.Type, s *combat.Skill, place int, now float64) {
	const ago = 0.12
	yaw := g.turned
	sin, cos := math.Sincos(yaw)
	ground := func(d float64) [3]float64 {
		at := [3]float64{g.player.Pos[0] + cos*d, g.player.Pos[1], g.player.Pos[2] + sin*d}
		if y, ok := floorNear(g.valley, int(math.Floor(at[0])), int(math.Floor(at[2])), at[1]); ok && math.Abs(float64(y)-at[1]) < 1.5 {
			at[1] = float64(y)
		}
		return at
	}
	id := 1<<30 + 10
	spot := func(a combat.Area, seconds float64, heal, patch bool) {
		id++
		e := proto.Spot{ID: id, Who: me, Family: f, Skill: place, At: a.At, Form: a.Form, Radius: a.Radius, Arc: a.Arc, Inner: a.Inner, Yaw: a.Facing,
			From: now - ago, Until: now - ago + max(seconds, 0.35), Heal: heal, Patch: patch}
		if a.Form == combat.Strip {
			e.Form, e.Radius, e.Length, e.Width = proto.Circle, 0, a.Length, a.Width
		}
		g.learnSpot(e)
	}
	if s.Shot != nil {
		ways := []float64{0}
		if s.Shot.Spread > 0 {
			ways = []float64{-s.Shot.Spread, 0, s.Shot.Spread}
		}
		from := ground(1)
		from[1] += 1.4
		for _, off := range ways {
			sn, cs := math.Sincos(yaw + off)
			id++
			g.learnShot(proto.Shot{ID: id, Who: me, Family: f, Skill: place, From: from, Dir: [3]float64{cs, 0, sn}, Speed: s.Shot.Speed, Range: s.Shot.Range, At: now - ago})
		}
	}
	if p := s.Spot; p != nil {
		at := ground(min(p.Range, 7))
		switch {
		case p.Strip != nil:
			spot(combat.Area{Form: combat.Strip, At: ground(1), Length: p.Strip.Length, Width: p.Strip.Width, Facing: yaw}, p.Seconds, p.Friendly(), false)
		case p.Fan != nil:
			spot(combat.Area{Form: combat.Sector, At: at, Radius: p.Fan.Reach, Arc: p.Fan.Arc, Facing: yaw}, p.Seconds, p.Friendly(), false)
		default:
			spot(combat.Area{Form: combat.Circle, At: at, Radius: p.Radius}, p.Seconds, p.Friendly(), false)
		}
	}
	if k := s.Skips; k != nil {
		for i := range k.Count {
			spot(combat.Area{Form: combat.Circle, At: ground(k.Apart * float64(i+1)), Radius: k.Radius}, 0, false, true)
		}
	}
	if s.Held != nil {
		a := combat.Area{Form: combat.Circle, At: g.player.Pos, Radius: s.Around}
		if s.Fan != nil {
			a = combat.Area{Form: combat.Sector, At: g.player.Pos, Radius: s.Fan.Reach, Arc: s.Fan.Arc, Facing: yaw}
		}
		spot(a, 0, false, true)
	}
	if r := s.Raise; r != nil {
		at := g.player.Pos
		if r.Range > 0 {
			at = ground(min(r.Range, 7))
		} else if !r.Ring {
			at = ground(r.Ahead)
		}
		lay := func(at [3]float64, yaw float64, size [3]float64, what int) {
			id++
			g.learnLaid(proto.Laid{ID: id, Who: me, What: what, Type: f, Skill: place, Pos: at, Yaw: yaw, Size: size, From: now - 1, Until: now + 9})
			if l := g.parts.laid[id]; l != nil {
				l.heard = now - 1 // it has risen
			}
		}
		switch {
		case r.Ring:
			const pieces = 12
			for i := range pieces {
				a := float64(i) * 2 * math.Pi / pieces
				sn, cs := math.Sincos(a)
				lay([3]float64{at[0] + cs*r.Radius, at[1], at[2] + sn*r.Radius}, a, [3]float64{2*r.Radius*math.Tan(math.Pi/pieces) + 0.2, r.Height, r.Depth}, proto.LaidWall)
			}
		case r.Radius > 0:
			lay(at, yaw, [3]float64{2 * r.Radius, r.Height, 2 * r.Radius}, proto.LaidPillar)
		default:
			lay(at, yaw, [3]float64{r.Width, r.Height, r.Depth}, proto.LaidWall)
		}
	}
}
