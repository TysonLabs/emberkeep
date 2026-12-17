package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// rolledBlow has a game start a blow (skill 0, the swing, or 1, the
// slam), start a dodge roll at a time into it, and play on past the hit.
// It gives what the game told the server, how many pieces and sparks the
// blow threw up (the roll's own dust puffs aside), and what it felt and lit.
func rolledBlow(t *testing.T, g *game, skill int, rollAt float64) (asked []proto.Request, thrown int, felt bool, lit int) {
	t.Helper()
	g.link = linkFunc(func(r proto.Request) { asked = append(asked, r) })
	g.mode = fighting
	g.tick(physics.Input{}) // on the ground
	if skill == 1 {
		g.fight.Aim(1)
	}
	if !g.attack() || g.blow != skill {
		t.Fatalf("skill %d did not start", skill)
	}
	act, _, _, _ := g.anim.Acting()
	look := func() {
		felt = felt || g.impact.Holding() > 0 || g.impact.Now() > 0
		lit = max(lit, g.glows.Count())
		n := 0
		for _, p := range g.thrown.Pieces() {
			if p.Kind != "dust" { // the roll's own puffs are dust
				n++
			}
		}
		thrown = max(thrown, n)
	}
	for at := 0.0; at < rollAt; at += 1.0 / 120 {
		g.animate(1.0 / 120)
		look()
	}
	g.tick(physics.Input{Roll: true})
	if g.player.Rolling() == 0 {
		t.Fatal("the roll did not start")
	}
	for at := rollAt; at < act.HitTime()+0.1; at += 1.0 / 120 {
		g.animate(1.0 / 120)
		look()
	}
	return asked, thrown, felt, lit
}

// A dodge roll that starts before a blow's hit cancels it (#202): the
// striker's game shows no hit (no pieces, no hold or shake, no light),
// tells the server, and a cancelled slam costs no wait. A roll after the
// hit changes nothing.
func TestARollBeforeTheHitCancelsTheBlow(t *testing.T) {
	was := models
	models = figure.Shapes()
	t.Cleanup(func() { models = was })
	for _, skill := range []int{0, 1} {
		hit := pose.Slash.HitTime()
		if skill == 1 {
			hit = pose.Slam.HitTime()
		}
		g := fighter()
		asked, thrown, felt, lit := rolledBlow(t, g, skill, hit-0.05)
		if thrown != 0 || felt || lit != 0 {
			t.Errorf("skill %d cancelled: %d pieces, felt %v, %d lights", skill, thrown, felt, lit)
		}
		if !slices.Contains(asked, proto.Request(proto.Roll{})) {
			t.Errorf("skill %d cancelled: the server was told %v, with no Roll", skill, asked)
		}
		if left, _ := g.fight.Waiting(1); left != 0 {
			t.Errorf("skill %d cancelled: the slam waits %v s", skill, left)
		}
		if act, _, _, _ := g.anim.Acting(); act == nil || g.cover() != nil {
			t.Errorf("skill %d cancelled: the body does %v, and the ground still shows its shape", skill, act)
		}

		late := fighter()
		asked, thrown, felt, _ = rolledBlow(t, late, skill, hit+0.02)
		if thrown == 0 || (skill == 1 && !felt) {
			t.Errorf("skill %d, roll after the hit: %d pieces, felt %v", skill, thrown, felt)
		}
		if slices.Contains(asked, proto.Request(proto.Roll{})) {
			t.Errorf("skill %d, roll after the hit: the server was told of a Roll", skill)
		}
		if left, _ := late.fight.Waiting(1); skill == 1 && !(left > 0) {
			t.Error("a slam that landed does not wait")
		}
	}
}

// Movement can run two fixed ticks before one animation frame. If the
// first starts a roll at a shore and the second enters swimming water,
// the roll has already ended when animation next reads Player.Rolling.
// Its starting tick must still take over and cancel the blow (#202).
func TestARollEndingBetweenAnimationFramesStillCancelsTheBlow(t *testing.T) {
	was := models
	models = figure.Shapes()
	t.Cleanup(func() { models = was })
	g := fighter()
	g.mode = fighting
	g.at.realm = proto.Grounds     // no plot boundary confines the shore crossing
	g.player.Pos[0] = ownX + 0.999 // the next roll step crosses into the next block
	waterX := int(g.player.Pos[0]) + 1
	waterZ := int(g.player.Pos[2])
	g.valley.Set(waterX, 11, waterZ, world.Water)
	g.valley.Set(waterX, 12, waterZ, world.Water)
	if !g.attack() {
		t.Fatal("the swing did not start")
	}
	g.tick(physics.Input{Roll: true, Yaw: 0})
	if g.player.Rolling() == 0 {
		t.Fatal("the roll did not start before the shore")
	}
	g.tick(physics.Input{Roll: true, Yaw: 0})
	if g.player.Rolling() != 0 || !g.player.Swimming {
		t.Fatalf("after entering water at %v the roll is %v, swimming %v", g.player.Pos, g.player.Rolling(), g.player.Swimming)
	}
	// Animation has not run between the two movement ticks. It sees no
	// active roll now, but the starting tick must already have tucked it.
	for at := 0.0; at < pose.Slash.HitTime()+0.02; at += 1.0 / 120 {
		g.animate(1.0 / 120)
	}
	if !g.anim.Tucked() {
		t.Fatal("the roll that ended between frames did not take over the swing")
	}
	n := 0
	for _, p := range g.thrown.Pieces() {
		if p.Kind != "dust" { // the roll's start and end puffs
			n++
		}
	}
	if n != 0 || g.impact.Holding() > 0 || g.glows.Count() != 0 {
		t.Errorf("the cancelled swing made %d hit pieces, hold %v, and %d lights", n, g.impact.Holding(), g.glows.Count())
	}
}

// Two games agree (#202): another player's game, told by the server that
// the blow was cancelled before its hit, ends it and shows no hit either;
// told nothing, it shows the hit as the striker's game does.
func TestAnotherGameShowsNoCancelledHit(t *testing.T) {
	for _, cancelled := range []bool{true, false} {
		bob := fighter()
		o := &other{pos: bob.player.Pos, shown: bob.player.Pos, fighting: true}
		bob.others = map[int]*other{me + 1: o}
		bob.hear([]proto.Event{proto.Blow{Who: me + 1, Skill: 1, Seed: 31}})
		act, _, _, _ := o.anim.Acting()
		if act != pose.Slam {
			t.Fatal("Bob's game did not play the slam")
		}
		for k := 0; float64(k)/60 < act.HitTime()+0.1; k++ {
			if cancelled && k == 12 { // 200 ms in, before the 362 ms hit
				bob.hear([]proto.Event{proto.BlowCancelled{Who: me + 1, Seed: 99}}) // another blow's: no change
				if a, _, _, _ := o.anim.Acting(); a == nil {
					t.Fatal("a cancel of another blow ended this one")
				}
				bob.hear([]proto.Event{proto.BlowCancelled{Who: me + 1, Seed: 31}})
			}
			bob.otherActs(o, pose.Input{Ground: true, Ready: true}, 1.0/60, func() *figure.Figure { return nil })
		}
		n := len(bob.thrown.Pieces())
		switch {
		case cancelled && n != 0:
			t.Errorf("Bob's game threw %d pieces for a cancelled slam", n)
		case !cancelled && n == 0:
			t.Error("Bob's game threw nothing for a slam that landed")
		}
	}
}
