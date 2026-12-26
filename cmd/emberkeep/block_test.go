package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// blocks gives the Blocks a game told the server.
func blocks(asked []proto.Request) (out []bool) {
	for _, r := range asked {
		if b, ok := r.(proto.Block); ok {
			out = append(out, b.On)
		}
	}
	return out
}

// holdRight plays frames of the main loop with the right button as it is.
func holdRight(g *game, seconds float64, live, down bool) {
	for t := 0.0; t < seconds; t += physics.Tick {
		*testClocks[g] += physics.Tick
		g.animate(physics.Tick)
		g.passBlock(live, down)
	}
}

// A held right button is a raised shield at once, a slow walk and a body
// that looks at the aim; letting go ends it, and a blow comes out of it.
func TestTheRightButtonHoldsABlock(t *testing.T) {
	g, asked := comboGame(t)
	setNow(g, 100)
	b := fluidity.Tuned().Block
	g.blockPress()
	if !g.shield.up || g.walkShare() != b.MoveShare || len(blocks(*asked)) != 1 || !g.free() {
		t.Fatalf("on the press: up %v, walk share %v, told %v, free %v", g.shield.up, g.walkShare(), blocks(*asked), g.free())
	}
	g.aiml.yaw, g.aiml.seen = g.turned+2, true
	g.steer(g.turned, true, 0.01)
	if math.Abs(g.bodyAim-g.aimYaw()) > 1e-9 || g.shownYaw() != g.aimYaw() {
		t.Errorf("walking behind the shield the body goes to %v, not the aim %v", g.bodyAim, g.aimYaw())
	}
	holdRight(g, 3, true, true)
	if act, _, _, _ := g.anim.Acting(); act != guardClip() || !g.shield.up || len(blocks(*asked)) != 1 {
		t.Fatalf("held for 3 s: clip %v, up %v, told %v", act, g.shield.up, blocks(*asked))
	}

	// A blow ends it, and it comes up again after it, told with no release.
	if !g.attack() || g.shield.up {
		t.Fatal("no blow starts from behind the shield")
	}
	holdRight(g, 0.1, true, true)
	if g.shield.up {
		t.Error("the shield is up in the middle of a blow")
	}
	holdRight(g, 2, true, true)
	if got := blocks(*asked); !g.shield.up || len(got) != 2 || !got[1] {
		t.Errorf("after the blow: up %v, told %v", g.shield.up, got)
	}

	holdRight(g, 0.3, true, false)
	if act, _, _, _ := g.anim.Acting(); act != nil || g.shield.up || g.walkShare() != 0 {
		t.Errorf("let go: clip %v, up %v, walk share %v", act, g.shield.up, g.walkShare())
	}
	if got := blocks(*asked); len(got) != 3 || got[2] {
		t.Errorf("let go: told %v", got)
	}
}

// A tap holds the shield for as long as a press may parry.
func TestATapBlocksForTheParryWindow(t *testing.T) {
	g, asked := comboGame(t)
	setNow(g, 100)
	g.blockPress()
	holdRight(g, 0.1, true, false)
	if !g.shield.up {
		t.Error("a tap's shield is down before the window is over")
	}
	holdRight(g, 0.2, true, false)
	if got := blocks(*asked); g.shield.up || len(got) != 2 || got[1] {
		t.Errorf("after the window: up %v, told %v", g.shield.up, got)
	}
}

// Everything that takes the mouse or the hands away lowers the shield.
func TestABlockIsNeverStuck(t *testing.T) {
	for name, c := range map[string]struct {
		do   func(g *game)
		live bool
	}{
		"a menu, a journey or a lost window": {func(*game) {}, false},
		"flying":                             {func(g *game) { g.flying = true }, true},
		"swimming":                           {func(g *game) { g.player.Swimming = true }, true},
		"another weapon":                     {func(g *game) { g.wield(progress.Bow) }, true},
		"a quiet quest":                      {func(g *game) { g.quests.tiptoe.on = true }, true},
	} {
		g, asked := comboGame(t)
		setNow(g, 100)
		g.blockPress()
		if !g.shield.up {
			t.Fatal("no block")
		}
		c.do(g)
		*testClocks[g] += 0.01
		g.passBlock(c.live, true)
		if got := blocks(*asked); g.shield.up || len(got) != 2 || got[1] {
			t.Errorf("%s: up %v, told %v", name, g.shield.up, got)
		}
		// The button that is still down raises nothing when it is over.
		g.flying, g.player.Swimming, g.quests.tiptoe.on = false, false, false
		g.passBlock(true, true)
		if g.shield.up {
			t.Errorf("%s: the shield came up again without a press", name)
		}
	}
	g, asked := comboGame(t)
	setNow(g, 100)
	g.blockPress()
	g.rollCancels()
	told := false
	for _, r := range *asked {
		_, is := r.(proto.Roll)
		told = told || is
	}
	if g.shield.up || !told {
		t.Errorf("a roll: up %v, told %v", g.shield.up, told)
	}
	// Building has its own right button.
	g, asked = comboGame(t)
	setNow(g, 100)
	g.mode = building
	if g.blockPress(); g.shield.up || len(blocks(*asked)) != 0 {
		t.Error("a block in build mode")
	}
}

// The server's word of the player's own block changes nothing here, and its
// end leaves a Raise Shield that is still to come.
func TestTheServersWordOfTheOwnBlock(t *testing.T) {
	g, _ := comboGame(t)
	setNow(g, 100)
	now := g.sclock.server(g.now())
	g.learnGuarded(proto.Guarded{Who: me, From: now, Until: now + 1e6})
	if g.guarding() {
		t.Error("the far Until of a block is a raised shield")
	}
	g.guards = map[int]guardSeen{me: {from: now + 0.1, until: now + 3}}
	g.learnGuarded(proto.Guarded{Who: me, From: now, Until: now})
	if _, ok := g.guards[me]; !ok {
		t.Error("the end of the block took the Raise Shield that comes")
	}
}

// Another keeper's block is seen, though no Blow tells of it.
func TestAFriendsBlockIsSeen(t *testing.T) {
	g, _ := comboGame(t)
	setNow(g, 100)
	o := &other{fighting: true, weapon: progress.SwordShield, shown: g.player.Pos, pos: g.player.Pos}
	g.others = map[int]*other{me + 1: o}
	step := func(seconds float64) {
		for t := 0.0; t < seconds; t += physics.Tick {
			*testClocks[g] += physics.Tick
			g.otherActs(o, pose.Input{Ground: true, Ready: true}, physics.Tick, nil)
			g.holdGuard(me+1, &o.anim, o.fighting)
		}
	}
	now := g.sclock.server(g.now())
	g.learnGuarded(proto.Guarded{Who: me + 1, From: now, Until: now + 1e6})
	step(4)
	if act, _, _, _ := o.anim.Acting(); act != guardClip() {
		t.Fatalf("a friend who blocks plays %v", act)
	}
	g.learnGuarded(proto.Guarded{Who: me + 1, From: now + 4, Until: now + 4})
	step(0.05)
	if act, _, _, _ := o.anim.Acting(); act != nil {
		t.Error("a friend's lowered block is still up")
	}
}

// A parry stops the picture for the one who did it, and for no friend.
func TestAParryIsFelt(t *testing.T) {
	g, _ := comboGame(t)
	setNow(g, 100)
	g.others = map[int]*other{me + 1: {shown: g.player.Pos}}
	g.learnParried(proto.Parried{Who: me + 1, Thing: 5, At: 100})
	if g.impact.Holding() != 0 {
		t.Error("a friend's parry stops this picture")
	}
	g.learnParried(proto.Parried{Who: me, Thing: 5, At: 100})
	if got := g.impact.Holding(); math.Abs(got-0.08) > 0.01 {
		t.Errorf("the hit-stop is %v s, want about 0.08", got)
	}
	now := g.sclock.server(g.now())
	g.hear([]proto.Event{proto.Status{Who: me, What: proto.StatusCounter, Until: now + 4, At: now}})
	if w := g.stateWords(); len(w) != 1 || w[0] != "Counter 4" {
		t.Errorf("the words by the health: %q", w)
	}
}

// R drinks behind the shield, and the shield stays up (#670).
func TestADrinkLeavesTheBlockUp(t *testing.T) {
	g, asked := comboGame(t)
	setNow(g, 100)
	g.blockPress()
	holdRight(g, 1, true, true)
	n := len(*asked)
	g.drinkPotion()
	if len(*asked) != n+1 || (*asked)[n] != (proto.Drink{}) {
		t.Fatalf("told %v", (*asked)[n:])
	}
	holdRight(g, 1, true, true)
	if !g.shield.up || len(blocks(*asked)) != 1 {
		t.Errorf("after the drink: up %v, told %v", g.shield.up, blocks(*asked))
	}
}
