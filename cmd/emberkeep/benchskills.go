package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The skills' frame bench (-bench-skills, #415): with -bench the camera
// stays with the player instead of flying, and the weapon skills' effects
// fire round them all the time, many at once, as in a busy fight of
// several keepers: every volley a Fireball and its burst, a Triple Shot,
// a Piercing Arrow, a Meteor, a Flame Line, Drowsy Smoke, a Warm Glow,
// Rekindle, Spin Slash's and Fire Ring's circles, a Shield Charge, a hold
// on the nearest creature or dummy, a raised shield and a ward. It is
// told to the game as a server would tell of other keepers' skills.

// benchSkills says whether -bench fires the skills' effects.
var benchSkills bool

// benchVolley is how often a new volley fires, in seconds.
const benchVolley = 0.5

// benchSkillsAt fires the volleys due by flown seconds into the bench,
// from last, and gives the new last.
func benchSkillsAt(g *game, flown, last float64) float64 {
	for ; last+benchVolley <= flown; last += benchVolley {
		fireBenchVolley(g, int(last/benchVolley))
	}
	return last
}

// fireBenchVolley fires volley n round the player, each turned a little
// further, so the effects spread round them.
func fireBenchVolley(g *game, n int) {
	now := g.sclock.server(g.now())
	at := g.player.Pos
	turn := float64(n) * 0.7
	toward := func(d, off float64) [3]float64 {
		s, c := math.Sincos(turn + off)
		return [3]float64{at[0] + c*d, at[1], at[2] + s*d}
	}
	place := func(f progress.Family, id string) (int, *combat.Skill) {
		for i, s := range combat.Of(f).Skills {
			if s.ID == id {
				return i + 1, &combat.Of(f).Skills[i]
			}
		}
		return 0, nil
	}
	base := 1<<29 + n*32
	shot := func(k int, f progress.Family, id string, off float64) {
		p, s := place(f, id)
		if s == nil || s.Shot == nil {
			return
		}
		from := toward(1, off)
		from[1] += 1.4
		sin, cos := math.Sincos(turn + off)
		g.learnShot(proto.Shot{ID: base + k, Who: me, Family: f, Skill: p, From: from, Dir: [3]float64{cos, 0, sin}, Speed: s.Shot.Speed, Range: s.Shot.Range, At: now})
	}
	spot := func(k int, f progress.Family, id string, d, off float64) {
		p, s := place(f, id)
		if s == nil || s.Spot == nil {
			return
		}
		e := proto.Spot{ID: base + k, Who: me, Family: f, Skill: p, At: toward(d, off), Radius: s.Spot.Radius, From: now, Until: now + max(s.Spot.Seconds, 1), Heal: s.Spot.Friendly()}
		if st := s.Spot.Strip; st != nil {
			e.At, e.Radius, e.Length, e.Width, e.Yaw = toward(1, off), 0, st.Length, st.Width, turn+off
		}
		g.learnSpot(e)
	}
	shot(0, progress.FireStaff, "fireball", 0)
	shot(1, progress.Bow, "triple_shot", 0.4)
	shot(2, progress.Bow, "triple_shot", 0.55)
	shot(3, progress.Bow, "triple_shot", 0.7)
	shot(4, progress.Bow, "piercing_arrow", -0.5)
	if p, s := place(progress.FireStaff, "fireball"); s != nil && s.Shot.Burst != nil {
		g.learnSpot(proto.Spot{ID: base + 5, Who: me, Family: progress.FireStaff, Skill: p, At: toward(9, 0), Radius: s.Shot.Burst.Radius, From: now, Until: now + 0.35, Patch: true})
	}
	spot(6, progress.FireStaff, "meteor", 8, 1.6)
	spot(7, progress.FireStaff, "flame_line", 0, -1.6)
	spot(8, progress.EmberCenser, "drowsy_smoke", 7, 3)
	spot(9, progress.EmberCenser, "warm_glow", 5, -2.6)
	spot(10, progress.EmberCenser, "rekindle", 6, 2.2)
	for k, f := range []struct {
		family progress.Family
		id     string
	}{{progress.SwordShield, "spin_slash"}, {progress.FireStaff, "fire_ring"}, {progress.SwordShield, "shield_charge"}} {
		if _, s := place(f.family, f.id); s != nil {
			g.flashAround(me, uint32(base+11+k), toward(4, float64(k)*2), s)
			g.dashLook(me, uint32(base+11+k), toward(4, float64(k)*2), turn, s)
		}
	}
	best, held := 20.0, 0
	for id, t := range g.things {
		if d := dist(t.pos, at); d < best {
			best, held = d, id
		}
	}
	if held != 0 {
		g.learnPinned(proto.Pinned{Thing: held, Until: now + 2.5})
	}
	g.learnGuarded(proto.Guarded{Who: me, From: now, Until: now + benchVolley})
	g.learnWarded(proto.Warded{Who: me, By: me, Left: 20, Until: now + benchVolley})
}
