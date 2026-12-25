package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// neverHeard are the events of the later weapons that nothing plays, and why.
// A new weapon's sounds are not on it: they play, or its worker says here why
// not.
var neverHeard = map[string]string{
	"herb_satchel.stinky_cloud_travel": "the jar lands at once: the server has no flight for it",
}

// laterPlays plays what the server tells of a weapon's skills, as its data
// says it, and what of it only its own file knows, and gives all that was
// heard.
func laterPlays(t *testing.T, f progress.Type) map[string]bool {
	heard := map[string]bool{}
	w := combat.Of(f)
	const thing, friend = 40, 2
	play := func(seconds float64, tell func(g *game, now float64) []proto.Event) {
		g := fighter()
		setNow(g, 100)
		g.others = map[int]*other{friend: {weapon: f, shown: g.player.Pos, pos: g.player.Pos, fighting: true}}
		g.things = map[int]*seen{thing: {kind: proto.Dummy, pos: [3]float64{ownX + 3, 11, ownZ + 0.5}, health: 900, most: 900, struck: 1e9}}
		h, frame := listening(t, g)
		// A Spot is told of when it begins, so one that comes later waits: what
		// is told sets the game's clock.
		events := tell(g, g.sclock.server(g.now()))
		for range int(seconds * 60) {
			now := g.sclock.server(g.now())
			events = slices.DeleteFunc(events, func(e proto.Event) bool {
				if s, ok := e.(proto.Spot); ok && s.From > now {
					return false
				}
				g.hear([]proto.Event{e})
				return true
			})
			o := g.others[friend]
			o.anim.Advance(pose.Input{Ground: true, Ready: true}, 1.0/60)
			o.held1.pass(&o.anim, 1.0/60)
			frame(1.0 / 60)
			for _, e := range h.loops {
				heard[e] = true
			}
		}
		for _, e := range h.take() {
			heard[e] = true
		}
	}
	at := [3]float64{ownX + 3, 11, ownZ + 0.5}
	id := 100
	spot := func(n int, now, after, seconds, radius float64, more func(*proto.Spot)) proto.Event {
		id++
		e := proto.Spot{ID: id, Who: friend, Family: f, Skill: n, At: at, Radius: radius, From: now + after, Until: now + after + seconds}
		if more != nil {
			more(&e)
		}
		return e
	}
	shot := func(n int, now, speed float64) []proto.Event {
		id++
		from := at
		from[0] -= 6
		return []proto.Event{proto.Shot{ID: id, Who: friend, Family: f, Skill: n, From: from, Dir: [3]float64{1, 0, 0}, Speed: speed, Range: 8, At: now},
			proto.ShotEnded{ID: id, Pos: at, Hit: proto.HitThing, Thing: thing}}
	}
	for n := range len(w.Skills) + 1 {
		s := &w.Basic
		if n > 0 {
			s = w.Pick(n)
		}
		play(6, func(g *game, now float64) []proto.Event {
			return []proto.Event{proto.Blow{Who: friend, Family: f, Skill: n, Seed: 5}}
		})
		play(1.5, func(g *game, now float64) (out []proto.Event) { // the blow hurts somebody
			out = append(out, proto.Blow{Who: friend, Family: f, Skill: n, Seed: 5})
			if s.Shot != nil {
				out = append(out, shot(n, now, s.Shot.Speed)...)
			}
			return out
		})
		g := fighter()
		setNow(g, 100)
		g.others = map[int]*other{friend: {weapon: f, shown: g.player.Pos, fighting: true}}
		g.things = map[int]*seen{thing: {kind: proto.Dummy, pos: at, health: 900, most: 900}}
		h, frame := listening(t, g)
		g.hear([]proto.Event{proto.Blow{Who: friend, Family: f, Skill: n, Seed: 5}})
		frame(1.0 / 60)
		g.hear([]proto.Event{proto.Hurt{ID: thing, By: friend, Harm: 5, Health: 800}})
		for _, e := range h.take() {
			heard[e] = true
		}
		if sp := s.Spot; sp != nil {
			play(sp.Seconds+0.5, func(_ *game, now float64) []proto.Event {
				return []proto.Event{spot(n, now, 0, sp.Seconds, max(sp.Radius, 1), func(e *proto.Spot) {
					e.Heal = sp.Heal > 0 || sp.Ward != nil
					if sp.Strip != nil {
						e.Radius, e.Length, e.Width = 0, sp.Strip.Length, sp.Strip.Width
					}
				})}
			})
		}
		if s.Wave != nil {
			play(2, func(_ *game, now float64) []proto.Event {
				return []proto.Event{spot(n, now, 0, 1.2, 0, func(e *proto.Spot) { e.Length, e.Width, e.Patch = s.Wave.Length, s.Wave.Width, true })}
			})
		}
		if k := s.Skips; k != nil {
			play(3, func(_ *game, now float64) (out []proto.Event) {
				for i := range k.Count {
					out = append(out, spot(n, now, 0.1+float64(i)*k.Every, 0.25, k.Radius, func(e *proto.Spot) { e.Patch = true }))
				}
				return out
			})
		}
	}
	patch := func(e *proto.Spot) { e.Patch = true }
	helps := func(e *proto.Spot) { e.Patch, e.Heal, e.Follow = true, true, friend }
	switch f { // what only their own parts tell
	case progress.GreatAxe:
		play(1, func(_ *game, now float64) []proto.Event {
			return []proto.Event{spot(axeChop, now, 0, 0.4, 0, func(e *proto.Spot) { e.Length, e.Width, e.Patch = 5, 2.5, true }), spot(axeBreaker, now, 0, 0.3, 4, patch)}
		})
	case progress.Crossbow:
		play(3, func(_ *game, now float64) []proto.Event { return []proto.Event{spot(xbowPin, now, 0, 2, 1, patch)} })
		play(4, func(_ *game, now float64) []proto.Event {
			return append([]proto.Event{spot(xbowWindUp, now, 0.1, 0.2, 1.5, patch), spot(xbowWindUp, now, 0.7, 0.2, 1.8, patch), spot(xbowWindUp, now, 1.3, 0.2, 2, patch)},
				shot(xbowWindUp, now, 34)...)
		})
	case progress.Sling:
		play(2, func(_ *game, now float64) (out []proto.Event) {
			for _, n := range []int{slingPot, slingJam} {
				out = append(out, spot(n, now, 0, 0.4, 2.5, func(e *proto.Spot) { e.Patch, e.Points[0] = true, [3]float64{ownX, 11, ownZ} }))
			}
			return out
		})
		for k := range slingGrounds {
			play(1, func(_ *game, now float64) []proto.Event {
				e := shot(0, now, 30)
				t.Cleanup(func() { delete(slingSeen, id) })
				return e
			})
			stem := laterStem(f, 0)
			slingKeep(7, &slingSaw{ground: k})
			heard[scoopHeard(stem, shotLook{id: 7}, moments{}).ends] = true
		}
	case progress.FrostStaff:
		play(1, func(_ *game, now float64) []proto.Event {
			return []proto.Event{spot(frostPath, now, 0, 4, 0, func(e *proto.Spot) { e.At[0], e.Length, e.Width = ownX, 10, 3 }),
				proto.Status{Thing: thing, What: proto.StatusHeld, By: friend, Until: now + 1, At: now}}
		})
		play(3, func(_ *game, now float64) []proto.Event {
			return []proto.Event{spot(frostSnap, now, 0, 2, 1, patch), spot(3, now, 0, 1.5, 7, nil), proto.LobStopped{Pos: at, Ground: at, At: now}}
		})
		play(1, func(g *game, _ float64) []proto.Event {
			g.flashAround(friend, 7, g.player.Pos, w.Pick(frostSnap))
			return nil
		})
	case progress.WardingBell:
		play(2, func(_ *game, now float64) []proto.Event { return shot(0, now, 10) })
		play(3, func(_ *game, now float64) []proto.Event {
			return []proto.Event{spot(bellBigBell, now, 1, 0.9, 5, helps), spot(bellMyOwn, now, 0, 2, 1, helps),
				spot(bellRingBack, now, 0, 1.5, 5, nil), proto.LobStopped{Back: true, Pos: at, Ground: at, At: now},
				proto.Status{Thing: thing, What: proto.StatusAsleep, By: friend, Until: now + 1, At: now}}
		})
		play(1, func(g *game, now float64) []proto.Event {
			g.hear([]proto.Event{spot(bellMyOwn, now, 0, 8, 1, helps), proto.Warded{Who: friend, By: friend, Left: 30, Until: now + 8}})
			return []proto.Event{proto.Warded{Who: friend, Left: 20, Until: now + 8}}
		})
		play(3, func(_ *game, now float64) (out []proto.Event) {
			for i := range 3 {
				out = append(out, spot(bellEvening, now, 0.5*float64(i), 0.9, 3+float64(i), helps))
			}
			return out
		})
	case progress.TwinDaggers:
		follows := func(e *proto.Spot) { e.Patch, e.Follow = true, friend }
		cut := func(now float64) proto.Event {
			return proto.Hurt{ID: thing, By: friend, Harm: 3, Health: 800, Cause: proto.CauseSpot}
		}
		play(4, func(_ *game, now float64) []proto.Event {
			return []proto.Event{spot(daggersCoat, now, 0, 3, 0.8, patch), spot(daggersCoat, now, 0.5, 0.35, 1.5, patch)}
		})
		play(4, func(g *game, now float64) []proto.Event {
			g.hear([]proto.Event{spot(daggersBoo, now, 0, 3, 0.8, follows)})
			return []proto.Event{cut(now)}
		})
		play(4, func(g *game, now float64) []proto.Event {
			g.hear([]proto.Event{spot(daggersButtons, now, 0, 3, 3, nil)})
			return []proto.Event{cut(now)}
		})
	case progress.ThrowingAxes:
		play(2, func(g *game, now float64) []proto.Event {
			g.hear(shot(0, now, 24)[:1])
			back := proto.ShotTurned{ID: id, How: proto.ShotReturns, Pos: at, Dir: [3]float64{-1, 0, 0}, Speed: 5, Range: 8, At: now}
			g.hear([]proto.Event{proto.ShotTurned{ID: id, How: proto.ShotSticks, Pos: at, At: now}, back})
			return nil
		})
		play(1, func(g *game, now float64) []proto.Event {
			g.hear(shot(0, now, 24)[:1])
			return []proto.Event{proto.ShotTurned{ID: id, How: proto.ShotCaught, Pos: at, At: now}}
		})
		g := fighter()
		setNow(g, 100)
		h, frame := listening(t, g)
		g.things = map[int]*seen{thing: {kind: proto.Dummy, pos: at, health: 900, most: 900}}
		for range 4 { // from head to head
			now := g.sclock.server(g.now())
			s := shot(cleaverPans, now, 40)[0].(proto.Shot)
			s.From = at
			g.flights = nil
			g.hear([]proto.Event{s, proto.Hurt{ID: thing, By: friend, Harm: 5, Health: 800, Cause: proto.CauseShot}})
			for range 20 {
				frame(1.0 / 60)
			}
		}
		for _, e := range h.take() {
			heard[e] = true
		}
	case progress.StoneWand:
		laid := func(n int, now, after float64) proto.Event {
			id++
			return proto.Laid{ID: id, Who: friend, What: proto.LaidWall, Type: f, Skill: n, Pos: at, Size: [3]float64{2, 2, 1}, From: now + after, Until: now + after + 1}
		}
		play(3, func(_ *game, now float64) []proto.Event {
			return []proto.Event{spot(wandUp, now, 0, 0.35, 2, patch), laid(wandUp, now, 0), spot(wandWall, now, 0, 0.35, 2, patch), laid(wandWall, now, 0),
				laid(wandStones, now, 0), laid(wandStones, now, 0.07)}
		})
		play(4, func(_ *game, now float64) []proto.Event {
			fall := func(e *proto.Spot) { e.Length, e.Width, e.Radius = 8, 4, 0 }
			return []proto.Event{spot(wandTower, now, 0, 1, 1, nil), spot(wandTower, now, 1, 1.5, 0, fall),
				spot(wandTower, now, 1.5, 0.35, 0, func(e *proto.Spot) { fall(e); e.Patch = true })}
		})
	case progress.StormRod:
		play(4, func(_ *game, now float64) (out []proto.Event) {
			for i := range 4 {
				out = append(out, spot(stormLeap, now, 0.4*float64(i), 0.35, 0.6, func(e *proto.Spot) { e.Patch, e.Inner = true, 4 }))
			}
			for i := range 5 {
				out = append(out, spot(stormSocks, now, 0.3*float64(i), 2, 0.6, func(e *proto.Spot) { e.Follow, e.Inner = friend, float64(i) }))
			}
			return append(out, spot(stormSocks, now, 2.5, 0.35, 3, patch), spot(stormVane, now, 0, 3, 5, nil), spot(stormVane, now, 1, 0.35, 0.6, patch))
		})
		play(8, func(_ *game, now float64) (out []proto.Event) {
			for i := range 3 {
				out = append(out, spot(stormJoin, now, 2*float64(i), 6-2*float64(i), 0.5, patch))
			}
			star := func(e *proto.Spot) {
				e.Patch, e.Form = true, proto.Triangle
				e.Points = [2][3]float64{{at[0] + 4, at[1], at[2]}, {at[0], at[1], at[2] + 4}}
			}
			return append(out, spot(stormJoin, now, 4, 0.3, 1, star), spot(stormJoin, now, 4.3, 0.35, 1, star))
		})
	case progress.Spear:
		play(2, func(_ *game, now float64) []proto.Event {
			id++
			return []proto.Event{proto.Laid{ID: id, Who: friend, What: proto.LaidWall, Type: f, Skill: spearFence, Pos: at, Size: [3]float64{7, 2, 1}, From: now, Until: now + 1}}
		})
	case progress.WarDrum:
		fan := func(reach float64) func(*proto.Spot) {
			return func(e *proto.Spot) { e.Form, e.Arc, e.Patch = combat.Sector, 1.2, true; e.Radius = reach }
		}
		play(1, func(_ *game, now float64) []proto.Event { return []proto.Event{spot(0, now, 0, 0.2, 5, fan(5))} })
		play(1, func(_ *game, now float64) []proto.Event { return []proto.Event{spot(0, now, 0, 0.2, 5, fan(6.5))} })
		play(1, func(_ *game, now float64) []proto.Event {
			return []proto.Event{spot(drumRoll, now, 0, 0.5, combat.DrumMark, patch)}
		})
	}
	for i := range w.Skills {
		if s := &w.Skills[i]; s.Around > 0 && s.Held == nil {
			play(1.5, func(g *game, _ float64) []proto.Event {
				g.flashAround(friend, 7, g.player.Pos, s)
				return nil
			})
		}
	}
	if f == progress.HerbSatchel {
		play(5.5, func(g *game, _ float64) []proto.Event {
			g.sipLook(friend, 7, g.player.Pos, w.Pick(2))
			return nil
		})
	}
	return heard
}

// Every sound of every later weapon that is built plays, through the same
// director as the first four's.
func TestEveryLaterWeaponIsHeard(t *testing.T) {
	for _, f := range progress.AllBuilt() {
		if f < progress.Basics {
			continue
		}
		heard := laterPlays(t, f)
		n := 0
		for e := range audio.Built().Events {
			if !strings.HasPrefix(e, f.ID()+".") {
				continue
			}
			n++
			if why := neverHeard[e]; heard[e] == (why != "") {
				t.Errorf("%s: heard %v, and on the list: %q", e, heard[e], why)
			}
		}
		if n < 12 {
			t.Errorf("%s has %d sounds", f.ID(), n)
		}
	}
}

// One moment of a skill is one sound, however much is told of it; and the
// next of a row is one higher, until the last.
func TestALaterWeaponsMomentsAreHeardOnce(t *testing.T) {
	g := fighter()
	setNow(g, 100)
	g.others = map[int]*other{2: {weapon: progress.GreatAxe, shown: g.player.Pos}}
	h, frame := listening(t, g)
	now := g.sclock.server(g.now())
	for i := range 3 { // a Fork
		g.hear([]proto.Event{proto.Spot{ID: 10 + i, Who: 2, Family: progress.GreatAxe, Skill: axeChop, At: g.player.Pos, Length: 5, Width: 2, Yaw: float64(i), Patch: true, From: now, Until: now + 0.4}})
	}
	frame(1.0 / 60)
	if got := h.take(); !slices.Equal(got, []string{"great_axe.big_chop_hit"}) {
		t.Errorf("three waves at once: %v", got)
	}
	for i := range 4 {
		now := g.sclock.server(g.now())
		g.hear([]proto.Event{proto.Spot{ID: 20 + i, Who: 2, Family: progress.Sling, Skill: slingBall, At: g.player.Pos, Radius: 1.5, Patch: true, From: now, Until: now + 0.25}})
		for range 20 {
			frame(1.0 / 60)
		}
	}
	want := []string{"sling.bouncy_ball_hit_1", "sling.bouncy_ball_hit_2", "sling.bouncy_ball_hit_3", "sling.bouncy_ball_end", "sling.bouncy_ball_hit_1"}
	if got := h.take(); !slices.Equal(got, want) {
		t.Errorf("a ball that hops: %v, want %v", got, want)
	}
}

// A ground tick and a projectile can reach the same creature at once. The
// server's cause decides which skill's hit is heard.
func TestAudioLaterHitUsesTheServersCause(t *testing.T) {
	g := fighter()
	setNow(g, 100)
	target := &seen{pos: [3]float64{ownX + 3, 11, ownZ + 0.5}}
	g.flights = map[int]*flight{1: {shot: proto.Shot{
		ID: 1, Who: 2, Family: progress.Crossbow, Skill: xbowSkewer, From: [3]float64{ownX, 12, ownZ + 0.5},
		Dir: [3]float64{1, 0, 0}, Speed: 30, Range: 24, At: 99.9,
	}}}
	g.spots = []proto.Spot{{
		ID: 2, Who: 2, Family: progress.Crossbow, Skill: xbowCupboard,
		At: target.pos, Radius: 5, From: 99, Until: 101,
	}}
	h := &heardList{t: t, loops: map[string]string{}}
	d := newDirector(h)
	if got := d.laterStruck(g, proto.Hurt{By: 2, Cause: proto.CauseSpot}, target, 100); got != "crossbow.everything_at_once" {
		t.Errorf("a cupboard ground hit was heard as %q", got)
	}
}

// Returning beside the hearth is not walking past its bell. Travel also
// drops notes that were still queued in the world left behind.
func TestAudioTravelDoesNotRingALastingBellOnArrival(t *testing.T) {
	g := inWritten(quest.Entry{ID: "small_fire", Done: true})
	g.quests.journal.Opens = []string{houseBell}
	h, frame := listening(t, g)
	hx, hz := g.land.Grid().Centre(hexgrid.Old.Place(me))
	g.cam.X, g.cam.Z = float32(hx), float32(hz)
	g.player.Pos = [3]float64{hx - 9, 11, hz + 6}
	frame(1.0 / 60)

	g.snd.lasting.notes = 2 // notes queued in the world being left
	g.snd.enters()          // proto.Entered's audio path
	g.player.Pos = [3]float64{hx + bellAt[0] + 1.7, 11, hz + bellAt[1]}
	for range 4 * 60 {
		frame(1.0 / 60)
	}
	for _, c := range h.cues {
		if slices.Contains(bellNotes[:], c.Event) {
			t.Fatalf("travel replayed the lasting bell: %v", h.take())
		}
	}
}
