package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The -skill-fx flag (#341): with -screenshot -fight, the picture shows a
// starter weapon's attack or effect, to check how it looks. Each puts the
// weapon of its family in hand.
var skillFX string

// skillFXNames are the effects -skill-fx shows: the starter weapons'
// first effects, then each skill of levels 2 to 8 by its id with dashes
// (#371 S5), and Meteor's cast.
var skillFXNames = append([]string{"draw", "full-draw", "arrow", "rain", "bolt", "bolt-hit", "cast", "flames", "wave", "ring", "swing", "bless"},
	slices.Concat(skillFXSkills(), []string{"meteor-cast"}, partsFXNames, emberFXNames, steelFXNames, mixFXNames, giantFXNames, satchelFXNames)...)

// skillFXSkills gives the skills of levels 2 to 8 of every weapon, by
// id with dashes.
func skillFXSkills() (out []string) {
	for _, f := range progress.AllBuilt() {
		for _, s := range combat.Of(f).Skills[skillFXFrom(f):] {
			out = append(out, strings.ReplaceAll(s.ID, "_", "-"))
		}
	}
	return out
}

// skillFXFrom is the first skill of a weapon with a name of its id: the first
// four's signatures have older names.
func skillFXFrom(f progress.Type) int {
	if f < progress.Basics {
		return 1
	}
	return 0
}

// skillFXSkill gives the family and place of the skill a -skill-fx name
// shows, and whether it is one.
func skillFXSkill(name string) (progress.Type, int, bool) {
	id := strings.ReplaceAll(strings.TrimSuffix(name, "-cast"), "-", "_")
	for _, f := range progress.AllBuilt() {
		for i, s := range combat.Of(f).Skills {
			if i >= skillFXFrom(f) && s.ID == id {
				return f, i + 1, true
			}
		}
	}
	return 0, 0, false
}

// skillFXHelp lists them for the flag's help.
var skillFXHelp = strings.Join(skillFXNames, ", ")

// skillFXFamily gives the weapon family an effect is of.
func skillFXFamily(name string) (progress.Type, error) {
	if f, _, ok := skillFXSkill(name); ok {
		return f, nil
	}
	if f, _, _, ok := emberFX(name); ok {
		return f, nil
	}
	if f, _, ok := steelFX(name); ok {
		return f, nil // #481
	}
	if slices.Contains(partsFXNames, name) || slices.Contains(mixFXNames, name) || slices.Contains(giantFXNames, name) {
		return progress.SwordShield, nil
	}
	if slices.Contains(satchelFXNames, name) {
		return progress.HerbSatchel, nil
	}
	switch name {
	case "draw", "full-draw", "arrow", "rain":
		return progress.Bow, nil
	case "bolt", "bolt-hit", "cast", "flames":
		return progress.FireStaff, nil
	case "wave", "ring", "swing", "bless":
		return progress.EmberCenser, nil
	}
	return 0, fmt.Errorf("-skill-fx %q: want one of %s", name, skillFXHelp)
}

// fxHold keeps the attack button held for a picture of the draw.
var fxHold bool

// showSkillFX stages an effect just before the picture: a draw held part
// of the way or to the full, an arrow in flight, or Rain of Arrows on its
// circle in front of the player, as a server would tell of them.
func showSkillFX(g *game, name string) {
	if startPitch != 0 {
		g.cam.Pitch = float32(startPitch * math.Pi / 180) // -pitch again: arriving somewhere levels the view (#505)
		g.aim()
	}
	now := g.sclock.server(g.now())
	sin, cos := math.Sincos(g.turned) // the way the body faces
	ahead := func(d float64) [3]float64 {
		return [3]float64{g.player.Pos[0] + cos*d, g.player.Pos[1], g.player.Pos[2] + sin*d}
	}
	if showEmber(g, name, now) || showParts(g, name, now) || showTwistFX(g, name, now, ahead) || showGiant(g, name, now) {
		return // #480, #481, #482, #485
	}
	if showSatchel(g, name, now, ahead) {
		return // #468
	}
	if f, place, ok := skillFXSkill(name); ok {
		showSkillLook(g, f, place, name, now, ahead)
		return
	}
	switch name {
	case "draw", "full-draw":
		if !g.attack() || !g.draw.on {
			return
		}
		fxHold = true
		held := g.draw.skill.Draw.Full * 0.55
		if name == "full-draw" {
			held = g.draw.skill.Draw.Full + glintTime/3 // the glint still shows
		}
		for t := 0.0; t < held; t += 1.0 / 60 {
			g.drawWork(true, 1.0/60)
			g.animate(1.0 / 60)
		}
	case "arrow":
		g.learnShot(g.atReticle(proto.Shot{ID: 1 << 30, Who: me, Family: progress.Bow, Speed: 30, Range: 24, At: now - 0.17}, 0)) // a power shot
	case "bolt", "bolt-hit":
		shot := g.atReticle(proto.Shot{ID: 1 << 30, Who: me, Family: progress.FireStaff, Speed: 30, Range: 22, At: now - 0.15}, 0)
		g.learnShot(shot)
		if name == "bolt-hit" {
			// It hit something 5 blocks away a moment ago.
			shot.At = now - 5.0/30 - 0.08
			g.flights[shot.ID].shot = shot
			hit := shot.From
			for i := range hit {
				hit[i] += shot.Dir[i] * 6.5
			}
			g.learnShotEnded(proto.ShotEnded{ID: shot.ID, Pos: hit})
		}
	case "cast":
		// Burning Ground aimed and cast: the bar half full.
		if !g.fight.Aim(1) || !g.attack() {
			return
		}
		for t := 0.0; t < g.blowHit*0.55; t += 1.0 / 60 {
			g.animate(1.0 / 60)
		}
	case "flames":
		at := ahead(7)
		if top, ok := floorNear(g.valley, int(math.Floor(at[0])), int(math.Floor(at[2])), at[1]); ok {
			at[1] = float64(top)
		}
		g.learnSpot(proto.Spot{ID: 1<<30 + 2, Who: me, Family: progress.FireStaff, Skill: 1, At: at, Radius: 2.5, From: now - 1.2, Until: now + 2.8})
	case "swing", "bless":
		// The censer swung forward, or whirled overhead in blessing, at its hit.
		if name == "bless" && !g.fight.Aim(1) {
			return
		}
		if !g.attack() {
			return
		}
		for t := 0.0; t < g.blowHit; t += 1.0 / 60 {
			g.animate(1.0 / 60)
		}
	case "wave":
		g.learnShot(g.atReticle(proto.Shot{ID: 1<<30 + 3, Who: me, Family: progress.EmberCenser, Speed: 30, Range: 12, At: now - 0.18}, 0))
	case "ring":
		at := ahead(5)
		if top, ok := floorNear(g.valley, int(math.Floor(at[0])), int(math.Floor(at[2])), at[1]); ok {
			at[1] = float64(top)
		}
		g.learnSpot(proto.Spot{ID: 1<<30 + 4, Who: me, Family: progress.EmberCenser, Skill: 1, At: at, Radius: 3, From: now - 1.5, Until: now + 3.5, Heal: true})
	case "rain":
		at := ahead(9)
		if top, ok := floorNear(g.valley, int(math.Floor(at[0])), int(math.Floor(at[2])), at[1]); ok {
			at[1] = float64(top)
		}
		g.learnSpot(proto.Spot{ID: 1<<30 + 1, Who: me, Family: progress.Bow, Skill: 1, At: at, Radius: 2.5, From: now - 0.9, Until: now + 1.1})
	}
	// The effects from abilities.json (#355) have run up to now, so the
	// picture shows trails already laid and motes already risen.
	switch name {
	case "arrow", "bolt", "bolt-hit", "wave":
		g.warmAbilities(0.4)
	case "flames", "ring", "rain":
		g.warmAbilities(1)
	}
}

// showSkillLook stages a skill of levels 2 to 8 (#371 S5) as it looks a
// moment after its hit: the weapon at its top level with the skill on the
// bar, the body's clip played up to then, and what the server would tell
// of it (its shots, its circle or strip, the hold, the ward). Meteor's
// cast stops half way through its cast bar instead.
func showSkillLook(g *game, f progress.Type, place int, name string, now float64, ahead func(float64) [3]float64) {
	if f >= progress.Basics {
		showLater(g, f, place, now) // #469
		return
	}
	c := &g.progress.Character
	c.Weapons[f].Level, c.Weapons[f].Unlocked = progress.MaxLevel, true
	c.Loadout[f] = combat.Of(f).Loadout([progress.BarSlots]int{place})
	g.wield(f)
	w := combat.Of(f)
	sk := w.Pick(place)
	ground := func(d float64) [3]float64 {
		at := ahead(d)
		// The floor there, unless it is far below (a lake's bed under a
		// bridge): then the player's own height.
		if top, ok := floorNear(g.valley, int(math.Floor(at[0])), int(math.Floor(at[2])), at[1]); ok && math.Abs(float64(top)-at[1]) < 1.5 {
			at[1] = float64(top)
		}
		return at
	}
	// play starts the skill as its key does and lets its clip run for
	// some seconds; the shapes it leaves are moved back by as much, as
	// if that time had passed on the clock too.
	play := func(seconds float64) {
		if sk.Self {
			g.tryAim(place)
		} else if !g.fight.Aim(place) || !g.attack() {
			return
		}
		for t := 0.0; t < seconds; t += 1.0 / 60 {
			g.animate(1.0 / 60)
		}
		g.passShapes(seconds)
	}
	id := 1<<30 + 10
	switch sk.ID {
	case "raise_shield":
		play(0.6)
	case "shield_bang", "spin_slash", "fire_ring", "arcane_nova", "sanctuary_pulse":
		play(sk.Act.HitTime() + 0.12)
	case "shield_charge":
		play(0.3)
	case "leap_back":
		play(0.12) // its puff of dust as the feet leave the ground
	case "volley", "triple_shot", "piercing_arrow", "fireball":
		play(sk.Act.HitTime())
		yaws := []float64{0}
		if sk.Shot.Spread > 0 {
			yaws = []float64{-sk.Shot.Spread, 0, sk.Shot.Spread}
		}
		for i, off := range yaws {
			g.learnShot(g.atReticle(proto.Shot{ID: id + i, Who: me, Family: f, Skill: place,
				Speed: sk.Shot.Speed, Range: sk.Shot.Range, At: now - 0.23}, off))
		}
		if b := sk.Shot.Burst; b != nil {
			g.learnSpot(proto.Spot{ID: id + 5, Who: me, Family: f, Skill: place, At: ground(9), Radius: b.Radius, From: now - 0.12, Until: now + 0.23, Patch: true})
		}
		g.warmAbilities(0.2)
	case "snare_arrow":
		play(sk.Act.HitTime())
		held := id // the nearest thing there, or a dummy put ahead
		best := 12.0
		for n, t := range g.things {
			if d := dist(t.pos, g.player.Pos); d < best {
				held, best = n, d
			}
		}
		if held == id {
			if g.things == nil {
				g.things = map[int]*seen{}
			}
			g.things[id] = &seen{kind: proto.Dummy, pos: ground(6), yaw: g.turned + math.Pi, health: 1, most: 1}
		}
		g.learnPinned(proto.Pinned{Thing: held, Until: now + sk.Shot.Pin})
		g.warmAbilities(0.8)
	case "flame_line":
		st := sk.Spot.Strip
		at := ground(1)
		g.learnSpot(proto.Spot{ID: id, Who: me, Family: f, Skill: place, At: at, From: now - 0.8, Until: now + sk.Spot.Seconds - 0.8,
			Length: st.Length, Width: st.Width, Yaw: g.turned})
		g.warmAbilities(0.8)
	case "meteor":
		if strings.HasSuffix(name, "-cast") {
			if g.fight.Aim(place) && g.attack() {
				for t := 0.0; t < g.blowHit*0.6; t += 1.0 / 60 {
					g.animate(1.0 / 60)
				}
				g.passShapes(g.blowHit * 0.6)
			}
			return
		}
		g.learnSpot(proto.Spot{ID: id, Who: me, Family: f, Skill: place, At: ground(8), Radius: sk.Spot.Radius, From: now - 0.5, Until: now + sk.Spot.Seconds - 0.5})
		g.warmAbilities(0.5)
	default: // the Ember Censer's and the Herb Satchel's circles
		play(sk.Act.HitTime())
		if sk.Spot == nil {
			return // Quick Sip
		}
		at := ground(5)
		if sk.Spot.Range == 0 {
			at = g.player.Pos // round the body
		}
		g.learnSpot(proto.Spot{ID: id, Who: me, Family: f, Skill: place, At: at, Radius: sk.Spot.Radius, From: now - 0.8,
			Until: now + max(sk.Spot.Seconds, 1) - 0.8, Heal: sk.Spot.Friendly()})
		if sk.Spot.Ward != nil {
			g.learnWarded(proto.Warded{Who: me, By: me, Left: 20, Until: now + sk.Spot.Ward.Seconds})
		}
		g.warmAbilities(0.8)
	}
}

// passShapes moves the shapes the player's own blow left (its circles,
// its dash, its raised shield) back by some seconds, as if that time had
// passed on the clock too, and runs their effects over it.
func (g *game) passShapes(seconds float64) {
	for i := range g.blowSpots {
		g.blowSpots[i].from -= seconds
		g.blowSpots[i].until -= seconds
		g.blowSpots[i].began -= seconds
	}
	if gs, ok := g.guards[me]; ok {
		gs.from, gs.until = gs.from-seconds, gs.until-seconds
		g.guards[me] = gs
	}
	g.warmAbilities(seconds)
}

// atReticle gives a staged shot its way, as the server would (#505): from the
// middle of the body to the place under the reticle, and so far aside of it.
func (g *game) atReticle(e proto.Shot, aside float64) proto.Shot {
	was := g.cam
	g.cam.Yaw = float32(g.turned) // -orbit turns only the picture's camera
	g.aim()
	e.From = g.chestNow()
	way := minus(g.reticle(e.Range, false), e.From)
	g.cam = was
	far := math.Sqrt(dot3(way, way))
	for i := range way {
		way[i] /= far
	}
	e.Dir = combat.Aside(way, aside)
	return e
}
