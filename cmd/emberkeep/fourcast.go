package main

import (
	"errors"
	"flag"
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Four players casting at once (#479): the player and up to three friends
// round them, each with one of the four weapons, casting their skills one
// after another over two enemy telegraphs. With -screenshot it shows
// whether every danger shape is still plain and friends are fainter; with
// -bench it measures the frames. The friends are told to the game as a
// server would tell of them, so their bodies play their blows too.
var (
	castersFlag   = flag.Int("casters", 0, "with -bench or -screenshot, and -fight: how many players cast skills round the player at once, from 1 (only the player) to 4, over two enemy telegraphs (#479)")
	effectsFlag   = flag.String("effects", "", "with -bench or -screenshot: how much the effects throw up: high, low or off")
	calmFlag      = flag.Bool("calm", false, "with -bench or -screenshot: play with Reduced motion on")
	castLevelFlag = flag.Int("cast-level", 0, "with -bench or -screenshot: show the player's own effects as with a weapon of this level, from 1 to 10 (#479: they grow at 5 and 10)")
)

// castRound is how often each caster casts, in seconds.
const castRound = 1.0

// effectFlagsOK checks the flags of this file.
func effectFlagsOK(picture, fight bool) error {
	used := *castersFlag != 0 || *effectsFlag != "" || *calmFlag || *castLevelFlag != 0
	switch {
	case used && !picture:
		return errors.New("-casters, -effects, -calm and -cast-level need -bench or -screenshot")
	case *castersFlag < 0 || *castersFlag > 4:
		return errors.New("-casters must be from 1 to 4")
	case *castersFlag > 0 && !fight:
		return errors.New("-casters needs -fight")
	case *castLevelFlag < 0 || *castLevelFlag > progress.MaxLevel:
		return fmt.Errorf("-cast-level must be from 1 to %d", progress.MaxLevel)
	}
	if *effectsFlag != "" {
		if _, err := impact.ParseQuality(*effectsFlag); err != nil {
			return fmt.Errorf("-effects: %w", err)
		}
	}
	return nil
}

// useEffectFlags sets what the flags of this file ask for.
func useEffectFlags(g *game) {
	if *effectsFlag != "" {
		if q, err := impact.ParseQuality(*effectsFlag); err == nil {
			impact.SetQuality(q)
		}
	}
	if *calmFlag {
		g.settings.ReducedMotion = true
	}
}

// casts are what each caster casts, in turn: the loudest skills of their
// weapon.
var casts = [4]struct {
	family progress.Family
	skills []string
}{
	{progress.SwordShield, []string{"spin_slash", "shield_bang"}},
	{progress.FireStaff, []string{"fire_ring", "meteor", "burning_ground", "flame_line"}},
	{progress.EmberCenser, []string{"warm_glow", "drowsy_smoke", "ring_of_embers"}},
	{progress.Bow, []string{"rain_of_arrows", "triple_shot", "piercing_arrow"}},
}

// skillNamed gives a skill's place in its weapon, or 0 and nil.
func skillNamed(f progress.Family, id string) (int, *combat.Skill) {
	for i := range combat.Of(f).Skills {
		if s := &combat.Of(f).Skills[i]; s.ID == id {
			return i + 1, s
		}
	}
	return 0, nil
}

// castersAt casts the rounds due by flown seconds into the bench, from
// last, and gives the new last.
func castersAt(g *game, casters int, flown, last float64) float64 {
	for ; last+castRound <= flown; last += castRound {
		castRoundOf(g, casters, int(last/castRound), 0)
	}
	return last
}

// castRoundOf has every caster start their cast of round n, ago seconds
// back.
func castRoundOf(g *game, casters, n int, ago float64) {
	now := g.sclock.server(g.now()) - ago
	sin, cos := math.Sincos(g.turned)
	at := func(ahead, right float64) [3]float64 {
		p := [3]float64{g.player.Pos[0] + cos*ahead - sin*right, g.player.Pos[1], g.player.Pos[2] + sin*ahead + cos*right}
		if top, ok := floorNear(g.valley, int(math.Floor(p[0])), int(math.Floor(p[2])), p[1]); ok && math.Abs(float64(top)-p[1]) < 3 {
			p[1] = float64(top)
		}
		return p
	}
	stand := [4][3]float64{g.player.Pos, at(5, -4), at(5, 4), at(8.5, 0)}
	for k := range casters {
		who, c := me, casts[k]
		id := c.skills[n%len(c.skills)]
		place, s := skillNamed(c.family, id)
		if s == nil || s.Act == nil {
			continue
		}
		seed := uint32(1<<29 + n*8 + k)
		facing := g.turned
		if k > 0 {
			who = 1<<20 + k // no server gives a number so high
			facing = g.turned + math.Pi/2*float64(k)
			if g.others == nil {
				g.others = map[int]*other{}
			}
			if g.others[who] == nil {
				g.others[who] = &other{name: "Friend", shown: stand[k], turned: facing}
			}
			o := g.others[who]
			o.pos, o.yaw, o.aim, o.weapon, o.fighting = stand[k], facing, facing, c.family, true
			g.hear([]proto.Event{proto.Blow{Who: who, Family: c.family, Skill: place, Seed: seed, Point: stand[k]}})
		} else {
			g.previewCast(me, seed, stand[k], s)
			g.flashAround(me, seed, stand[k], s)
			g.gatherLook(me, seed, stand[k], facing, place, c.family, s)
		}
		hit := now + s.Act.HitTime()
		if s.Shot != nil {
			from := stand[k]
			from[1] += 1.4
			dz, dx := math.Sincos(facing)
			g.learnShot(proto.Shot{ID: int(seed), Who: who, Family: c.family, Skill: place, From: from, Dir: [3]float64{dx, 0, dz}, Speed: s.Shot.Speed, Range: s.Shot.Range, At: hit})
		}
		if s.Spot != nil {
			e := proto.Spot{ID: int(seed), Who: who, Family: c.family, Skill: place, At: stand[k], Radius: s.Spot.Radius, From: hit, Until: hit + max(s.Spot.Seconds, 1), Heal: s.Spot.Friendly()}
			if st := s.Spot.Strip; st != nil {
				e.Radius, e.Length, e.Width, e.Yaw = 0, st.Length, st.Width, facing
			}
			g.learnSpot(e)
		}
	}
	// Two enemies' warnings right through it all: a circle and a strip.
	mid, foot := at(5, 0), at(3, -7)
	f32 := func(p [3]float64) [3]float32 { return [3]float32{float32(p[0]), float32(p[1]), float32(p[2])} }
	g.warn(warning{id: 1<<29 + n*2, t: telegraph.Telegraph{Shape: telegraph.Shape{Form: telegraph.Circle, At: f32(mid), Radius: 2.5}, Start: now, WindUp: castRound * 0.8}})
	g.warn(warning{id: 1<<29 + n*2 + 1, t: telegraph.Telegraph{Shape: telegraph.Shape{Form: telegraph.Rect, At: f32(foot), Facing: float32(g.turned + math.Pi/2), Length: 14, Width: 2}, Start: now, WindUp: castRound * 0.8}})
}

// showCasters stages the picture: every caster's first cast, a moment
// after they land.
func showCasters(g *game, casters int) {
	const ago = 0.62 // Spin Slash, Fire Ring, Warm Glow and Rain of Arrows have all just landed
	castRoundOf(g, casters, 0, ago)
	const dt = 1.0 / 60
	for t := 0.0; t < ago; t += dt {
		g.crowd(dt) // the friends' bodies play their blows
	}
	g.passShapes(ago)
}
