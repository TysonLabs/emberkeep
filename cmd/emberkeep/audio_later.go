package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/footing"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The sounds of the weapons after the first four (docs/audio.md, "A later
// weapon"). Each has a family of its own, data/audio/events/<weapon>.json,
// with <weapon>.<skill>_<moment> for each skill and for the basic attack.
// Nothing here names a weapon: what a skill's data says it does tells when it
// hits, and a weapon that is heard another way says so in its own file
// (weaponLook.sounds).

// weaponSounds is what is heard of a later weapon in another way than its
// skills' data says. Every field may be left out.
type weaponSounds struct {
	// onHurt says of a skill, or of the basic attack by its name in small
	// letters, whether its _hit is each body it hurts, or the blow itself.
	onHurt map[string]bool
	// shot and spot say how one of its shots and one of what it puts on the
	// ground is heard. stem is <weapon>.<skill>, and m what it would be.
	shot func(stem string, s shotLook, m moments) moments
	spot func(stem string, s spotLook, m moments) moments
	// laid says how one of the things it raises is heard: as it comes, while
	// it stands and as it goes. Without it, it is heard as stone.
	laid func(stem string, e proto.Laid) moments
	// turned gives how one of its shots that sticks, or is caught, is heard.
	turned map[int]string
	// flies are its skills that take the body somewhere: _travel is heard on
	// the way, and _end, after _hit if it has one, as it lands, this many
	// seconds after the blow's hit.
	flies map[string]float64
	// hears takes each event of the server, before the game does.
	hears func(d *director, g *game, e proto.Event)
	// after is a sound that follows its basic attack's hit: a crank.
	after string
}

// moments are the events of something that is seen: as it comes, while it is
// there and as it goes. "" is none, and one that is not in the files is
// silent.
type moments struct{ begins, goes, ends string }

// laterStem gives what the events of a skill of a later weapon begin with,
// "great_axe.big_chop", or of its basic attack for 0; "" for the first four's.
func laterStem(f progress.Type, n int) string {
	if f < progress.Basics || !f.Built() {
		return ""
	}
	w := combat.Of(f)
	if n < 1 {
		return f.ID() + "." + strings.ReplaceAll(strings.ToLower(w.Basic.Name), " ", "_")
	}
	if s := w.Pick(n); s != nil {
		return f.ID() + "." + s.ID
	}
	return ""
}

// laterRounds gives the skill of a later weapon that a circle round a body,
// which has only the name of its effect, is of.
var laterRounds = func() map[string]string {
	return map[string]string{}
}()

func laterRound(ability string) string {
	if len(laterRounds) == 0 {
		for _, f := range progress.AllBuilt() {
			for i, w := 0, combat.Of(f); f >= progress.Basics && i < len(w.Skills); i++ {
				if a := skillLooks[w.Skills[i].ID].around; a != "" {
					laterRounds[a] = laterStem(f, i+1)
				}
			}
		}
	}
	return laterRounds[ability]
}

// laterHurts says whether a later weapon's skill is heard to hit on each body
// it hurts: a swing, a wave that rolls, or a shot that goes on. The others hit
// as they land.
func (d *director) laterHurts(f progress.Type, n int) bool {
	stem := laterStem(f, n)
	if stem == "" {
		return false
	}
	if l := lookAt(f); l != nil {
		if on, ok := l.sounds.onHurt[stem[len(f.ID())+1:]]; ok {
			return on
		}
	}
	s := &combat.Of(f).Basic
	if n > 0 {
		s = combat.Of(f).Pick(n)
	}
	switch {
	case n > 0 && s.Recall != nil:
		return true
	case s.Shot != nil:
		return d.out.Has(stem+"_end") && s.Shot.Pin == 0
	case s.Wave != nil:
		return true
	case s.Spot != nil, s.Skips != nil, s.Around > 0 && s.Held == nil:
		return false
	}
	return s.Harm > 0
}

// laterHeard is what the director keeps of the later weapons.
type laterHeard struct {
	last  map[string]float64 // when an event was last heard, on the game's clock
	nth   map[string]int     // and which of a row of them it was
	going map[int]timed      // by the creature: a sound that lasts as long as its state
}

type timed struct {
	loop, ends string
	until      float64
	pos        [3]float64
}

const (
	// sameHit is how long one moment of a skill is one sound, in seconds: its
	// blow, its ground and all whom it reaches are told of apart.
	sameHit = 0.2
	// rowOf is how long the next of a row of sounds may take: _hit_1 to _hit_4.
	rowOf = 1.3
	// rowOfStarts is the same for a skill that is used again and again: the
	// three stars of a shape.
	rowOfStarts = 8.0
	// settles is how long after its hit a body that landed is heard to end.
	settles = 0.4
)

// later plays an event of a later weapon, if there is one: once for all that
// is told of it at the same moment, and the next of a row for a name with
// numbers.
func (d *director) later(g *game, event string, pos [3]float64) {
	if event == "" {
		return
	}
	row := !d.out.Has(event)
	if row && !d.out.Has(event+"_1") {
		return
	}
	if d.laters.last == nil {
		d.laters.last, d.laters.nth = map[string]float64{}, map[string]int{}
	}
	now := g.now()
	last, before := d.laters.last[event]
	if before && now >= last && now-last < sameHit {
		return
	}
	d.laters.last[event] = now
	if row {
		n, within := 1, rowOf
		if strings.HasSuffix(event, "_start") {
			within = rowOfStarts
		}
		if before && now >= last && now-last < within && d.out.Has(fmt.Sprintf("%s_%d", event, d.laters.nth[event]+1)) {
			n = d.laters.nth[event] + 1
		}
		d.laters.nth[event] = n
		event = fmt.Sprintf("%s_%d", event, n)
	}
	d.cue(event, pos)
}

// rowGoes says whether a row of sounds has more to come: a ball that hops on
// has not given up.
func (d *director) rowGoes(event string) bool {
	return d.out.Has(event+"_1") && d.out.Has(fmt.Sprintf("%s_%d", event, d.laters.nth[event]+1))
}

// laterShot hears a later weapon's shot, and says whether it was one.
func (d *director) laterShot(g *game, s shotLook) bool {
	stem := laterStem(s.family, s.skill)
	if stem == "" {
		return false
	}
	if s.stuck {
		return true
	}
	m := moments{stem + "_release", stem + "_travel", stem + "_hit"}
	if d.laterHurts(s.family, s.skill) {
		m.ends = stem + "_end"
	}
	if l := lookAt(s.family); l != nil && l.sounds.shot != nil {
		m = l.sounds.shot(stem, s, m)
	}
	if n := recallOf(s.family); s.home && n > 0 {
		stem = laterStem(s.family, n)
		m = moments{goes: stem + "_travel"}
	}
	k := showKey{stem, s.id, true}
	if d.shows[k] == nil && s.stopped < 0 && !d.first {
		d.later(g, m.begins, s.at)
	}
	sh := d.showAs(k, m.goes, s.at, s.stopped < 0)
	if s.stopped >= 0 && !sh.stopped {
		sh.stopped = true
		if s.stopped < audio.Late {
			d.may(m.ends, s.at) // three seeds land one by one
		}
	}
	return true
}

// recallOf gives the place of the skill that calls a weapon's shots home, or 0.
func recallOf(f progress.Type) int {
	if w := combat.Of(f); w != nil {
		for i := range w.Skills {
			if w.Skills[i].Recall != nil {
				return i + 1
			}
		}
	}
	return 0
}

// laterSpot hears what a later weapon puts on the ground, and says whether it
// was that.
func (d *director) laterSpot(g *game, s spotLook) bool {
	stem := laterStem(s.family, s.skill)
	if s.ability != "" { // round a body, from its own blow
		if stem = laterRound(s.ability); stem == "" {
			return laterStem(s.family, 0) != "" // it gathers, or rides
		}
	}
	switch {
	case stem == "":
		return false
	case s.aimed, s.mix != "", s.age < 0, s.ward:
		return true
	}
	m := moments{stem + "_hit", stem + "_loop", stem + "_end"}
	if s.ability == "" {
		if d.laterHurts(s.family, s.skill) {
			m.begins = ""
		}
		if !d.out.Has(m.goes) {
			if sk := combat.Of(s.family).Pick(s.skill); sk != nil && sk.Wave != nil {
				m.goes = stem + "_travel"
			}
		}
		if sk := combat.Of(s.family).Pick(s.skill); s.skill > 0 && sk != nil && sk.Held != nil {
			m.goes, m.ends = "", "" // from the hands that hold it (laterBlow)
		} else if sk != nil && s.skill > 0 && sk.Parry != nil {
			m.begins = "" // as it turns something (laterStops)
		}
		if l := lookAt(s.family); l != nil && l.sounds.spot != nil {
			m = l.sounds.spot(stem, s, m)
		}
	}
	at := s.at
	if s.length > 0 {
		sin, cos := math.Sincos(s.yaw)
		at = [3]float64{at[0] + cos*s.length/2, at[1], at[2] + sin*s.length/2}
	}
	k := showKey{stem, s.id, false}
	if d.shows[k] == nil && s.age < audio.Late && !(d.first && s.age == 0) {
		d.later(g, m.begins, at)
	}
	sh := d.showAs(k, m.goes, at, true)
	sh.later, sh.ends, sh.row = true, m.ends, m.begins
	return true
}

// showAs keeps something that is seen and its loop, by its event, going for
// this frame.
func (d *director) showAs(k showKey, event string, pos [3]float64, on bool) *showSound {
	sh := d.shows[k]
	if sh == nil {
		sh = &showSound{}
		if event != "" && d.out.Has(event) {
			sh.event, sh.loop = event, fmt.Sprintf("%s %d %v", k.name, k.id, k.shot)
		}
		d.shows[k] = sh
	}
	sh.pos, sh.seen = pos, true
	if on && sh.loop != "" {
		d.out.Loop(sh.loop, sh.event, pos, 1)
	}
	return sh
}

// laterGone hears something of a later weapon go.
func (d *director) laterGone(g *game, sh *showSound) {
	if !d.rowGoes(sh.row) {
		d.later(g, sh.ends, sh.pos)
	}
}

// laterBlow hears a later weapon's blow from its hit on: what its basic attack
// does after it, and a skill that is held, until it is let go.
func (d *director) laterBlow(g *game, who int, s *bodySound, b bodyNow, act bool, since float64, hands [3]float64) {
	// Its clip goes round and round while it is held (holding).
	if s.held != "" && (!act || b.seed != s.seed || b.anim.Tucked() || !b.anim.Holding()) {
		d.later(g, s.held+"_end", hands)
		s.held = ""
	}
	stem := laterStem(b.weapon, b.n)
	if stem == "" || !act {
		return
	}
	if l := lookAt(b.weapon); l != nil && b.n > 0 && b.seed == s.seed {
		if after, ok := l.sounds.flies[stem[len(b.weapon.ID())+1:]]; ok {
			d.laterFlies(g, who, stem, b, s.since, since, b.hit+after)
		}
	}
	if l := lookAt(b.weapon); s.going && since >= b.hit && b.n < 1 && l != nil && l.sounds.after != "" {
		s.swing = append(s.swing[:0], d.cue(l.sounds.after, hands))
	}
	if sk := combat.Of(b.weapon).Pick(b.n); b.n > 0 && sk != nil && sk.Held != nil && since >= b.hit && b.anim.Holding() {
		s.held = stem
	}
	if s.held != "" && d.out.Has(s.held+"_loop") {
		d.out.Loop(fmt.Sprintf("held %d", who), s.held+"_loop", hands, 1)
	}
}

// laterFlies hears a body on its way, and as it lands.
func (d *director) laterFlies(g *game, who int, stem string, b bodyNow, was, since, lands float64) {
	if since < lands {
		if d.out.Has(stem + "_travel") {
			d.out.Loop(fmt.Sprintf("flies %d", who), stem+"_travel", up(b.pos, 1), 1)
		}
		return
	}
	if was >= lands {
		return
	}
	end := audio.Cue{Event: stem + "_end", Pos: b.pos}
	if d.out.Has(stem+"_hit") && !d.laterHurts(b.weapon, b.n) {
		d.later(g, stem+"_hit", b.pos)
		end.Delay = settles
	}
	d.out.Cue(end)
}

// laterTurned gives how a later weapon's shot that is turned is heard in its
// own way, or "".
func (g *game) laterTurned(e proto.ShotTurned) string {
	if f := g.flights[e.ID]; f != nil {
		if l := lookAt(f.shot.Family); l != nil {
			return l.sounds.turned[e.How]
		}
	}
	return ""
}

// laterHears hears what the server says of the later weapons.
func (d *director) laterHears(g *game, e proto.Event) {
	if d.first {
		return
	}
	switch e := e.(type) {
	case proto.LobStopped:
		d.laterStops(g, e.Pos)
	case proto.ShotTurned:
		if e.How == proto.ShotBack {
			d.laterStops(g, e.Pos)
		}
	}
	for _, l := range weaponLooks {
		if l != nil && l.sounds.hears != nil && l.of.Built() {
			l.sounds.hears(d, g, e)
		}
	}
}

// laterStops hears a later weapon's skill that stops or turns what is thrown,
// from the ground of it that the thing came to.
func (d *director) laterStops(g *game, at [3]float64) {
	now := g.sclock.server(g.now())
	for _, s := range g.spots {
		stem := laterStem(s.Family, s.Skill)
		if stem == "" || now < s.From || now > s.Until || math.Hypot(at[0]-s.At[0], at[2]-s.At[2]) > max(s.Radius, s.Length)+spotMargin {
			continue
		}
		sk := combat.Of(s.Family).Pick(s.Skill)
		switch {
		case s.Skill < 1 || sk == nil:
		case sk.Parry != nil:
			d.later(g, stem+"_hit", at)
			return
		case sk.Spot != nil && sk.Spot.Shots != nil:
			d.later(g, stem+"_stop_hit", at)
			return
		}
	}
}

// lasts begins a sound that goes on as long as a creature's state does.
func (d *director) lasts(g *game, thing int, stem string, until float64) {
	t := g.things[thing]
	if t == nil {
		return
	}
	if d.laters.going == nil {
		d.laters.going = map[int]timed{}
	}
	d.laters.going[thing] = timed{loop: stem + "_loop", ends: stem + "_end", until: until, pos: t.pos}
}

// wakes ends one before its time.
func (d *director) wakes(thing int) {
	if l, ok := d.laters.going[thing]; ok {
		l.until = 0
		d.laters.going[thing] = l
	}
}

// lastsOver keeps those going, and ends them.
func (d *director) lastsOver(g *game, now float64) {
	for id, l := range d.laters.going {
		if t := g.things[id]; t != nil && now < l.until {
			l.pos = t.pos
			if t.beast != nil {
				l.pos = t.beast.shown
			}
			d.laters.going[id] = l
			d.out.Loop(fmt.Sprintf("lasts %d", id), l.loop, l.pos, 1)
			continue
		}
		if g.things[id] != nil {
			d.later(g, l.ends, l.pos)
		}
		delete(d.laters.going, id)
	}
}

// laterStruck gives the later weapon's skill that hurt a thing, if it is one
// that is heard on each body it hurts: a shot in the air, some ground, or the
// blow of the body itself.
func (d *director) laterStruck(g *game, e proto.Hurt, t *seen, now float64) string {
	switch e.Cause {
	case proto.CauseShot:
		for _, f := range g.flights {
			n := f.shot.Skill
			if back := recallOf(f.shot.Family); f.home && back > 0 {
				n = back
			}
			if f.shot.Who == e.By && d.laterHurts(f.shot.Family, n) && shotCouldHit(f, t, now) {
				return laterStem(f.shot.Family, n)
			}
		}
	case proto.CauseSpot:
		for _, s := range g.spots {
			if s.Who == e.By && !s.Heal && d.laterHurts(s.Family, s.Skill) && now >= s.From-shotHitWindow && now <= s.Until+shotHitWindow && spotCouldHit(g.valley, s, t) {
				return laterStem(s.Family, s.Skill)
			}
		}
	case proto.CauseBlow:
		if b := d.bodies[e.By]; b != nil && b.act != nil && d.laterHurts(b.weapon, b.n) {
			return laterStem(b.weapon, b.n)
		}
	}
	return ""
}

// spotCouldHit says whether a spot covers a thing. A keeper can have a
// projectile and more than one lasting ground effect in the world together;
// the Hurt's cause and the ground it covers distinguish their sounds.
func spotCouldHit(w *world.World, s proto.Spot, t *seen) bool {
	form := s.Form
	if s.Length > 0 {
		form = combat.Strip
	}
	a := combat.Area{
		Form: form, At: s.At, Radius: s.Radius, Length: s.Length, Width: s.Width,
		Facing: s.Yaw, Arc: s.Arc, Inner: s.Inner,
		B: [2]float64{s.Points[0][0], s.Points[0][2]}, C: [2]float64{s.Points[1][0], s.Points[1][2]},
	}
	return footing.Inside(w, a, t.pos, spotMargin)
}

// laterLaid gives how a thing that a later weapon raised is heard, if it says
// so itself.
func laterLaid(e proto.Laid) (moments, bool) {
	stem := laterStem(e.Type, e.Skill)
	l := lookAt(e.Type)
	if stem == "" || l == nil || l.sounds.laid == nil || e.What != proto.LaidWall && e.What != proto.LaidPillar {
		return moments{}, false
	}
	return l.sounds.laid(stem, e), true
}
