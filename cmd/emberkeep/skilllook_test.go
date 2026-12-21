package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Every skill of levels 2 to 8 of the four weapons has a look of its own
// (#371 S5), and every look names a skill the weapons have: one left
// behind by a renamed skill would never play.
func TestEverySkillHasItsOwnLook(t *testing.T) {
	ids := map[string]bool{}
	for f := progress.Family(0); f < progress.Families; f++ {
		w := combat.Of(f)
		for i, s := range w.Skills {
			ids[s.ID] = true
			if i == 0 {
				continue // the signature keeps its family's own
			}
			if _, ok := skillLooks[s.ID]; !ok && s.Guard == nil && !(s.Spot != nil && s.Spot.Ward != nil) {
				t.Errorf("%s has no look of its own", s.ID)
			}
		}
	}
	for id := range skillLooks {
		if !ids[id] {
			t.Errorf("skillLooks names %s, which no weapon has", id)
		}
	}
}

// A shot plays its skill's own effect, told by the server's Skill
// (protocol 21); a basic attack's, or one with no look, its family's.
func TestAShotPlaysItsSkillsLook(t *testing.T) {
	for _, c := range []struct {
		f    progress.Family
		id   string
		want string
	}{
		{progress.Bow, "piercing_arrow", "piercing_arrow"},
		{progress.Bow, "triple_shot", "triple_shot"},
		{progress.Bow, "snare_arrow", arrow},
		{progress.FireStaff, "fireball", "fireball"},
	} {
		if got := shotAbility(c.f, placeOf(t, combat.Of(c.f), c.id)); got != c.want {
			t.Errorf("%s's shot plays %q, want %q", c.id, got, c.want)
		}
	}
	if got := shotAbility(progress.Bow, 0); got != arrow {
		t.Errorf("the Bow's arrow plays %q", got)
	}
	if got := shotAbility(progress.FireStaff, 99); got != fireBolt {
		t.Errorf("a place out of range plays %q, want the family's", got)
	}
}

// A placed spot plays its skill's effect: Meteor, Warm Glow, Drowsy
// Smoke and the others their own, Fireball's burst patch its burst, Rain
// of Arrows and Burning Ground theirs as before, a Sticky Rain patch and
// an aimed preview none.
func TestASpotPlaysItsSkillsLook(t *testing.T) {
	for _, c := range []struct {
		look spotLook
		want string
	}{
		{spotLook{family: progress.FireStaff, skill: placeOf(t, combat.Of(progress.FireStaff), "meteor")}, "meteor"},
		{spotLook{family: progress.FireStaff, skill: placeOf(t, combat.Of(progress.FireStaff), "flame_line"), length: 10, width: 2}, "flame_line"},
		{spotLook{family: progress.FireStaff, skill: placeOf(t, combat.Of(progress.FireStaff), "fireball"), patch: true}, fireballBurst},
		{spotLook{family: progress.FireStaff, skill: 1}, burningGround},
		{spotLook{family: progress.EmberCenser, skill: placeOf(t, combat.Of(progress.EmberCenser), "warm_glow"), heal: true}, "warm_glow"},
		{spotLook{family: progress.EmberCenser, skill: placeOf(t, combat.Of(progress.EmberCenser), "drowsy_smoke")}, "drowsy_smoke"},
		{spotLook{family: progress.EmberCenser, skill: placeOf(t, combat.Of(progress.EmberCenser), "rekindle"), heal: true}, "rekindle"},
		{spotLook{family: progress.EmberCenser, skill: 1, heal: true}, ringOfEmbers},
		{spotLook{family: progress.Bow, skill: 1}, rainOfArrows},
		{spotLook{family: progress.Bow, skill: 1, patch: true}, ""},
		{spotLook{family: progress.FireStaff, skill: 1, aimed: true}, ""},
		{spotLook{patch: true, ability: "spin_slash"}, "spin_slash"},
	} {
		if got := spotAbility(c.look); got != c.want {
			t.Errorf("%+v plays %q, want %q", c.look, got, c.want)
		}
	}
}

// A self skill's circle round the body, Meteor's cast and a dash each
// carry their own effect, in this game and for another keeper's blow.
func TestBlowsCarryTheirOwnEffects(t *testing.T) {
	g := fighter()
	g.wall = func() float64 { return 100 } // a fixed clock: no window, no rl.GetTime
	of := func(f progress.Family, id string) *combat.Skill {
		return combat.Of(f).Pick(placeOf(t, combat.Of(f), id))
	}
	g.flashAround(me, 7, g.player.Pos, of(progress.SwordShield, "spin_slash"))
	g.flashAround(2, 8, g.player.Pos, of(progress.FireStaff, "fire_ring"))
	g.previewCast(me, 9, g.player.Pos, of(progress.FireStaff, "meteor"))
	g.dashLook(me, 10, g.player.Pos, 0, of(progress.SwordShield, "shield_charge"))
	g.dashLook(me, 11, g.player.Pos, 0, of(progress.Bow, "leap_back"))
	want := []string{"spin_slash", "fire_ring", meteorFall, "shield_charge", "leap_back"}
	if len(g.blowSpots) != len(want) {
		t.Fatalf("%d blow shapes, want %d", len(g.blowSpots), len(want))
	}
	for i, b := range g.blowSpots {
		if b.look.ability != want[i] || b.look.id != int(b.seed) {
			t.Errorf("blow shape %d plays %q as %d, want %q as its seed %d", i, b.look.ability, b.look.id, want[i], b.seed)
		}
	}
	// A dash's effect is not drawn as a shape, and rides with its keeper
	// to the dash's end.
	dash := g.blowSpots[3]
	if !dash.look.fxOnly || !dash.ride || math.Abs(dash.until-dash.from-of(progress.SwordShield, "shield_charge").Move.Seconds) > 1e-6 {
		t.Errorf("the dash's effect: %+v", dash)
	}
	now := g.sclock.server(g.now())
	g.player.Pos[0] += 3
	var seen bool
	for _, s := range g.volleyAt(now + 0.2).spots {
		if s.ability == "shield_charge" {
			seen = true
			if s.at != g.player.Pos {
				t.Errorf("the dash's effect is at %v, the keeper at %v", s.at, g.player.Pos)
			}
		}
	}
	if !seen {
		t.Error("the dash's effect is not in the volley")
	}
}

// A Snare Arrow's hold shows vines round the enemy until its end, and
// goes with the enemy; a raised shield and a ward play their effects.
func TestHoldsShieldsAndWardsPlayTheirEffects(t *testing.T) {
	g := fighter()
	g.wall = func() float64 { return 100 } // a fixed clock: no window, no rl.GetTime
	g.things = map[int]*seen{4: {pos: [3]float64{10, 40, 10}}, 5: {pos: [3]float64{20, 40, 20}}}
	now := g.sclock.server(g.now())
	g.learnPinned(proto.Pinned{Thing: 4, Until: now + 2.5})
	g.learnPinned(proto.Pinned{Thing: 5, Until: now + 2.5})
	g.learnPinned(proto.Pinned{Thing: 6, Until: now + 2.5}) // not seen: shows nothing
	delete(g.things, 5)                                     // beaten
	vines := func(at float64) (out []spotLook) {
		for _, s := range g.volleyAt(at).spots {
			if s.ability == snareVines {
				out = append(out, s)
			}
		}
		return out
	}
	if v := vines(now + 1); len(v) != 1 || v[0].at != g.things[4].pos || !v[0].fxOnly {
		t.Errorf("vines at 1 s: %+v", v)
	}
	if v := vines(now + 2.6); len(v) != 0 {
		t.Errorf("vines after the hold: %+v", v)
	}
	g.learnGuarded(proto.Guarded{Who: me, From: now, Until: now + 2.5})
	g.learnWarded(proto.Warded{Who: me, Left: 25, Until: now + 6})
	got := map[string]bool{}
	for _, s := range g.volleyAt(now + 0.5).spots {
		got[spotAbility(s)] = true
	}
	if !got[shieldRaise] || !got[emberWard] {
		t.Errorf("a raised shield and a ward play %v", got)
	}
}

// Spin Slash's spin lays the blade's trail round the body, as a slash
// does (#371 S5), while its clip plays.
func TestSpinSlashLaysATrail(t *testing.T) {
	g, _ := comboGame(t)
	g.progress.Character.Weapons[progress.SwordShield].Level = 6
	g.progress.Character.Loadout[progress.SwordShield] = [progress.BarSlots]uint8{6}
	g.tryAim(placeOf(t, g.fight.Weapon(), "spin_slash"))
	laid := false
	for at := 0.0; at < pose.Spin.Length(); at += 1.0 / 60 {
		g.animate(1.0 / 60)
		laid = laid || g.swinging(&g.anim, g.inHand())
	}
	if !laid {
		t.Error("Spin Slash laid no trail")
	}
}

// A volley of the skills' frame bench fires the skills it names: shots
// with their skills, circles, a strip, a burst, flashes, a dash, a hold,
// a raised shield and a ward.
func TestABenchVolleyFiresTheSkills(t *testing.T) {
	g := fighter()
	g.wall = func() float64 { return 100 } // a fixed clock: no window, no rl.GetTime
	g.things = map[int]*seen{3: {pos: g.player.Pos}}
	if got := benchSkillsAt(g, 0.4, 0); got != 0 {
		t.Fatalf("a volley fired before its time: %v", got)
	}
	if got := benchSkillsAt(g, 1.1, 0); got != 2*benchVolley {
		t.Fatalf("after 1.1 s the bench is at %v", got)
	}
	v := g.volleyAt(g.sclock.server(g.now()) + 0.05)
	shots, spots := map[string]int{}, map[string]int{}
	for _, s := range v.shots {
		shots[shotAbility(s.family, s.skill)]++
	}
	for _, s := range v.spots {
		spots[spotAbility(s)]++
	}
	if shots["fireball"] == 0 || shots["triple_shot"] < 3 || shots["piercing_arrow"] == 0 {
		t.Errorf("shots %v", shots)
	}
	for _, name := range []string{"meteor", "flame_line", "drowsy_smoke", "warm_glow", "rekindle", fireballBurst, "shield_charge", snareVines, shieldRaise, emberWard} {
		if spots[name] == 0 {
			t.Errorf("no %s in %v", name, spots)
		}
	}
}
