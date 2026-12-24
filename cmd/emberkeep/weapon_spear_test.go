package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// realSpear is a fighter with the Spear as it is in the game, at its top level
// with some Twists, and all five skills in reach.
func realSpear(t *testing.T, place int, picks ...uint8) *game {
	t.Helper()
	g, _ := axeFighter(t)
	c := &g.progress.Character
	w := &c.Weapons[progress.Spear]
	w.Unlocked, w.Level = true, progress.MaxLevel
	for i, pick := range picks {
		if i < len(w.Twists.Picks) {
			w.Twists.Picks[i] = pick
		} else {
			w.Twists.Mastery = pick
		}
	}
	c.Hand = progress.Spear
	c.Loadout[progress.Spear] = [progress.BarSlots]uint8{uint8(combat.Of(progress.Spear).Pick(place).Level)}
	g.wield(progress.Spear)
	return g
}

// spearUse presses a skill's key and lets some seconds go by, frame by frame,
// with the keys as in says.
func spearUse(t *testing.T, g *game, place int, seconds float64, in physics.Input, see func(now float64)) {
	t.Helper()
	s := g.fight.Weapon().Pick(place)
	if s.Self {
		g.tryAim(place)
	} else if !g.fight.Aim(place) || !g.attack() {
		t.Fatal("it does not start")
	}
	if act, _, _, _ := g.anim.Acting(); act != s.Act {
		t.Fatalf("it plays %v, want %s", act, s.Act.Name)
	}
	const frame = 1.0 / 60
	for now := 0.0; now < seconds; now += frame {
		in.Yaw = g.blowYaw
		g.move(spearMoves(g, in), frame)
		g.animate(frame)
		if see != nil {
			see(now + frame)
		}
	}
}

// Straight Through: still like a gate, whatever is pressed, and then away.
func TestTheSpearStandsStillAndThenGoes(t *testing.T) {
	g := realSpear(t, spearThrough)
	from := g.player.Pos
	spearUse(t, g, spearThrough, 0.6, physics.Input{Forward: 1}, func(now float64) {
		if d := dist(from, g.player.Pos); now < 0.26 && d > 0.05 {
			t.Fatalf("at %.2f s it has gone %.2f", now, d)
		}
	})
	if d := dist(from, g.player.Pos); d < 6 {
		t.Errorf("it went %.2f, want 8 or up to what is in the way", d)
	}
}

// Under the great face the keeper may walk.
func TestTheSpearsKeeperWalksUnderTheFace(t *testing.T) {
	g := realSpear(t, spearThrough, 0, 0, 0, 0, 1)
	from := g.player.Pos
	walked := 0.0
	spearUse(t, g, spearThrough, 0.95, physics.Input{Forward: 1, AttackShare: 0.6}, func(float64) { walked = dist(from, g.player.Pos) })
	if walked < 1 {
		t.Errorf("they walked %.2f while it stared", walked)
	}
	if !g.stepping.Waits() {
		t.Error("the line is on its way before the blink")
	}
}

// Vault Back leaves the ground once the point is in, and lands behind.
func TestTheSpearVaultsBack(t *testing.T) {
	g := realSpear(t, spearVault)
	from, high := g.player.Pos, 0.0
	left := math.Inf(1)
	spearUse(t, g, spearVault, 0.9, physics.Input{}, func(now float64) {
		high = max(high, g.player.Pos[1]-from[1])
		if high > 0.05 {
			left = min(left, now)
		}
	})
	if left < 0.15 || left > 0.26 || high < 1 {
		t.Errorf("the feet leave at %.2f s and go %.2f up, want 0.16 and over a knee", left, high)
	}
	sin, cos := math.Sincos(g.blowYaw)
	if back := -(g.player.Pos[0]-from[0])*cos - (g.player.Pos[2]-from[2])*sin; back < 4 {
		t.Errorf("it went %.2f back, want 6 or up to what is in the way", back)
	}
}

// The bent shaft throws its own keeper, and nobody else.
func TestTheSlingshotThrowsItsKeeper(t *testing.T) {
	s := proto.Spot{ID: 7, Who: me, Family: progress.Spear, Skill: spearVault, Length: 9, Width: 2, Inner: spearSlings, From: 1, Until: 2, Patch: true}
	g := realSpear(t, spearVault, 0, 2)
	if spearHears(g, s); !g.stepping.On() {
		t.Error("its keeper stays")
	}
	for name, change := range map[string]func(*game, *proto.Spot){
		"another's":    func(_ *game, e *proto.Spot) { e.Who = me + 1 },
		"a plain line": func(_ *game, e *proto.Spot) { e.Inner = 0 },
		"too far":      func(_ *game, e *proto.Spot) { e.Length = 60 },
		"no number":    func(_ *game, e *proto.Spot) { e.Length = math.NaN() },
		"building":     func(g *game, _ *proto.Spot) { g.mode = building },
	} {
		g, e := realSpear(t, spearVault, 0, 2), s
		change(g, &e)
		if spearHears(g, e); g.stepping.On() {
			t.Errorf("%s: it throws the player", name)
		}
	}
}

// Perch: the pole carries its keeper up, the spear is under them and not in
// their hands, and once they are off it is in the hands again.
func TestThePerchCarriesItsKeeper(t *testing.T) {
	g := realSpear(t, spearVault, 0, 1)
	v, _ := combat.Own[combat.SpearPerch](g.fight.Weapon().Pick(spearVault))
	from := g.player.Pos
	now := g.sclock.server(g.now())
	g.learnLaid(proto.Laid{ID: 5, Who: me, What: proto.LaidPillar, Type: progress.Spear, Skill: spearVault, Pos: from, Size: [3]float64{0.9, v.Height, 0.9}, From: now, Until: now + v.Seconds})
	spearUse(t, g, spearVault, 0.8, physics.Input{}, nil)
	if up := g.player.Pos[1] - from[1]; math.Abs(up-v.Height) > 0.05 {
		t.Errorf("they stand %.2f up, want %.2f", up, v.Height)
	}
	m, holds := weaponMade{main: &figure.Item{}}, lookAt(progress.Spear).holds
	act, _, _, since := g.anim.Acting()
	if holds(m, act, since).main != nil {
		t.Error("they stand on the spear and hold it too")
	}
	if holds(m, pose.SkillClip("spear-vault"), since).main == nil {
		t.Error("the plain vault lets go of it")
	}
	spearHears(g, proto.LaidGone{ID: 5, By: me, At: now + 1})
	for range 20 {
		g.animate(1.0 / 60)
	}
	if act, _, _, _ := g.anim.Acting(); act != nil {
		t.Errorf("hopped off, the body still plays %s", act.Name)
	}
}

// Propeller: up, along for two seconds, and down again no faster than it
// sinks. How far that is is what docs/storyboards/spear.md says.
func TestThePropellerFloats(t *testing.T) {
	g := realSpear(t, spearWheel, 0, 0, 0, 1)
	fxHold = true
	defer func() { fxHold = false }()
	from, high, air, along := g.player.Pos, 0.0, 0.0, 0.0
	share := g.fight.Weapon().Pick(spearWheel).Held.Walk
	spearUse(t, g, spearWheel, 3.2, physics.Input{Forward: 1, AttackShare: share}, func(float64) {
		up := g.player.Pos[1] - from[1]
		high = max(high, up)
		if !g.player.OnGround {
			air += 1.0 / 60
			along = math.Hypot(g.player.Pos[0]-from[0], g.player.Pos[2]-from[2])
		}
	})
	t.Logf("up %.2f, in the air %.2f s, %.2f along", high, air, along)
	if high < 2.3 || high > 3.2 || air < 1.8 || air > 2.8 || along > 12 {
		t.Errorf("it goes %.2f up, is in the air %.2f s and gets %.2f along", high, air, along)
	}
}
