package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The sounds of the keepers' bodies, the player's and the others': feet,
// jumps, water, a roll, and what a weapon does in the hand. They follow the
// body as it is drawn, so a foot is heard when it is seen to land.

// bodyNow is a keeper's body in this frame.
type bodyNow struct {
	pos     [3]float64
	up      float64 // the speed upwards, in blocks a second
	ground  bool
	swim    bool
	rolling bool
	anim    *pose.Animator
	out     bool // the weapon is out
	weapon  progress.Type
	// The blow: its seed, which skill and step of the combo it is, and when
	// it hits on its clip's clock.
	seed uint32
	n    int
	step int
	hit  float64
}

// bodySound is what the director remembers of a body.
type bodySound struct {
	bodyNow
	known   bool
	half    float64 // the half strides so far, whole
	inWater bool
	under   bool
	stroke  float64 // seconds to the next stroke
	fall    float64 // the fastest fall since the feet left the ground
	act     *pose.Action
	since   float64
	skill   *combat.Skill
	// swing are the sounds of the blow that must end when it is given up
	// before it hits; going says such a blow is under way.
	swing []audio.Handle
	going bool
	held  string // the later weapon's skill they hold (audio_later.go)
	// draw is the bow's creak while it is drawn, and fulls the full draws.
	draw  audio.Handle
	drawn bool
	fulls int
}

// bodySounds hears every keeper's body.
func (d *director) bodySounds(g *game, dt float64) {
	if !g.flying {
		d.body(g, me, bodyNow{
			pos: g.player.Pos, up: g.player.Vel[1], ground: g.player.OnGround, swim: g.player.Swimming, rolling: g.player.Rolling() > 0,
			anim: &g.anim, out: g.mode == fighting, weapon: g.inHand(), seed: g.blowSeed, n: g.blow, step: g.step, hit: g.blowHit,
		}, dt)
		d.drawing(g)
	}
	for who, o := range g.others {
		b := bodyNow{pos: o.shown, anim: &o.anim, out: o.fighting, weapon: o.weapon, seed: o.seed, n: o.skill, step: o.step, hit: o.hit}
		if was := d.bodies[who]; was != nil && dt > 0 {
			b.up = (b.pos[1] - was.pos[1]) / dt
		}
		// The server says only where their feet are.
		b.ground = solidUnder(g.valley, b.pos, 0.3)
		b.swim = waterDepth(g.valley, b.pos) > 1.4
		d.body(g, who, b, dt)
	}
	for who := range d.bodies {
		if who != me && g.others[who] == nil {
			delete(d.bodies, who)
		}
	}
}

const (
	// jumpUp is how fast a body leaves the ground when it jumps, and fallBy
	// how fast it must come down to be heard, in blocks a second: a step up
	// or down a block is neither.
	jumpUp = 4.0
	fallBy = 5.0
	// hardFall is a fall as loud as a landing gets.
	hardFall = 22.0
	strokeS  = 0.9 // seconds between two strokes of a swimmer
	wadeDeep = 0.55
)

func (d *director) body(g *game, who int, b bodyNow, dt float64) {
	s := d.bodies[who]
	if s == nil {
		s = &bodySound{}
		d.bodies[who] = s
	}
	gait := b.anim.Gait()
	half := math.Floor(gait.Phase / math.Pi)
	depth := waterDepth(g.valley, b.pos)
	under := depth > 0 && underAt(g, up(b.pos, 2.5))
	act, _, _, since := b.anim.Acting()
	if !s.known {
		*s = bodySound{bodyNow: b, known: true, half: half, inWater: depth > 0, under: under, act: act, since: since, fulls: g.fulls}
		return
	}
	// What the feet are on is asked for only when they are heard.
	feet := func(kind string) string { return "movement." + kind + "_" + groundUnder(g.valley, b.pos) }
	switch {
	case b.rolling && !s.rolling:
		d.cue("movement.roll", b.pos)
	case b.ground && !b.swim && half != s.half && gait.Moving > 0.35 && gait.Grounded > 0.5 && !b.rolling:
		loud := min(0.55+gait.Speed/20, 1.1)
		switch {
		case depth > wadeDeep:
			d.out.Cue(audio.Cue{Event: "movement.wade", Pos: b.pos, Gain: loud})
		case depth > 0:
			d.out.Cue(audio.Cue{Event: "movement.step_water", Pos: b.pos, Gain: loud})
		default:
			d.out.Cue(audio.Cue{Event: feet("step"), Pos: b.pos, Gain: loud})
		}
	}
	if !b.ground && !b.swim {
		if s.ground && b.up > jumpUp {
			d.cue(feet("jump"), b.pos)
		}
		s.fall = max(s.fall, -b.up)
	}
	if depth > 0 && !s.inWater {
		if s.fall > fallBy {
			d.cue("movement.splash", b.pos)
		} else if b.swim || s.fall > 1 {
			d.cue("movement.splash_small", b.pos)
		}
	} else if b.ground && !s.ground && s.fall > fallBy && depth == 0 {
		d.out.Cue(audio.Cue{Event: feet("land"), Pos: b.pos, Gain: min(0.5+0.6*s.fall/hardFall, 1.2)})
	}
	if b.ground || b.swim || depth > 0 {
		s.fall = 0
	}
	if s.swim && !b.swim && depth < 1 && b.ground {
		d.cue("movement.climb_out", b.pos)
	}
	if b.swim {
		if s.stroke -= dt * min(1, math.Hypot(b.pos[0]-s.pos[0], b.pos[2]-s.pos[2])/max(dt, 1e-6)/3); s.stroke <= 0 {
			s.stroke = strokeS
			d.cue("movement.swim", b.pos)
		}
	} else {
		s.stroke = 0.3
	}
	if under && !s.under && who == me {
		d.here("movement.under")
	}
	switch {
	case b.out && b.weapon.Built() && (!s.out || b.weapon != s.weapon):
		d.cue("weapons.take_out", up(b.pos, 1.8))
	case !b.out && s.out && s.weapon.Built(): // bare hands take nothing out
		d.cue("weapons.put_away", up(b.pos, 1.8))
	}
	d.blow(g, who, s, b, act, since)
	was := *s
	*s = bodySound{bodyNow: b, known: true, half: half, inWater: depth > 0, under: under, stroke: was.stroke, fall: was.fall,
		act: act, since: since, skill: was.skill, swing: was.swing, going: was.going, draw: was.draw, drawn: was.drawn, fulls: was.fulls, held: was.held}
}

// blow hears a blow begin, the marks of its clip, its hit, and one given up.
func (d *director) blow(g *game, who int, s *bodySound, b bodyNow, act *pose.Action, since float64) {
	hands := up(b.pos, 1.8)
	began := b.seed != s.seed && act != nil
	if s.going && !began && (act == nil || b.anim.Tucked()) && s.since < s.hit {
		for _, h := range s.swing { // given up before it hit
			d.out.End(h, 0.08)
		}
		s.swing, s.going = nil, false
	}
	if began {
		s.swing, s.going = s.swing[:0], true
		s.skill = nil
		if w := combat.Of(b.weapon); w != nil {
			s.skill = w.Pick(b.n)
		}
		marked := len(act.Sounds) > 0
		for _, w := range blowSounds(b.weapon, b.n, b.step) {
			if marked && w.swing {
				continue // the clip says when it swings
			}
			c := audio.Cue{Event: w.event, Pos: hands}
			if w.peak > 0 {
				c.Delay = max(0, b.hit-since-w.peak)
			}
			if d.out.Has(w.event) { // a held note may have no start
				s.swing = append(s.swing, d.out.Cue(c))
			}
		}
		s.swing = append(s.swing, d.twistBlow(g, who, b, since, hands)...)
	}
	if act != nil {
		from := s.since
		if act != s.act || since < from {
			from = -1e-9
			if combat.OnTrack(act) && combat.OnTrack(s.act) {
				from = min(s.since, since) // the combo's clips are one clock
			}
		}
		for _, m := range pose.SoundsBetween(act.Sounds, from, since) {
			d.cue(m.Sound, hands)
		}
	}
	d.laterBlow(g, who, s, b, act != nil, since, hands)
	if s.going && act != nil && since >= b.hit {
		s.going = false
		if name := skillName(b.weapon, b.n); name == "shield_slam" {
			d.cue("skills.shield_slam_hit", b.pos)
		}
	}
}

// swung is one sound of a blow: from the blow's start, or with its loudest
// moment peak seconds in on the hit.
type swung struct {
	event string
	peak  float64
	swing bool // it is the weapon in the air, which a clip's marks may give
}

// blowSounds gives what is heard as a blow of a weapon begins.
func blowSounds(f progress.Type, n, step int) []swung {
	if stem := laterStem(f, n); stem != "" {
		return []swung{{event: stem + "_start"}}
	}
	if name := skillName(f, n); name != "" {
		return []swung{{event: ofSkill(name, "_start")}}
	}
	switch f {
	case progress.Bow:
		return []swung{{event: "skills.arrow_start"}}
	case progress.FireStaff:
		return []swung{{event: "skills.fire_bolt_start"}, {"weapons.staff_swish", 0.05, true}}
	case progress.EmberCenser:
		return []swung{{event: "skills.hearth_mend_start"}, {"weapons.censer_swing", 0.14, true}}
	}
	switch step {
	case combat.StepSlashBack:
		return []swung{{"weapons.sword_swing", 0.12, true}}
	case combat.StepFinisher:
		return []swung{{"weapons.sword_finish", 0.23, true}}
	}
	return []swung{{"weapons.sword_chop", 0.12, true}}
}

// skillName gives the name a skill has among the sounds, from its place in
// its weapon, or "" for the basic attack.
func skillName(f progress.Type, n int) string {
	w := combat.Of(f)
	if n < 1 || w == nil {
		return ""
	}
	if stem := laterStem(f, n); stem != "" {
		return stem
	}
	s := w.Pick(n)
	if s == nil {
		return ""
	}
	switch s.ID {
	case "raise_shield":
		return "shield_raise"
	case "snare_arrow":
		return "snare"
	}
	return s.ID
}

// drawing is the player's own bow: it creaks while it is drawn, and glints
// when it is full.
func (d *director) drawing(g *game) {
	s := d.bodies[me]
	if s == nil {
		return
	}
	hands := up(g.player.Pos, 1.8)
	switch {
	case g.draw.on && !s.drawn:
		s.draw = d.cue("skills.bow_draw_start", hands)
	case !g.draw.on && s.drawn:
		d.out.End(s.draw, 0.04)
	}
	if g.fulls > s.fulls {
		d.cue("skills.bow_draw_end", hands)
	}
	s.drawn, s.fulls = g.draw.on, g.fulls
}

// waterDepth is how deep a body's feet are in water, 0 for not at all.
func waterDepth(w *world.World, feet [3]float64) float64 {
	x, y, z := int(math.Floor(feet[0])), int(math.Floor(feet[1]+0.05)), int(math.Floor(feet[2]))
	top := feet[1]
	for ; w.At(x, y, z).Liquid(); y++ {
		top = float64(y) + w.WaterHeight(x, y, z)
	}
	return max(0, top-feet[1])
}

// solidUnder says whether there is ground within reach under some feet.
func solidUnder(w *world.World, feet [3]float64, reach float64) bool {
	_, ok := blockUnder(w, feet, reach)
	return ok
}

// blockUnder gives the block a body stands on: that under the middle of its
// feet, or under an edge of them.
func blockUnder(w *world.World, feet [3]float64, reach float64) (world.BlockID, bool) {
	y := int(math.Floor(feet[1] - max(reach, 0.05)))
	for _, o := range [5][2]float64{{0, 0}, {0.4, 0.4}, {-0.4, 0.4}, {0.4, -0.4}, {-0.4, -0.4}} {
		if b := w.At(int(math.Floor(feet[0]+o[0])), y, int(math.Floor(feet[2]+o[1]))); b.Solid() {
			return b, true
		}
	}
	return world.Air, false
}

// groundUnder names what a body stands on, as the sounds name it.
func groundUnder(w *world.World, feet [3]float64) string {
	b, _ := blockUnder(w, feet, 0.05)
	return groundOf(b)
}
