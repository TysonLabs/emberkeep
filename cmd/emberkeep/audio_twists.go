package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The sounds of the Twists, the masteries and the shared skill parts
// (docs/audio.md, "Twists and shared parts"). A skill with a Twist keeps all
// of its own sounds; what the Twist adds is heard over them, with the sounds
// there are. A Twist is heard in one of these ways, or it goes on with its
// skill's (twistKeeps):
//
//	twistLayers  one more sound with the blow, from its hit
//	twistShows   what it leaves on the ground, as it is drawn
//	stateSounds, raisedSound, turned, stopped
//	             what the server says of the shared parts

// twistLayer is a sound a Twist adds to its blow, times times, every
// seconds apart from after seconds past the hit.
type twistLayer struct {
	event        string
	after, every float64
	times        int
}

var twistLayers = map[string]twistLayer{
	"umbrella":      {event: "skills.ember_shield_hit"},
	"come_here":     {event: "weapons.staff_swish"},
	"giant_swing":   {event: "weapons.sword_finish"},
	"fan_of_five":   {event: "skills.arrow_start"},
	"creeping_fire": {event: "skills.flame_line_start"},
	"two_straws":    {event: "herb_satchel.quick_sip_start", after: 0.5},
	"hiccups":       {event: "skills.leap_back_start", every: 1, times: 3},
	"group_hug":     {event: "weapons.staff_swish"},
}

// twistShow is how something a Twist leaves is heard: as it comes, while it
// is there, and as it goes.
type twistShow struct{ begins, goes, ends string }

var twistShows = map[string]twistShow{
	"downpour":        {begins: "skills.bow_draw_start"}, // the arrows hang and wait
	"eagle_hop":       {begins: "skills.bow_draw_end"},   // the next arrow is ready
	"light_path":      {"skills.weak_glow_start", "skills.weak_glow_loop", "skills.weak_glow_end"},
	"rocket":          {begins: "skills.fireball_start"},
	"fuse":            {"skills.flame_line_hit", "skills.flame_line_loop", ""},
	"snowball_effect": {"", "skills.fireball_travel", "skills.fireball_burst_hit"},
	"star_family":     {goes: "skills.fireball_travel"},
	"pop":             {begins: "skills.shield_bang_hit"},
	"keep_warm":       {begins: "skills.warm_glow_hit"},
	"pocket_ember":    {"skills.ember_ward_start", "skills.ember_ward_loop", ""},
	"pea_soup":        {"skills.drowsy_smoke_hit", "skills.drowsy_smoke_loop", "skills.drowsy_smoke_end"},
	"good_morning":    {goes: "skills.warm_glow_loop"},
}

// twistKeeps are the Twists that only do more of what their skill does, or
// take it along: its own sounds go on for longer, more often or on the move.
var twistKeeps = map[string]string{
	"spinning_top":       "each turn is a hit of Spin Slash",
	"following_cloud":    "the rain is heard where it goes",
	"hoop":               "the ring of fire burns round its keeper",
	"walking_ring":       "the ring is heard where it goes",
	"walking_teapot":     "the pot simmers where it goes",
	"pass_it_on":         "the glow is heard on the friend who has it",
	"three_little_fires": "each little fire flies and bursts as a Fireball",
	"popcorn":            "it ends in a Fireball's burst",
	"encore":             "the last arrows hit as the rain does",
	"late_bloom":         "the flowers open as the Ring of Embers does",
	"it_clings":          "the smell is heard on who carries it",
	"aaa_choo":           "it ends with the cloud's own burst",
}

// twistParts are the Twists that are heard from what the server says of a
// shared part, and which.
var twistParts = map[string]string{
	"aftershock":       "the second slam (slamAgain)",
	"low_wall":         "raisedSound",
	"the_whole_keep":   "raisedSound",
	"after_you":        "raisedSound",
	"parting_gift":     "raisedSound",
	"one_for_the_road": "raisedSound",
	"boing":            "turned, stopped",
	"boomerangs":       "turned",
	"ricochet":         "turned",
	"fire_curtain":     "stopped",
	"hurrah":           "stateSounds",
	"giggle_smoke":     "stateSounds",
	"the_whole_garden": "a friend is helped up (hits.revive)",
}

// stateSounds are heard as a state comes over a keeper or a creature. The
// others come with something that is heard already, or are a trouble that
// shows and does not sound.
var stateSounds = map[int]string{
	proto.StatusStaggered: "hits.weak_spot", // its poise breaks (#639)
	proto.StatusHeld:      "hits.pin",
	proto.StatusOpen:      "skills.weak_glow_start",
	proto.StatusHidden:    "skills.leap_back_end",
	proto.StatusHaste:     "skills.warm_glow_hit",
	proto.StatusSafe:      "skills.ember_ward_start",
	proto.StatusKeeps:     "building.take_small",
	proto.StatusDrinks:    "hits.heal",
}

// stateApart is how long the same state of many bodies is one sound, in
// seconds: a cloud takes a whole crowd at once.
const stateApart = 0.12

// partsHeard is what the director keeps of the shared parts.
type partsHeard struct {
	laid   map[int]raised
	states map[string]float64 // when each state's sound was last heard, on the game's clock
}

// raised is a thing that was laid, and how it goes.
type raised struct {
	at    [3]float64
	until float64
	ends  string
	loop  string // what is heard while it stands, once for all of a keeper's
	key   string
}

// ofSkill gives the event of a moment of a skill or its effect: _start,
// _hit, _loop, _travel or _end. A later weapon's name has its family in it
// (laterStem).
func ofSkill(name, moment string) string {
	if strings.Contains(name, ".") {
		return name + moment
	}
	return "skills." + name + moment
}

// twistBlow plays what a Twist adds to a blow that began since seconds ago
// and hits at hit on its clip.
func (d *director) twistBlow(g *game, who int, b bodyNow, since float64, hands [3]float64) (out []audio.Handle) {
	w := combat.Of(b.weapon)
	if w == nil || !b.weapon.Built() || b.n < 1 {
		return nil
	}
	l, ok := twistLayers[skillTwist(w.Twisted(g.twistsOf(who, b.weapon)).Pick(b.n))]
	if !ok {
		return nil
	}
	for i := range max(1, l.times) {
		out = append(out, d.out.Cue(audio.Cue{Event: l.event, Pos: hands, Gain: hitShare, Delay: max(0, b.hit-since) + l.after + l.every*float64(i)}))
	}
	return out
}

// twistSpot hears what a Twist leaves on the ground, and says whether it was
// that: a spot with an effect of its own is its skill's.
func (d *director) twistSpot(s spotLook, name string) bool {
	d.slamAgain(s)
	id := s.tw.id
	if id == "" {
		id = s.look
	}
	t, ok := twistShows[id]
	if name != "" || !ok || s.aimed || s.age < 0 {
		return name == ""
	}
	k := showKey{"twist " + id, s.id, false}
	if d.shows[k] == nil {
		if t.begins != "" && s.age < audio.Late && !d.first {
			d.cue(t.begins, s.at)
		}
		d.shows[k] = &showSound{event: t.goes, loop: fmt.Sprintf("%s %d", k.name, k.id), ends: t.ends}
	}
	sh := d.shows[k]
	sh.pos, sh.seen = s.at, true
	if t.goes != "" {
		d.out.Loop(sh.loop, sh.event, s.at, 1)
	}
	return true
}

// slamAgain is a slam's second blow (Aftershock): it lands a moment before
// the ground that shows it is over.
func (d *director) slamAgain(s spotLook) {
	if s.look != "aftershock" || !s.patch || !(s.length > 0) {
		return
	}
	k := showKey{"aftershock", s.id, false}
	sh := d.shows[k]
	if sh == nil {
		sh = &showSound{stopped: d.first || s.age > s.life-aroundFlash+audio.Late}
		d.shows[k] = sh
	}
	sh.pos, sh.seen = s.at, true
	if !sh.stopped && s.age >= s.life-aroundFlash {
		sh.stopped = true
		sin, cos := math.Sincos(s.yaw)
		d.cue("skills.shield_slam_hit", [3]float64{s.at[0] + cos*s.length/2, s.at[1], s.at[2] + sin*s.length/2})
	}
}

// raisedSound gives how a laid thing is heard as it comes, as someone takes
// it or sets it off, and as it goes by itself; "" for not at all.
func raisedSound(e proto.Laid) (comes, taken, goes string) {
	if m, ok := laterLaid(e); ok {
		return m.begins, "", m.ends
	}
	switch e.What {
	case proto.LaidWall, proto.LaidPillar:
		if friendsPass(e) {
			return "building.place_leaves", "building.break_leaves", "building.break_leaves"
		}
		return "building.place_stone", "building.break_stone", "building.break_stone"
	case proto.LaidTrap:
		return "building.place_small", "hits.pin", ""
	case proto.LaidPickup:
		if e.Type == progress.HerbSatchel {
			return "herb_satchel.quick_sip_end", "herb_satchel.quick_sip_start", ""
		}
		return "", "building.take_small", "" // a Pocket Ember glows as it is drawn
	}
	return "", "", ""
}

// partsHears takes what the server says of the shared parts, before the game
// does. What it tells on the way into a world was there before.
func (d *director) partsHears(g *game, e proto.Event) {
	switch e := e.(type) {
	case proto.Laid:
		if e.Skill == giantSkill {
			return // the Old Keeper's shield (audio_together.go)
		}
		comes, _, goes := raisedSound(e)
		if comes != "" && !d.first {
			d.stamped(g, comes, up(e.Pos, 0.5), e.From)
		}
		if d.parts.laid == nil {
			d.parts.laid = map[int]raised{}
		}
		if goes != "" && len(d.parts.laid) < maxLaid {
			r := raised{at: up(e.Pos, 0.5), until: e.Until, ends: goes}
			if m, ok := laterLaid(e); ok && d.out.Has(m.goes) {
				r.loop, r.key = m.goes, fmt.Sprintf("laid %d %s", e.Who, m.goes)
			}
			d.parts.laid[e.ID] = r
		}
	case proto.LaidGone:
		delete(d.parts.laid, e.ID)
		l, ok := g.parts.embers[e.ID]
		if s := g.parts.laid[e.ID]; s != nil {
			l, ok = s.Laid, true
		}
		if !ok || d.first {
			return
		}
		_, taken, goes := raisedSound(l)
		if e.By > 0 {
			goes = taken
		}
		if goes != "" {
			d.stamped(g, goes, up(l.Pos, 0.5), e.At)
		}
	case proto.Status:
		d.stateComes(g, e)
	case proto.ShotTurned:
		n := g.laterTurned(e)
		if n == "" {
			n = turned(e.How)
		}
		if n != "" && !d.first {
			d.stamped(g, n, e.Pos, e.At)
		}
	case proto.LobStopped:
		if !d.first {
			d.stamped(g, stopped(e.Back), e.Pos, e.At)
		}
	}
}

// turned gives how a shot that goes another way is heard.
func turned(how int) string {
	switch how {
	case proto.ShotReturns:
		return "weapons.staff_swish"
	case proto.ShotHops:
		return "hits.light"
	case proto.ShotBounces:
		return "hits.metal"
	case proto.ShotBack:
		return "weapons.shield_block"
	case proto.ShotSticks:
		return "skills.arrow_hit"
	case proto.ShotCaught:
		return "building.take_small"
	}
	return ""
}

// stopped gives how a thrown thing stopped in the air is heard: turned back,
// or burned up.
func stopped(back bool) string {
	if back {
		return "weapons.shield_block"
	}
	return "hits.burn"
}

// stateComes hears a state that was not there before.
func (d *director) stateComes(g *game, e proto.Status) {
	now := g.sclock.server(g.now())
	on := e.Until > now || e.What == proto.StatusKeeps && e.Amount > 0
	if d.first || !on || e.What < 0 || e.What >= proto.Statuses || (e.Who > 0) == (e.Thing > 0) {
		return
	}
	was, at := g.parts.keepers[e.Who], [3]float64{}
	event := stateSounds[e.What]
	if e.Who > 0 {
		p, ok := d.of(g, e.Who)
		if !ok {
			return
		}
		at = up(p, 1.5)
	} else {
		t := g.things[e.Thing]
		if t == nil {
			return
		}
		switch e.What {
		case proto.StatusStaggered:
			if !freshBreak(e) || now-e.At > breakFresh {
				return // it broke before this game saw it
			}
		case proto.StatusHeld, proto.StatusOpen:
			if g.reels(e.Thing, now) {
				return // they come with a stagger, which has its own sound
			}
		}
		was, at = g.parts.things[e.Thing], up(t.pos, 1)
		if t.beast != nil {
			at = up(t.beast.shown, max(t.beast.top, 1)/2)
		}
		if e.What == proto.StatusRoar {
			if !freshRoar(e) || now-e.At > breakFresh {
				return // it roared before this game saw it
			}
			event = "creatures." + voiceOf(t.kind) + "_windup" // in its own voice (#635)
		}
		if n := "creatures." + voiceOf(t.kind) + "_idle"; (e.What == proto.StatusWander || moodClips[e.What] != "" && !d.out.Has("creatures."+voiceOf(t.kind)+"_"+moodWords[e.What])) && d.out.Has(n) {
			event = n // it giggles, in its own voice
		} else if e.What == proto.StatusAlert && e.Amount > 0 && d.out.Has(n) {
			event = n // one of a pack calls out for all (#670)
		}
	}
	if event == "" || e.What != proto.StatusDrinks && was != nil && (was.until[e.What] > now || e.What == proto.StatusKeeps && was.amount[e.What] >= e.Amount) {
		return
	}
	if d.parts.states == nil {
		d.parts.states = map[string]float64{}
	}
	if last, ok := d.parts.states[event]; e.What != proto.StatusStaggered && ok && g.now()-last < stateApart && g.now() >= last {
		return
	}
	d.parts.states[event] = g.now()
	d.stamped(g, event, at, e.At)
}

// partsOver hears the raised things whose time is up.
func (d *director) partsOver(now float64) {
	var gone []string // a fence's pieces go as one
	for id, l := range d.parts.laid {
		if now < l.until {
			if l.loop != "" {
				d.out.Loop(l.key, l.loop, l.at, 1)
			}
			continue
		}
		if d.passed(l.until, now) && !slices.Contains(gone, l.ends) {
			d.cue(l.ends, l.at)
			gone = append(gone, l.ends)
		}
		delete(d.parts.laid, id)
	}
}
