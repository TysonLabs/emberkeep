package main

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// playedAxe is a Great Axe with a skill of each shape the player's own body
// has a part in (weaponplay.go). It is read as a weapon's file is.
const playedAxe = `{"$schema_version": 3, "weapon": {"id": "great_axe", "name": "Axe", "family": "Melee", "length_blocks": 1,
	"basic": {"name": "Sweep", "note": "n", "clip": "slash", "harm": 14, "wait_s": 0},
	"combo": [{"clip": "chop", "harm": 15}, {"clip": "slam", "harm": 20}],
	"skills": [
		{"id": "round_round", "level": 1, "name": "Round", "note": "n", "clip": "great-axe-round-and-round", "self": true, "harm": 6, "wait_s": 10,
			"around": {"radius_blocks": 3}, "held": {"most_s": 2, "every_s": 0.5, "walk_share": 0.6}},
		{"id": "leaps_there", "level": 2, "name": "Leap", "note": "n", "clip": "slam", "harm": 6, "wait_s": 10,
			"around": {"radius_blocks": 3}, "move": {"blocks": 8, "seconds": 0.4, "up_blocks": 2, "to": "aim"}},
		{"id": "there_and_back", "level": 4, "name": "There", "note": "n", "clip": "thrust", "harm": 6, "wait_s": 10,
			"move": {"blocks": 6, "seconds": 0.3, "width_blocks": 1.5}, "again": {"within_s": 3, "change": {"harm": 9, "move": {"to": "home"}}}},
		{"id": "hop_hop", "level": 6, "name": "Hop", "note": "n", "clip": "slam", "harm": 6, "wait_s": 10,
			"skips": {"count": 3, "apart_blocks": 2, "every_s": 0.3, "radius_blocks": 1}},
		{"id": "ring_fence", "level": 8, "name": "Ring", "note": "n", "clip": "cast", "self": true, "harm": 0, "wait_s": 10,
			"raise": {"ring": true, "radius_blocks": 3, "depth_blocks": 1, "height_blocks": 2, "seconds": 5}}]}}`

// axeFighter is a fighter in fighting mode with the played axe, and what it
// asks of the server.
func axeFighter(t *testing.T) (*game, *[]proto.Request) {
	t.Helper()
	w, err := combat.ReadWeapon("great_axe.json", []byte(playedAxe))
	if err != nil {
		t.Fatal(err)
	}
	g := fighter()
	g.mode = fighting
	g.wall = func() float64 { return 100 }
	g.fight.Hold(w)
	asked := &[]proto.Request{}
	g.link = linkFunc(func(r proto.Request) { *asked = append(*asked, r) })
	return g, asked
}

func strikesOf(asked []proto.Request) (out []proto.Strike) {
	for _, r := range asked {
		if s, ok := r.(proto.Strike); ok {
			out = append(out, s)
		}
	}
	return out
}

// A held skill's clip goes round while its button is down, the body walks
// slower, and letting go tells the server once and plays the clip out.
func TestAHeldSkillIsHeld(t *testing.T) {
	g, asked := axeFighter(t)
	if !g.strikeBlow(1) {
		t.Fatal("it does not start")
	}
	act := g.held1.s.Act
	from, to, ok := act.Repeats()
	if !ok {
		t.Fatal("the clip has no part to repeat")
	}
	for range 90 {
		g.holdWork(true)
		g.animate(1.0 / 60)
	}
	if now, _, _, at := g.anim.Acting(); now != act || at < from || at > to {
		t.Fatalf("after 1.5 s it plays %v at %.2f, want from %.2f to %.2f", now, at, from, to)
	}
	if share := g.attackShare(); share != 0.6 {
		t.Errorf("the body walks at %v, want 0.6", share)
	}
	if g.attack() {
		t.Error("a click starts another blow in a held skill")
	}
	g.holdWork(false)
	g.holdWork(false)
	if !slices.Contains(*asked, proto.Request(proto.Hold{Skill: 1})) || len(*asked) != 2 {
		t.Errorf("the server was told %v", *asked)
	}
	for range 90 {
		g.animate(1.0 / 60)
	}
	if now, _, _, _ := g.anim.Acting(); now != nil {
		t.Errorf("let go, it still plays %s", now.Name)
	}
}

// A menu takes the skill's button away, so the same terminal hook that
// looses a drawn arrow tells the server to let a held skill go exactly once.
func TestAMenuLetsGoOfAHeldSkill(t *testing.T) {
	g, asked := axeFighter(t)
	if !g.strikeBlow(1) {
		t.Fatal("the held skill does not start")
	}
	g.escape()
	g.looseForMenu()
	g.looseForMenu()

	var lets int
	for _, r := range *asked {
		if r == (proto.Request)(proto.Hold{Skill: 1}) {
			lets++
		}
	}
	if lets != 1 {
		t.Errorf("the menu told the server to let go %d times; requests are %v", lets, *asked)
	}
}

// A held skill ends at its most, and a dodge roll ends it: before its hit
// it costs no wait, and after it does.
func TestAHeldSkillEnds(t *testing.T) {
	g, _ := axeFighter(t)
	g.strikeBlow(1)
	for range 60 * 4 {
		g.holdWork(true)
		g.animate(1.0 / 60)
	}
	if now, _, _, _ := g.anim.Acting(); now != nil || g.held1.s != nil {
		t.Errorf("held for 4 s, it still plays %v", now)
	}
	for _, c := range []struct {
		held  float64
		waits bool
	}{{0.1, false}, {1.4, true}} {
		g, asked := axeFighter(t)
		g.strikeBlow(1)
		for at := 0.0; at < c.held; at += 1.0 / 60 {
			g.animate(1.0 / 60)
		}
		g.rollCancels()
		if left, _ := g.fight.Waiting(1); (left > 0) != c.waits {
			t.Errorf("rolled after %.1f s, it waits %.1f s", c.held, left)
		}
		if g.held1.s != nil || !slices.Contains(*asked, proto.Request(proto.Roll{})) {
			t.Errorf("rolled after %.1f s: held %v, told %v", c.held, g.held1.s != nil, *asked)
		}
	}
}

// Another keeper's held clip goes round until they let go.
func TestAnothersHeldSkill(t *testing.T) {
	g, _ := axeFighter(t)
	o := &other{}
	s := &g.fight.Weapon().Skills[0]
	g.others = map[int]*other{me + 1: o}
	o.startBlow(proto.Blow{Who: me + 1, Family: progress.GreatAxe, Skill: 1, Seed: 1}, s)
	step := func(seconds float64) {
		for at := 0.0; at < seconds; at += 1.0 / 60 {
			g.otherActs(o, pose.Input{Ground: true}, 1.0/60, func() *figure.Figure { return nil })
		}
	}
	step(s.Act.Length() + 0.5)
	if now, _, _, _ := o.anim.Acting(); now != s.Act {
		t.Fatalf("it plays %v, want the clip held", now)
	}
	g.partsHear(proto.Holding{Who: me + 1, Skill: 1})
	step(s.Act.Length())
	if now, _, _, _ := o.anim.Acting(); now != nil {
		t.Errorf("let go, it plays %s", now.Name)
	}
}

// A weapon's own combo goes on click after click, each with its own clip and
// step, and starts again after a rest.
func TestAWeaponsOwnCombo(t *testing.T) {
	g, asked := axeFighter(t)
	clock := 100.0
	g.wall = func() float64 { return clock }
	pass := func() { clock += 1.0 / 60; g.animate(1.0 / 60) }
	for _, rest := range []float64{0.1, 0.1, 0.1, combat.ComboGap + 0.5, 0} {
		g.attack()
		for act, _, _, _ := g.anim.Acting(); act != nil; act, _, _, _ = g.anim.Acting() {
			pass()
		}
		for at := 0.0; at < rest; at += 1.0 / 60 {
			pass()
		}
	}
	var steps []int
	for _, s := range strikesOf(*asked) {
		steps = append(steps, s.Combo)
	}
	if !slices.Equal(steps, []int{0, 1, 2, 0, 0}) {
		t.Errorf("the steps were %v, want 0 1 2 0 0", steps)
	}
}

// A second press needs no aim and no wait, tells the server which it is, and
// goes home to where the first began.
func TestASecondPressGoesHome(t *testing.T) {
	g, asked := axeFighter(t)
	home := g.player.Pos
	g.strikeBlow(3)
	g.anim.Stop()
	g.player.Pos[0] += 4
	g.player.Pos[2] += 3
	g.progress.Character.Loadout[progress.GreatAxe] = [progress.BarSlots]uint8{3}
	if a := g.skillAction(fightSlot{skill: 3}, false); a.Seconds != 0 {
		t.Errorf("its slot shows %d s to wait", a.Seconds)
	}
	g.strikeBlow(3)
	got := strikesOf(*asked)
	if len(got) != 2 || got[0].Press != 0 || got[1].Press != 1 {
		t.Fatalf("the server was told %+v", got)
	}
	if want := math.Atan2(-3, -4); math.Abs(math.Remainder(g.blowYaw-want, 2*math.Pi)) > 1e-9 {
		t.Errorf("it goes the way %v, want %v", g.blowYaw, want)
	}
	if g.blowShape.Reach != 5 {
		t.Errorf("it goes %v, want the 5 back to %v", g.blowShape.Reach, home)
	}
	g.anim.Stop()
	if g.strikeBlow(3) {
		t.Error("there is a third press")
	}
}

// A leap to the reticule goes there, and no farther than it can.
func TestALeapGoesToTheReticule(t *testing.T) {
	g, asked := axeFighter(t)
	g.fight.Aim(2)
	ground := g.aimedParts(&g.fight.Weapon().Skills[1], 2)
	if len(ground) != 1 || ground[0].radius != 3 || !ground[0].aimed {
		t.Fatalf("aimed it shows %+v", ground)
	}
	g.attack()
	got := strikesOf(*asked)
	if len(got) != 1 || got[0].Point != ground[0].at || !g.stepping.On() || !(g.stepping.Hop() > 0) {
		t.Errorf("it was told as %+v, stepping %v", got, g.stepping.On())
	}
	if d := dist(g.player.Pos, got[0].Point); math.Abs(g.blowShape.Reach-d) > 1e-6 && g.blowShape.Reach > 8 {
		t.Errorf("it goes %v for %v", g.blowShape.Reach, d)
	}
	if rings := g.aimedParts(&g.fight.Weapon().Skills[3], 4); len(rings) != 3 {
		t.Errorf("a chain of three shows %d circles", len(rings))
	}
}

// A wall that walks stays as high as it stood when it is told of again, and
// is no wall for the body.
func TestAWallThatWalksIsToldAgain(t *testing.T) {
	g, _ := axeFighter(t)
	wall := proto.Laid{ID: 7, Who: me, What: proto.LaidWall, Pos: [3]float64{ownX + 3, 11, ownZ}, Size: [3]float64{4, 2, 1}, From: g.sclock.server(g.now()), Until: g.sclock.server(g.now()) + 9}
	g.learnLaid(wall)
	for range 40 {
		g.solids()
	}
	l := g.parts.laid[7]
	if len(g.solids()) != 1 || l.up != 2 {
		t.Fatalf("it stands %v high", l.up)
	}
	wall.Pos[0]++
	g.learnLaid(wall)
	if g.parts.laid[7] != l || l.up != 2 || l.Pos != wall.Pos || len(g.solids()) != 0 {
		t.Errorf("told again it is %+v", *g.parts.laid[7])
	}
}

// The shapes of a skill can be staged for a picture with no server.
func TestTheLaterShapesAreStaged(t *testing.T) {
	g, _ := axeFighter(t)
	for i := range g.fight.Weapon().Skills {
		g.spots, g.parts = nil, partsSeen{}
		s := &g.fight.Weapon().Skills[i]
		g.showShapes(progress.GreatAxe, s, i+1, g.sclock.server(g.now()))
		want := map[string][2]int{"round_round": {1, 0}, "hop_hop": {3, 0}, "ring_fence": {0, 12}}[s.ID]
		if len(g.spots) != want[0] || len(g.parts.laid) != want[1] {
			t.Errorf("%s: %d spots and %d walls, want %v", s.ID, len(g.spots), len(g.parts.laid), want)
		}
	}
}

// Staging a later weapon's Twist puts that Twist on the weapon whose clip
// plays, as well as on the shapes added for the picture.
func TestAStagedLaterWeaponUsesItsTwist(t *testing.T) {
	g, _ := axeFighter(t)
	f := progress.GreatAxe
	g.progress.Character.Weapons[f].Twists.Picks[0] = 1 // Fork changes Big Chop.
	showLater(g, f, axeChop, g.sclock.server(g.now()))

	s := g.fight.Weapon().Pick(axeChop)
	if s.Twist != (combat.Pick{At: 0, Choice: 1}) {
		t.Errorf("the staged clip uses Twist %+v, want Fork", s.Twist)
	}
}

// wearing puts a look on the lists for a test.
func wearing(t *testing.T, l weaponLook) {
	t.Helper()
	if weaponLooks[l.of] != nil {
		t.Skipf("%s has its own look now", l.of.ID())
	}
	lookAs(l)
	t.Cleanup(func() {
		weaponLooks[l.of], weaponTags[l.of] = nil, ""
		delete(weaponDoes, l.of)
		for id := range l.skills {
			delete(skillLooks, id)
		}
		for n := range figure.GrownGrand + 1 {
			delete(weaponsMade, madeKey{l.of, n})
		}
	})
}

// A weapon's look puts its models in the hands and on the body, by its level
// and by the clip that plays, and its own drawing before the plain one.
func TestAWeaponsLook(t *testing.T) {
	var drawn int
	wearing(t, weaponLook{of: progress.GreatAxe, tag: "Spin", about: "It spins.",
		make: func(n figure.Grown, upload bool) weaponMade {
			o := figure.WarDrum(n, upload)
			return weaponMade{main: o.Main, worn: o}
		},
		holds: func(m weaponMade, act *pose.Action, _ float64) weaponMade {
			if act != nil {
				m.prop = figure.NewProp(figure.TeapotProp, false)
			}
			return m
		},
		skills: map[string]skillLook{"round_round": {burst: "spin_slash"}}, shot: "arrow",
		drawSpot: func(spotLook) bool { drawn++; return true },
		drawLaid: func(laidLook, float64) bool { drawn++; return true },
		drawShot: func(shotLook) bool { drawn++; return true },
	})
	var a pose.Animator
	plain, _ := carried(progress.GreatAxe, 1, &a)
	grand, _ := carried(progress.GreatAxe, 10, &a)
	again, _ := carried(progress.GreatAxe, 2, &a)
	if plain.main == nil || plain.worn == nil || plain.prop != nil || grand.main == plain.main || again.main != plain.main {
		t.Fatalf("at rest it is %+v, at level 10 %+v, at level 2 %+v", plain, grand, again)
	}
	a.Start(pose.Slam)
	if busy, _ := carried(progress.GreatAxe, 1, &a); busy.main != nil || busy.prop == nil {
		t.Errorf("with a pot in its hands it is %+v", busy)
	}
	if weaponDoes[progress.GreatAxe] != "It spins." || weaponTags[progress.GreatAxe] != "Spin" || skillLooks["round_round"].burst != "spin_slash" ||
		shotAbility(progress.GreatAxe, 0) != "arrow" {
		t.Error("its words or its effects are not on the lists")
	}
	drawSpot(spotLook{family: progress.GreatAxe})
	drawShot(shotLook{family: progress.GreatAxe})
	drawRaised(partsLook{laid: []laidLook{{of: progress.GreatAxe}}})
	if drawn != 3 {
		t.Errorf("it drew %d of its 3 things itself", drawn)
	}
	if _, ok := carried(progress.Bow, 1, &a); ok {
		t.Error("the Bow has a later weapon's look")
	}
}

// Every weapon after the first four has all its files: its look, the picture
// of each skill, the effects its look names and its Codex page
// (docs/weapons.md, "The files").
func TestEveryLaterWeaponIsWhole(t *testing.T) {
	if err := impact.UseBuiltIn(); err != nil { // the weapons' own effects
		t.Fatal(err)
	}
	art := laterIcons()
	for _, f := range progress.AllBuilt() {
		if f < progress.Basics {
			continue
		}
		l, w := lookAt(f), combat.Of(f)
		if l == nil {
			t.Errorf("%s has no look: cmd/emberkeep/weapon_%s.go", f.ID(), f.ID())
			continue
		}
		if m := l.make(figure.GrownPlain, false); m.main == nil && m.off == nil {
			t.Errorf("%s: make puts nothing in its hands", f.ID())
		}
		for _, s := range append([]combat.Skill{w.Basic}, w.Skills...) {
			if art[s.Name] == nil {
				t.Errorf("%s: %s has no picture: cmd/emberkeep/art/%s_48.png", f.ID(), s.Name, iconFile(f, s))
			}
		}
		names := []string{l.shot, l.spot}
		for id, k := range l.skills {
			if !slices.ContainsFunc(w.Skills, func(s combat.Skill) bool { return s.ID == id }) {
				t.Errorf("%s: its look has a skill %q that its file has not", f.ID(), id)
			}
			names = append(names, k.shot, k.spot, k.burst, k.around, k.move, k.fall, k.pin)
		}
		for _, name := range names {
			if name != "" && !impact.HasAbility(name) {
				t.Errorf("%s: there is no effect %q in data/effects", f.ID(), name)
			}
		}
		if e := codexBook.Entry(f.ID()); e == nil || e.Unlock.Type != codex.HoldWeapon || e.Unlock.Target != f.ID() {
			t.Errorf("%s has no Codex page: data/codex/weapons/%s.json", f.ID(), f.ID())
		}
	}
}
