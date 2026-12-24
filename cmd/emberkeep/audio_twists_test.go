package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Every Twist and mastery of every weapon says how it is heard, in one place
// or more, no other name is in the lists, and every sound in them exists.
func TestEveryTwistHasASound(t *testing.T) {
	listed := map[string]int{}
	event := func(who, e string) {
		if e != "" && audio.Built().Events[e] == nil {
			t.Errorf("%s: no event %s", who, e)
		}
	}
	for id, l := range twistLayers {
		listed[id]++
		event(id, l.event)
	}
	for id, s := range twistShows {
		listed[id]++
		event(id, s.begins)
		event(id, s.goes)
		event(id, s.ends)
		if e := audio.Built().Events[s.goes]; e != nil && !e.Loop {
			t.Errorf("%s goes on with %s, which is no loop", id, s.goes)
		}
	}
	for id := range twistKeeps {
		listed[id]++
	}
	for id := range twistParts {
		listed[id]++
	}
	n := 0
	for _, f := range progress.AllBuilt() {
		w := combat.Of(f)
		for at := range progress.TwistMastery + 1 {
			for _, c := range w.Choices(at) {
				if f >= progress.Basics && listed[c.ID] == 0 {
					continue // it goes on with its skill's own sounds (audio_later.go)
				}
				n++
				if listed[c.ID] == 0 {
					t.Errorf("%s of %s has no sound", c.ID, f.ID())
				}
				delete(listed, c.ID)
			}
		}
	}
	if n < 45 || len(listed) != 0 {
		t.Errorf("%d Twists; listed and not one: %v", n, listed)
	}
	for what, e := range stateSounds {
		event(string(rune('0'+what)), e)
	}
	for how := range proto.ShotCaught + 1 {
		if turned(how) == "" {
			t.Errorf("a shot that turns the way %d is silent", how)
		}
		event("a shot", turned(how))
	}
	event("a stopped one", stopped(true))
	event("a stopped one", stopped(false))
	for _, what := range []int{proto.LaidWall, proto.LaidPillar, proto.LaidTrap, proto.LaidPickup} {
		for _, f := range []progress.Type{progress.SwordShield, progress.HerbSatchel} {
			comes, taken, goes := raisedSound(proto.Laid{What: what, Type: f, Skill: 1})
			event("a raised thing", comes)
			event("a raised thing", taken)
			event("a raised thing", goes)
			if taken == "" {
				t.Errorf("a raised %d of %s is silent", what, f.ID())
			}
		}
	}
}

// The body plays its own clip with a Twist, and the Twist adds to it.
func TestATwistIsHeardOverItsSkill(t *testing.T) {
	for _, c := range []struct {
		f          progress.Type
		at, choice int
		start, add string
		times      int
	}{
		{progress.SwordShield, 2, 1, "skills.shield_bang_start", "weapons.staff_swish", 1},
		{progress.HerbSatchel, 1, 2, "herb_satchel.quick_sip_start", "skills.leap_back_start", 3},
	} {
		g := fighter()
		setNow(g, 100)
		tw := progress.Twists{}
		tw.Picks[c.at] = uint8(c.choice)
		g.others = map[int]*other{2: {weapon: c.f, twists: tw, shown: g.player.Pos, fighting: true}}
		h, frame := listening(t, g)
		place := combat.Of(c.f).Choice(combat.Pick{At: c.at, Choice: c.choice}).Skill
		g.hear([]proto.Event{proto.Blow{Who: 2, Family: c.f, Skill: place, Seed: 5}})
		frame(1.0 / 60)
		got := h.take()
		wants(t, got, c.start, c.add)
		n := 0
		for _, e := range got {
			if e == c.add {
				n++
			}
		}
		if n != c.times {
			t.Errorf("%s was heard %d times, want %d: %v", c.add, n, c.times, got)
		}
	}
}

func spotShown(f progress.Type, id string) int {
	for at := range progress.TwistMastery + 1 {
		for i, c := range combat.Of(f).Choices(at) {
			if c.ID == id {
				return proto.TwistLook(at, i+1)
			}
		}
	}
	return 0
}

// What a Twist leaves on the ground is heard as it comes, while it is there
// and as it goes; and Aftershock's second slam when it lands.
func TestWhatATwistLeavesIsHeard(t *testing.T) {
	for _, c := range []struct {
		id                  string
		f                   progress.Type
		spot                proto.Spot
		begins, loops, ends string
	}{
		{"fuse", progress.FireStaff, proto.Spot{Skill: 3, Length: 6, Width: 2}, "skills.flame_line_hit", "skills.flame_line_loop", ""},
		{"pea_soup", progress.EmberCenser, proto.Spot{Skill: 4, Radius: 3}, "skills.drowsy_smoke_hit", "skills.drowsy_smoke_loop", "skills.drowsy_smoke_end"},
		{"downpour", progress.Bow, proto.Spot{Skill: 1, Radius: 3}, "skills.bow_draw_start", "", ""},
		{"aftershock", progress.SwordShield, proto.Spot{Skill: 1, Length: 3, Width: 3, Patch: true}, "", "", "skills.shield_slam_hit"},
		{"late_bloom", progress.EmberCenser, proto.Spot{Skill: 1, Radius: 3, Patch: true, Heal: true}, "skills.ring_of_embers_hit", "", ""},
		{"downpour", progress.Bow, proto.Spot{Skill: 1, Radius: 3, Patch: true}, "skills.rain_of_arrows_hit", "", ""},
	} {
		g := fighter()
		setNow(g, 100)
		h, frame := listening(t, g)
		now := g.sclock.server(g.now())
		s := c.spot
		s.ID, s.Who, s.Family, s.Twist, s.At, s.From, s.Until = 3, 9, c.f, spotShown(c.f, c.id), [3]float64{ownX, 11, ownZ + 4}, now, now+0.8
		g.spots = append(g.spots, s)
		frame(1.0 / 60)
		if got := h.take(); c.begins != "" {
			wants(t, got, c.begins)
		}
		if c.loops != "" && !slices.Contains(values(h.loops), c.loops) {
			t.Errorf("%s does not go on: %v", c.id, h.loops)
		}
		for range 60 {
			frame(1.0 / 60)
		}
		if got := h.take(); c.ends != "" {
			wants(t, got, c.ends)
		}
	}
}

// The shared parts are heard as the server tells of them.
func TestTheSharedPartsAreHeard(t *testing.T) {
	g := fighter()
	setNow(g, 100)
	g.others = map[int]*other{2: {weapon: progress.SwordShield, shown: g.player.Pos}}
	h, frame := listening(t, g)
	now := func() float64 { return g.sclock.server(g.now()) }
	at := g.player.Pos
	wall := func(id int, f progress.Type, what int) proto.Laid {
		return proto.Laid{ID: id, Who: 2, What: what, Type: f, Skill: 1, Pos: at, Size: [3]float64{5, 1, 1}, From: now(), Until: now() + 3}
	}
	hear := func(e proto.Event, want string) {
		t.Helper()
		h.take()
		g.hear([]proto.Event{e})
		frame(1.0 / 60)
		wants(t, h.take(), want)
	}
	hear(wall(1, progress.SwordShield, proto.LaidWall), "building.place_stone")
	hear(proto.LaidGone{ID: 1, At: now()}, "building.break_stone")
	hear(wall(2, progress.Bow, proto.LaidTrap), "building.place_small")
	hear(proto.LaidGone{ID: 2, By: 2, At: now()}, "hits.pin")
	hear(wall(3, progress.HerbSatchel, proto.LaidPickup), "herb_satchel.quick_sip_end")
	hear(proto.LaidGone{ID: 3, By: 2, At: now()}, "herb_satchel.quick_sip_start")
	hear(proto.Status{Who: 2, What: proto.StatusHaste, Amount: 1.4, Until: now() + 5, At: now()}, "skills.warm_glow_hit")
	hear(proto.ShotTurned{How: proto.ShotBounces, Pos: at, At: now()}, "hits.metal")
	hear(proto.LobStopped{Back: true, Pos: at, Ground: at, At: now()}, "weapons.shield_block")

	// Told again, a state is no news; and a wall whose time is up falls.
	h.take()
	g.hear([]proto.Event{proto.Status{Who: 2, What: proto.StatusHaste, Amount: 1.4, Until: now() + 6, At: now()}, wall(4, progress.SwordShield, proto.LaidWall)})
	frame(1.0 / 60)
	if got := h.take(); slices.Contains(got, "skills.warm_glow_hit") {
		t.Errorf("the same haste is heard again: %v", got)
	}
	for range 200 {
		frame(1.0 / 60)
	}
	wants(t, h.take(), "building.break_stone")
}

// Who comes into a world hears nothing of what was going on in it before:
// raised walls, states, Twists on the ground, quests, charms and the cast.
func TestJoiningLatePlaysNothingOld(t *testing.T) {
	g := keeperOnTheLand(t)
	setNow(g, 100)
	h, frame := listening(t, g)
	now := g.sclock.server(g.now())
	at := g.player.Pos
	spot := proto.Spot{ID: 7, Who: 2, Family: progress.EmberCenser, Skill: 4, Twist: spotShown(progress.EmberCenser, "pea_soup"), At: at, Radius: 3, From: now - 2, Until: now + 4}
	slam := proto.Spot{ID: 8, Who: 2, Family: progress.SwordShield, Skill: 1, Twist: spotShown(progress.SwordShield, "aftershock"), At: at, Length: 3, Width: 3, Patch: true, From: now - 1, Until: now + 0.05}
	told := func(entered bool) (out []proto.Event) {
		if entered {
			out = append(out, proto.Entered{World: g.at.realm})
		}
		return append(out,
			proto.Player{Who: 2, Name: "Bob", Pos: at},
			proto.Laid{ID: 1, Who: 2, What: proto.LaidWall, Type: progress.SwordShield, Skill: 1, Pos: at, Size: [3]float64{5, 1, 1}, From: now - 1, Until: now + 9},
			proto.Status{Who: 2, What: proto.StatusHaste, Amount: 1.4, Until: now + 5, At: now},
			spot, slam,
			proto.Journal{},
			proto.QuestProp{Quest: "polite_weeds", Prop: "cold_brazier", Spot: 1, State: proto.PropDone, Pos: at},
			proto.CastAt{Who: "gardener", Shown: true, Awake: true, Pos: at, At: now},
			proto.CharmUsed{Who: 2, Keepsake: "lullaby", At: at, From: now - 3, Until: now + 7})
	}
	g.hear(told(true))
	h.take()
	for range 30 {
		frame(1.0 / 60)
	}
	if got := h.take(); len(got) != 0 {
		t.Errorf("a world that was there is heard to begin: %v", got)
	}
	if !slices.Contains(values(h.loops), "skills.drowsy_smoke_loop") {
		t.Errorf("the fog that is there does not go on: %v", h.loops)
	}
}

// A friend's Twist is fainter than the player's own, a mending one near the
// player and the line of a reach are not, and Low has fewer small shapes.
func TestTwistsSpeakTheEffectsLanguage(t *testing.T) {
	g := fighter()
	setNow(g, 100)
	now := g.sclock.server(g.now())
	see := func(who int, at [3]float64, heal bool) spotLook {
		g.spots = []proto.Spot{{ID: 3, Who: who, Family: progress.EmberCenser, Skill: 4, Twist: spotShown(progress.EmberCenser, "pea_soup"), At: at, Radius: 3, Heal: heal, From: now - 1, Until: now + 4}}
		return g.volleyNow(nil).spots[0]
	}
	far := g.player.Pos
	far[0] += 30
	if see(me, far, false).faint || !see(2, far, false).faint || see(2, g.player.Pos, true).faint {
		t.Error("who is faint: not the player's own, a friend's, and not a friend's mending near the player")
	}
	col := friendGold
	asWhose(true, func() {
		if got := dimmed(col).A; got >= col.A || got == 0 {
			t.Errorf("a friend's light has an alpha of %d", got)
		}
	})
	if dimmed(col) != col {
		t.Error("the player's own light is dimmed after a friend's")
	}
	if n, few := (spotLook{}).some(20), (spotLook{low: true}).some(20); n != 20 || few != 10 || (spotLook{low: true, faint: true}).some(20) != 5 {
		t.Errorf("%d pieces, %d on Low", n, few)
	}
	if v := g.volleyNow(nil); v.danger {
		t.Error("danger shows with no enemy")
	}
}

// A skill's body clip plays with every Twist too; only a mastery may have a
// clip of its own, and a Twist of a later weapon whose data names one.
func TestATwistKeepsItsSkillsClip(t *testing.T) {
	for _, f := range progress.AllBuilt() {
		w := combat.Of(f)
		for at := range progress.TwistMastery {
			for i := range w.Choices(at) {
				var tw progress.Twists
				tw.Picks[at] = uint8(i + 1)
				place := w.Choice(combat.Pick{At: at, Choice: i + 1}).Skill
				plain, with := w.Pick(place), w.Twisted(tw).Pick(place)
				if with.Act != plain.Act && f < progress.Basics || with.Act == nil || with.Twist.Choice != i+1 {
					t.Errorf("%s with Twist %d of place %d: the clip is %v, want %v", plain.ID, i+1, at, with.Act, plain.Act)
				}
			}
		}
	}
}
