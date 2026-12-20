package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The -skill-fx flag (#341): with -screenshot -fight, the picture shows a
// starter weapon's attack or effect, to check how it looks. Each puts the
// weapon of its family in hand.
var skillFX string

// skillFXNames are the effects -skill-fx shows.
var skillFXNames = []string{"draw", "full-draw", "arrow", "rain", "bolt", "bolt-hit", "cast", "flames", "wave", "ring", "swing", "bless"}

// skillFXHelp lists them for the flag's help.
var skillFXHelp = strings.Join(skillFXNames, ", ")

// skillFXFamily gives the weapon family an effect is of.
func skillFXFamily(name string) (progress.Family, error) {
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
	now := g.sclock.server(g.now())
	sin, cos := math.Sincos(g.turned) // the way the body faces
	ahead := func(d float64) [3]float64 {
		return [3]float64{g.player.Pos[0] + cos*d, g.player.Pos[1], g.player.Pos[2] + sin*d}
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
		from := ahead(1.5)
		from[1] += 1.6
		g.learnShot(proto.Shot{ID: 1 << 30, Who: me, Family: progress.Bow, From: from, Dir: [3]float64{cos, 0, sin}, Speed: 30, Range: 24, At: now - 0.12})
	case "bolt", "bolt-hit":
		from := ahead(1.5)
		from[1] += 1.6
		shot := proto.Shot{ID: 1 << 30, Who: me, Family: progress.FireStaff, From: from, Dir: [3]float64{cos, 0, sin}, Speed: 30, Range: 14, At: now - 0.1}
		g.learnShot(shot)
		if name == "bolt-hit" {
			// It hit something 5 blocks away a moment ago.
			shot.At = now - 5.0/30 - 0.08
			g.flights[shot.ID].shot = shot
			hit := ahead(6.5)
			hit[1] = from[1]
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
		// The censer swung forward, or lifted in blessing, at its hit.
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
		from := ahead(1)
		from[1] += 0.9
		g.learnShot(proto.Shot{ID: 1<<30 + 3, Who: me, Family: progress.EmberCenser, From: from, Dir: [3]float64{cos, 0, sin}, Speed: 30, Range: 12, At: now - 0.15})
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
