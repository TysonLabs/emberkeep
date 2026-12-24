package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The party's lantern and the Old Keeper in the game (#485).

// giantGame gives a game on a clock that reads as the server's.
func giantGame(at *float64) *game {
	g := &game{others: map[int]*other{}, mode: fighting}
	g.wall = func() float64 { return *at }
	g.hear([]proto.Event{proto.Lantern{At: *at}})
	return g
}

func theKeeper(phase int, from, until float64) proto.OldKeeper {
	return proto.OldKeeper{Phase: phase, Parts: [progress.Families]int{1, 1, 0, 1}, Pos: [3]float64{10, 5, 10}, Aim: [3]float64{20, 5, 10}, Radius: 8, From: from, Until: until}
}

// Every bone and extra of him belongs to one part, so that nothing of him is
// there before its keeper brings it.
func TestEveryBoneOfHimIsInAPart(t *testing.T) {
	c, err := castmodel.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	f := c.Figure("old_keeper")
	in := map[string]bool{}
	for _, g := range giantGroups {
		for _, b := range g {
			if in[b] {
				t.Errorf("%s is in two parts", b)
			}
			in[b] = true
		}
	}
	for _, b := range f.Bones.Bones {
		if !in[b.Name] && b.Name != "held_l" && b.Name != "held_r" { // what he holds is by its extra
			t.Errorf("bone %s is in no part", b.Name)
		}
	}
	for _, x := range f.Extras {
		if strings.HasPrefix(x, "eyes") || strings.HasPrefix(x, "mouth") {
			continue
		}
		if !in[":"+x] {
			t.Errorf("extra %s is in no part", x)
		}
	}
}

func TestHisPartsComeOneAfterTheOther(t *testing.T) {
	at := 100.0
	g := giantGame(&at)
	g.hear([]proto.Event{theKeeper(proto.OldKeeperComes, 100, 102.4)})
	there := func(bone string) float32 {
		f := g.giantFolk(at)
		if len(f) != 1 || f[0].Who != "old_keeper" {
			t.Fatalf("%d of him", len(f))
		}
		return f[0].Faint[bone]
	}
	at = 100.6
	if there("arm_l") != 1 || there("arm_r") != 0 || there("head") != 0 {
		t.Error("the shield arm is first")
	}
	at = 102.4
	if there("head") != 1 || there(":bow") != 1 {
		t.Error("not all there at the end")
	}
	if k := there("chest"); k != giantFaint {
		t.Errorf("the part nobody brought is %v there", k)
	}
	// A late keeper's part flies in.
	e := theKeeper(proto.OldKeeperMove, 102.4, 104.6)
	e.Parts[progress.Magic] = 1
	g.hear([]proto.Event{e})
	if there("chest") != 1 {
		t.Error("the late part is not in")
	}
	at = 120
	g.hear([]proto.Event{proto.OldKeeper{Phase: proto.OldKeeperGone}})
	if len(g.giantFolk(at)) != 0 || g.giant.said != nil {
		t.Error("he is still here")
	}
}

// He is one person: with the party he is not at home, and under a ceiling or
// for one keeper only parts of him come.
func TestThereIsOneOldKeeper(t *testing.T) {
	at := 100.0
	g := giantGame(&at)
	g.folk = []castSpot{{Key: "old_keeper", Who: "old_keeper"}, {Key: "pip", Who: "pip"}}
	if n := len(g.folkNow(0.1)); n != 2 {
		t.Fatalf("%d are here", n)
	}
	g.hear([]proto.Event{theKeeper(proto.OldKeeperComes, 100, 102.4)})
	at = 102
	n := 0
	for _, s := range g.folkNow(0.1) {
		if s.Who == "old_keeper" {
			n++
		}
	}
	if n != 1 || len(g.folk) != 2 {
		t.Errorf("%d of him, and %d at home", n, len(g.folk))
	}
	for _, f := range []progress.Family{progress.Melee, progress.Ranged, progress.Magic, progress.Support} {
		e := theKeeper(proto.OldKeeperMove, 100, 101.2)
		e.Alone, e.Parts = true, [progress.Families]int{}
		e.Parts[f] = 1
		g.hear([]proto.Event{e})
		at = 100.5
		got := g.giantFolk(at)
		if len(got) != 1 || !got[0].Bare || got[0].Pin == nil || got[0].Faint["head"] != 0 {
			t.Errorf("family %d alone: %+v", f, got)
		}
	}
	low := theKeeper(proto.OldKeeperMove, 100, 102.2)
	low.Low = true
	g.hear([]proto.Event{low})
	for _, s := range g.giantFolk(at) {
		if s.Faint["head"] != 0 || s.Faint["chest"] != 0 {
			t.Errorf("%s: his head is under the ceiling", s.Key)
		}
	}
}

// In a dungeon his last spot goes away before his farewell motes do. The
// cast view must start its ordinary fade instead of clearing him at once.
func TestTheOldKeeperFadesAsHeLeavesADungeon(t *testing.T) {
	at := 100.0
	g := giantGame(&at)
	g.at.realm = proto.Dungeon
	g.hear([]proto.Event{theKeeper(proto.OldKeeperComes, 100, 102.4)})
	v := newCastView(new(world.World))
	v.tend(g, true, 0.1)
	if len(v.actors) != 1 {
		t.Fatalf("he did not arrive: %d actors", len(v.actors))
	}
	g.hear([]proto.Event{theKeeper(proto.OldKeeperLeaves, 100, 104)})
	at = 102.5 // his figure is gone; its 1.6 second cast fade begins
	v.tend(g, true, 0.1)
	if len(v.actors) != 1 || !v.actors[0].going || !(v.actors[0].rise > 0) {
		t.Fatalf("the farewell was cleared: %+v", v.actors)
	}
}

// A part put down by a place on it stands there, whatever its movement is.
func TestAPinnedPartStandsWhereItIsPut(t *testing.T) {
	v := newCastView(new(world.World))
	to := [3]float64{12, 7, -3}
	s := giantPin("giant-shield", "shield", "held_l", inBlocks(shieldFoot), to, 0.7)
	for range 40 {
		v.update([]castSpot{s}, [3]float64{}, false, 0.1)
		got, ok := v.where("giant-shield", "held_l", inBlocks(shieldFoot))
		if !ok || math.Abs(got[0]-to[0])+math.Abs(got[1]-to[1])+math.Abs(got[2]-to[2]) > 1e-6 {
			t.Fatalf("it is at %v", got)
		}
	}
}

// Nothing he does hides an enemy or danger: before them he is seen through.
func TestHeNeverHidesDanger(t *testing.T) {
	at := 101.0
	g := giantGame(&at)
	g.cam.X, g.cam.Y, g.cam.Z = 0, 9, 10
	g.player.Pos = [3]float64{4, 5, 10}
	g.hear([]proto.Event{theKeeper(proto.OldKeeperMove, 100, 102.2)}) // at 10, 10
	g.giant.came = 90
	if f := g.folkNow(1); f[0].Veiled {
		t.Error("seen through for nothing")
	}
	g.things = map[int]*seen{7: {pos: [3]float64{22, 5, 10}}}
	soft := g.folkNow(1)[0].Faint["arm_l"]
	if soft >= 1 || soft < giantSoft-0.01 {
		t.Errorf("before an enemy that does nothing he is %v there", soft)
	}
	g.warnings = append(g.warnings, warning{t: telegraph.Telegraph{Shape: telegraph.Shape{At: [3]float32{22, 5, 10}, Radius: 3}, Start: 100.5, WindUp: 2}})
	f := g.folkNow(1)
	if !f[0].Veiled || f[0].Faint["arm_l"] > giantVeil+0.01 {
		t.Errorf("he hides where it will hit: %v", f[0].Faint["arm_l"])
	}
}

func TestTheKeyAsksOnlyWhenItDoesSomething(t *testing.T) {
	at := 100.0
	g := giantGame(&at)
	g.giantKeyWork(true)
	if g.giant.pressed {
		t.Error("the key is told with the lantern empty")
	}
	g.hear([]proto.Event{proto.Lantern{Full: 1, At: at}})
	g.giantKeyWork(true) // held since before it was full
	if !g.giant.pressed {
		t.Error("the key is not told")
	}
	g.hear([]proto.Event{proto.KeyHeld{Who: me, On: true, From: 100, Until: 108, At: 100}})
	if line, key := g.lanternWords(); key || line != "He is coming!" {
		t.Errorf("it says %q", line)
	}
	g.giantKeyWork(false)
	if g.giant.pressed {
		t.Error("it is not let go")
	}
	// A friend is asked in, and never hurried or counted.
	g.giant.held = nil
	if line, key := g.lanternWords(); !key || line != "Everyone, hold the key!" {
		t.Errorf("it says %q", line)
	}
}

// A keeper who missed the countdown may still bring their part until the
// goodbye, including after the great move has begun.
func TestALateKeeperIsStillInvited(t *testing.T) {
	at := 100.0
	g := giantGame(&at)
	g.hear([]proto.Event{
		proto.KeyHeld{Who: 2, On: true, From: 90, Until: 98, At: 90},
		theKeeper(proto.OldKeeperMove, 100, 102.2),
	})
	if line, key := g.lanternWords(); !key || line != "Come in!" || !g.giantAsks() {
		t.Fatalf("late keeper sees %q, key %v", line, key)
	}
	// The server accepts the late key and repeats the current phase with the
	// new part. That keeper must not be invited twice.
	g.hear([]proto.Event{
		proto.KeyHeld{Who: me, On: true, At: at},
		theKeeper(proto.OldKeeperMove, 100, 102.2),
	})
	if line, key := g.lanternWords(); key || line != "" || g.giantAsks() {
		t.Errorf("joined keeper sees %q, key %v", line, key)
	}
}

func TestThePanesLightOneByOne(t *testing.T) {
	at := 100.0
	g := giantGame(&at)
	for i, full := range []float64{0.2, 0.25, 0.6, 1} {
		at++
		g.hear([]proto.Event{proto.Lantern{Full: full, At: at}})
		lit := 0
		for _, l := range g.giant.lit {
			if l > 0 {
				lit++
			}
		}
		if lit != i {
			if i != 3 || lit != 4 {
				t.Errorf("at %.2f %d panes are lit", full, lit)
			}
		}
	}
	g.hear([]proto.Event{proto.Lantern{Full: math.NaN()}, proto.Lantern{Full: 7}})
	if g.giant.full != 1 {
		t.Errorf("it holds %v", g.giant.full)
	}
	g.hear([]proto.Event{proto.Lantern{Full: 0}})
	if g.giant.lit != [4]float64{} {
		t.Error("the panes stay lit")
	}
}

func TestHisNamesForThePlaces(t *testing.T) {
	g := &game{}
	if got := g.giantGoodnight(); got != "Goodnight, Keep!" {
		t.Error(got)
	}
	for _, d := range append(dungeonTier().Dungeons, &dungeonTier().End.Dungeon) {
		g.dungeon = &delving{id: d.ID}
		if got := g.giantGoodnight(); got == "Goodnight, Keep!" {
			t.Errorf("%s has no name for the great move", d.ID)
		}
	}
}
