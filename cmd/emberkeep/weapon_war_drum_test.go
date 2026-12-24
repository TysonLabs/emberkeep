package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A beat of a drum roll on the player takes its time off their waits, one on
// a friend does not.
func TestADrumRollHurriesThePlayer(t *testing.T) {
	g := &game{}
	g.fight.Hold(combat.Of(progress.Bow))
	g.fight.UseSkill(1, true)
	wait := func() float64 { left, _ := g.fight.Waiting(1); return left }
	was := wait()
	if was <= 2 {
		t.Fatalf("the skill waits %v", was)
	}
	beat := proto.Spot{ID: 1, Who: 2, Family: progress.WarDrum, Skill: drumRoll, Radius: combat.DrumMark, From: 0, Until: 0.5, Patch: true, Follow: me + 1}
	if drumHears(g, beat); wait() != was {
		t.Error("a friend's beat hurried the player")
	}
	beat.Follow = me
	if drumHears(g, beat); wait() != was-combat.DrumGives(0, 0) {
		t.Errorf("it waits %v after a beat, from %v", wait(), was)
	}
}

// A jump from Bouncy Ground is a high one, and from beside it a plain one.
func TestBouncyGroundThrowsAJumpUp(t *testing.T) {
	g := &game{}
	g.player.OnGround = true
	now := g.sclock.server(g.now())
	g.spots = []proto.Spot{{ID: 1, Family: progress.WarDrum, Skill: drumStomp, Twist: proto.TwistLook(3, 2), Radius: 4.5, From: now - 1, Until: now + 3, Patch: true}}
	if in := g.weaponMoves(physics.Input{Jump: true}); in.Jump || in.Hop <= 2 {
		t.Errorf("on it: %+v", in)
	}
	if in := g.weaponMoves(physics.Input{}); in.Hop != 0 {
		t.Error("it throws up who does not jump")
	}
	g.player.Pos[0] = 6
	if in := g.weaponMoves(physics.Input{Jump: true}); !in.Jump || in.Hop != 0 {
		t.Errorf("beside it: %+v", in)
	}
}

// A keeper whose body overlaps the bouncy circle is on it by the same rule
// the server uses to apply the ground's pulses.
func TestWarDrumSkillBouncesAtTheGroundEdge(t *testing.T) {
	g := &game{}
	g.player.OnGround = true
	now := g.sclock.server(g.now())
	g.spots = []proto.Spot{{ID: 1, Family: progress.WarDrum, Skill: drumStomp, Twist: proto.TwistLook(3, 2), Radius: 4.5, From: now - 1, Until: now + 3, Patch: true}}
	g.player.Pos[0] = g.spots[0].Radius + physics.HalfWidth/2
	if in := g.weaponMoves(physics.Input{Jump: true}); in.Jump || in.Hop <= 2 {
		t.Errorf("overlapping its edge: %+v", in)
	}
}
