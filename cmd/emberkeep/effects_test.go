package main

import (
	"math"
	"path/filepath"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// landSlam starts the player's slam and plays it to just after its hit.
func landSlam(t *testing.T, g *game) {
	t.Helper()
	g.mode = fighting
	g.fight.Aim(1)
	if !g.attack() {
		t.Fatal("the slam did not start")
	}
	act, _, _, _ := g.anim.Acting()
	for t0 := 0.0; t0 < act.HitTime()+0.05; t0 += 1.0 / 60 {
		g.animate(1.0 / 60)
	}
}

func TestASlamThrowsUpItsOwnGround(t *testing.T) {
	g := fighter() // stands on stone
	landSlam(t, g)
	n := kinds(g)
	if n["debris"] != 12 || n["spark"] != 14 || flashes(g) != 1 { // stone: few, big cubes (#479)
		t.Fatalf("a slam on stone threw %v and %d flashes; want 12 pieces, 14 sparks, 1 flash", n, flashes(g))
	}
	stone := atlas.Average(world.Stone.Tile(world.FaceTop))
	for _, p := range g.thrown.Pieces() {
		if p.Kind != "debris" {
			continue
		}
		// The ground's colour, within 8% each way.
		if d := math.Abs(float64(p.Colour.R) - float64(stone.R)); d > 0.08*float64(stone.R)+1 {
			t.Errorf("a piece of stone ground is %v, want about %v", p.Colour, stone)
		}
	}
	for i := 0; i < 120; i++ {
		g.animate(1.0 / 60)
	}
	if pieces(g)+puffs(g)+flashes(g) != 0 {
		t.Error("what the slam threw up is still there two seconds later")
	}
}

func TestASwingChipsTheGroundAtItsTip(t *testing.T) {
	g := fighter()
	g.mode = fighting
	g.player.OnGround = true
	if !g.attack() || g.blow != 0 {
		t.Fatal("the swing did not start")
	}
	for t0 := 0.0; t0 < pose.Slash.HitTime()+0.02; t0 += 1.0 / 60 {
		g.animate(1.0 / 60)
	}
	if n := kinds(g); n["debris"] != 3 || n["spark"] != 6 {
		t.Fatalf("a swing on stone threw %v; want 3 pieces and 6 sparks", n)
	}
	for _, p := range g.thrown.Pieces() {
		if d := math.Hypot(p.Pos[0]-g.player.Pos[0], p.Pos[2]-g.player.Pos[2]); d < 1 {
			t.Errorf("a piece starts %v from the feet, not at the blade's tip", d)
		}
	}
}

// TestTwoGamesShowTheSamePiecesForTheSameSlam is the co-op rule: the
// striker's game and another player's game, fed the same blow, throw the
// same pieces the same way. The other's game shows fewer of them, as it is
// a friend's hit (#479).
func TestTwoGamesShowTheSamePiecesForTheSameSlam(t *testing.T) {
	ann := fighter()
	var sent []proto.Request
	ann.link = linkFunc(func(r proto.Request) { sent = append(sent, r) })
	ann.strikes = 41 // Ann has struck before
	landSlam(t, ann)
	var strike proto.Strike
	for _, r := range sent {
		if s, ok := r.(proto.Strike); ok {
			strike = s
		}
	}
	if strike.Seed == 0 || strike.Seed != ann.blowSeed {
		t.Fatalf("the strike was sent with seed %d; the slam used %d", strike.Seed, ann.blowSeed)
	}
	// Bob's game sees Ann where she stands, hears her Blow as the server
	// passes it on, and plays her body to its hit.
	bob := fighter()
	bob.thrown.Emit(impact.Hit{Move: impact.MoveSwing, Seed: 5, At: [3]float64{ownX - 9, 11, ownZ}}) // something before
	o := &other{pos: ann.player.Pos, shown: ann.player.Pos, yaw: ann.turned, turned: ann.turned}
	bob.others = map[int]*other{me + 1: o}
	bob.hear([]proto.Event{proto.Blow{Who: me + 1, Skill: strike.Skill, Seed: strike.Seed}})
	act, _, _, _ := o.anim.Acting()
	if act == nil {
		t.Fatal("Bob's game did not play Ann's slam")
	}
	for t0 := 0.0; t0 < act.HitTime()+0.05; t0 += 1.0 / 60 {
		bob.otherActs(o, pose.Input{Ground: true, Ready: true}, 1.0/60, func() *figure.Figure { return nil })
		bob.thrown.Pass(1.0 / 60)
	}
	// Ann's game moved her pieces on for the same time since the hit.
	cubes := func(g *game) (out []impact.Piece) {
		for _, p := range g.thrown.Pieces() {
			if p.Kind == "debris" && math.Hypot(p.Pos[0]-ownX, p.Pos[2]-ownZ) < 5 {
				out = append(out, p)
			}
		}
		return out
	}
	a, b := cubes(ann), cubes(bob)
	if len(b) == 0 || len(b) >= len(a) {
		t.Fatalf("Ann's game shows %d cubes and Bob's %d; want fewer in Bob's", len(a), len(b))
	}
	for _, y := range b {
		if !slices.ContainsFunc(a, func(x impact.Piece) bool {
			return x.Colour == y.Colour && x.Size == y.Size &&
				math.Abs(x.Pos[0]-y.Pos[0]) < 1e-6 && math.Abs(x.Pos[1]-y.Pos[1]) < 1e-6 && math.Abs(x.Pos[2]-y.Pos[2]) < 1e-6
		}) {
			t.Fatalf("Bob's game shows a cube Ann's does not: %+v", y)
		}
	}
	// Ann's next blow has another seed.
	ann.anim.Stop()
	ann.fight.Advance(5)
	was := ann.blowSeed
	ann.mode = fighting
	if !ann.attack() || ann.blowSeed == was {
		t.Error("the next blow has the same seed")
	}
}

// linkFunc is a link to a server that only takes requests.
type linkFunc func(proto.Request)

func (f linkFunc) Send(r proto.Request)  { f(r) }
func (f linkFunc) Events() []proto.Event { return nil }
func (f linkFunc) Err() error            { return nil }
func (f linkFunc) Close()                {}

func TestACreaturesAttackThrowsUpWhereItLands(t *testing.T) {
	for _, c := range []struct {
		kind, attack int
		want         int
	}{
		{proto.Sproutling, proto.SeedlingHop, 10},
		{proto.Cinderhound, proto.EmberLunge, 12},
	} {
		g, id := withCreature(t, c.kind)
		a := creature.AttackNumbered(c.attack)
		w := proto.WindUp{ID: id, Attack: c.attack, Form: a.Form, At: [3]float64{ownX, 11, ownZ}, Facing: 0.5, Start: 10, WindUp: a.WindUp}
		if a.Form == proto.Circle {
			w.Radius = a.Radius
		} else {
			w.Length, w.Width = a.Length, a.Width
		}
		g.creatureEvent(w)
		g.creatureEvent(proto.Landed{ID: id, At: 10 + a.WindUp})
		if n := kinds(g); n["debris"] != c.want {
			t.Errorf("attack %d threw %v, want %d pieces", c.attack, n, c.want)
		}
		// Another game hearing the same events throws the same pieces.
		h, id2 := withCreature(t, c.kind)
		if id2 != id {
			t.Fatal("the creatures differ")
		}
		h.creatureEvent(w)
		h.creatureEvent(proto.Landed{ID: id, At: 10 + a.WindUp})
		if !slices.Equal(g.thrown.Pieces(), h.thrown.Pieces()) {
			t.Errorf("attack %d: two games threw different pieces", c.attack)
		}
	}
}

// withCreature gives a game with one creature of a kind in it.
func withCreature(t *testing.T, kind int) (*game, int) {
	t.Helper()
	g := fighter()
	const id = 4
	g.sees(proto.Thing{ID: id, Kind: kind, Pos: [3]float64{ownX, 11, ownZ}, Health: 30, Most: 30})
	if g.beastOf(id) == nil {
		t.Fatalf("kind %d is not a creature", kind)
	}
	return g, id
}

func TestADodgePuffsAtItsStartAndItsEnd(t *testing.T) {
	g := fighter()
	g.dodged(true)
	if n := kinds(g); n["dust"] != 3 {
		t.Fatalf("a dodge's start threw %v, want 3 puffs", n)
	}
	g.dodged(false)
	if n := kinds(g); n["dust"] != 5 {
		t.Fatalf("a dodge's end threw %v more, want 2 puffs", n)
	}
}

// Spec section 4.3: every new player dust puff inside an active
// telegraph is at most 30% opaque, a dodge's too.
func TestADodgeInsideATelegraphCapsItsDust(t *testing.T) {
	g := fighter()
	g.wall = func() float64 { return 100 }
	g.warnings = []warning{{id: 9, t: telegraph.Telegraph{Shape: telegraph.Shape{Form: telegraph.Circle,
		At: [3]float32{ownX, 11, ownZ}, Radius: 20}, Start: 99, WindUp: 5}}}
	g.dodged(true)
	for _, p := range g.thrown.Pieces() {
		if p.Kind == "dust" && p.Colour.A > 77 { // 30%; the emitter's own is 70%
			t.Errorf("a dodge puff inside a telegraph has opacity %d, want at most 77", p.Colour.A)
		}
	}
}

func TestInsideATelegraphTheSlamThrowsLess(t *testing.T) {
	g := fighter()
	g.wall = func() float64 { return 100 }
	// A strip over all the ground in front of the player, in its wind-up.
	g.warnings = []warning{{id: 9, t: telegraph.Telegraph{Shape: telegraph.Shape{Form: telegraph.Circle,
		At: [3]float32{ownX, 11, ownZ}, Radius: 20}, Start: 99, WindUp: 5}}}
	landSlam(t, g)
	if n := kinds(g); n["spark"] != 0 || n["debris"] >= 30 || flashes(g) != 0 {
		t.Errorf("inside a telegraph a slam threw %v and %d flashes; want fewer pieces, no sparks, no flash", n, flashes(g))
	}
}

func TestTheEffectsSettingPicksTheQualityAndIsKept(t *testing.T) {
	t.Cleanup(func() { impact.SetQuality(impact.High) })
	path := filepath.Join(t.TempDir(), "Emberkeep", settingsFile)
	g := fighter()
	g.keepAt = path
	if g.chosen(setEffects) != 0 || g.settings.quality() != impact.High {
		t.Fatal("effects are not High by default")
	}
	g.escape()
	g.choose(rowSettings)
	for range setEffects {
		g.press(menuKeys{down: true})
	}
	if g.menu.set.row != setEffects {
		t.Fatalf("Down went to row %d", g.menu.set.row)
	}
	g.press(menuKeys{right: true})
	if impact.CurrentQuality() != impact.Low || loadSettings(path).quality() != impact.Low {
		t.Fatalf("Right: quality %v, kept %v; want Low", impact.CurrentQuality(), loadSettings(path).quality())
	}
	g.press(menuKeys{right: true})
	g.press(menuKeys{right: true})
	if impact.CurrentQuality() != impact.EffectsOff || loadSettings(path).Effects != "off" {
		t.Fatalf("Right twice more: quality %v, kept %q; want Off", impact.CurrentQuality(), loadSettings(path).Effects)
	}
	g.press(menuKeys{choose: true})
	if impact.CurrentQuality() != impact.High {
		t.Errorf("Enter from Off went to %v, want High", impact.CurrentQuality())
	}
	g.press(menuKeys{left: true})
	if impact.CurrentQuality() != impact.High {
		t.Errorf("Left from High went to %v", impact.CurrentQuality())
	}
	if (settings{Effects: "loud"}).quality() != impact.High || (settings{}).quality() != impact.High {
		t.Error("a missing or unknown effects setting is not High")
	}
}

func TestEnteringAWorldTakesTheOldWorldsTrailAway(t *testing.T) {
	t.Cleanup(func() { impact.SetQuality(impact.High) })
	impact.SetQuality(impact.High)
	g := fighter()
	g.trail.Follow(1.0/60, true, [3]float64{}, [3]float64{0, 1, 0})
	if g.trail.Pieces() == 0 {
		t.Fatal("the old world's trail was not laid")
	}
	if !g.enters(proto.Entered{World: proto.Grounds, At: [3]float64{90, 11, 90}}) {
		t.Fatal("the new world was refused")
	}
	if g.trail.Pieces() != 0 {
		t.Error("entering a world kept the old world's blade trail")
	}
}

func TestShowSlamStillHasItsGroundFlash(t *testing.T) {
	g := fighter()
	g.mode = fighting
	showSlam(g)
	if flashes(g) != 1 {
		t.Fatalf("the -slam picture has %d ground flashes, want 1", flashes(g))
	}
	if age, last := g.thrown.Flash(0); !(age > 0 && age < last) {
		t.Errorf("the -slam picture's ground flash is at %v of %v seconds", age, last)
	}
}

func TestEffectsEndWhileFlying(t *testing.T) {
	g := fighter()
	g.flying = true
	g.thrown.Emit(impact.Hit{Move: impact.MoveSwingTarget, At: g.eye})
	g.update(false, false, 0.6)
	if puffs(g) != 0 {
		t.Errorf("%d puffs remain after their lifetime in the flying view", puffs(g))
	}
}

func TestAHitOnATargetRaisesDustThere(t *testing.T) {
	g := fighter()
	g.things = map[int]*seen{7: {pos: [3]float64{3, 11, 4}, health: 100, most: 100, struck: neverHit}}
	g.hurts(proto.Hurt{ID: 7, By: me + 1, Harm: 10, Health: 90})
	if puffs(g) != 0 {
		t.Error("another player's hit raises dust")
	}
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 10, Health: 80})
	if puffs(g) != 2 {
		t.Errorf("the player's swing raised %d puffs", puffs(g))
	}
	g.blow = 1
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 25, Health: 55})
	if puffs(g) != 4 {
		t.Errorf("after the slam there are %d puffs", puffs(g))
	}
	for _, p := range g.thrown.Pieces() {
		if math.Hypot(p.Pos[0]-3, p.Pos[2]-4) > 0.6+1e-9 {
			t.Errorf("a puff is at %v, not at the target", p.Pos)
		}
	}
	if pieces(g) != 0 {
		t.Error("a hit on a target threw pieces of ground")
	}
}

func TestAPlayerHitOnATargetInsideATelegraphLimitsItsDust(t *testing.T) {
	g := fighter()
	g.wall = func() float64 { return 100 }
	at := [3]float64{ownX, 11, ownZ}
	g.things = map[int]*seen{7: {pos: at, health: 100, most: 100, struck: neverHit}}
	g.warnings = []warning{{id: 9, t: telegraph.Telegraph{Shape: telegraph.Shape{Form: telegraph.Circle,
		At: [3]float32{ownX, 11, ownZ}, Radius: 20}, Start: 99, WindUp: 5}}}
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 10, Health: 90})
	for _, p := range g.thrown.Pieces() {
		if p.Kind == "dust" && p.Colour.A > 77 { // at most 30% opacity
			t.Errorf("a target-hit puff inside a telegraph has opacity %d, want at most 77", p.Colour.A)
		}
	}
}

func TestWhatWasThrownStaysInTheOldWorld(t *testing.T) {
	g := fighter()
	g.thrown.Emit(impact.Hit{Move: impact.MoveSwing, At: g.player.Pos, Ground: g.groundNear(11)})
	g.glow(impact.Light, g.eye)
	if !g.enters(proto.Entered{World: proto.Grounds, At: [3]float64{1, 2, 3}}) {
		t.Fatal("the game did not enter the grounds")
	}
	if pieces(g)+puffs(g)+flashes(g) != 0 {
		t.Error("debris from the old world came along")
	}
	if g.glows.Count() != 0 {
		t.Error("a flash of light from the old world came along")
	}
}

// kinds counts what the hits have thrown up, by kind.
func kinds(g *game) map[string]int {
	n := map[string]int{}
	for _, p := range g.thrown.Pieces() {
		n[p.Kind]++
	}
	return n
}

// pieces, puffs and flashes count what the player's hits have thrown up.
func pieces(g *game) int  { n, _, _ := g.thrown.Counts(); return n }
func puffs(g *game) int   { _, n, _ := g.thrown.Counts(); return n }
func flashes(g *game) int { _, _, n := g.thrown.Counts(); return n }

// With a body, the swing's chip is thrown from the tip of the sword in
// the hand, read from its bones, and the swing lays its trail from 250 to
// 400 ms; with no body the data's place in front of the feet stands in
// (#204).
func TestASwingThrowsFromTheBladesTipAndLaysItsTrail(t *testing.T) {
	was := models
	models = figure.Shapes()
	t.Cleanup(func() { models = was })
	g := fighter()
	g.mode = fighting
	g.player.OnGround = true
	if !g.attack() || g.blow != 0 {
		t.Fatal("the swing did not start")
	}
	// The tip and the chips are taken in the frame the hit lands in:
	// the blade moves fast through the hit (#232).
	var tip [3]float64
	var ds []impact.Piece
	laid := 0
	for t0 := 0.0; t0 < pose.Slash.HitTime()+0.02; t0 += 1.0 / 60 {
		g.animate(1.0 / 60)
		if ds == nil && len(g.thrown.Pieces()) > 0 {
			ds = append(ds, g.thrown.Pieces()...)
			_, tip, _ = g.ownBody().BladeLine()
		}
		g.followTrails(1.0/60, nil, g.ownBody())
		laid = max(laid, g.trail.Pieces())
	}
	if len(ds) == 0 {
		t.Fatal("the swing threw nothing")
	}
	var mid [2]float64
	for _, p := range ds {
		mid[0] += p.Pos[0] / float64(len(ds))
		mid[1] += p.Pos[2] / float64(len(ds))
	}
	if d := math.Hypot(mid[0]-tip[0], mid[1]-tip[2]); d > 0.5 {
		t.Errorf("the chip is thrown %v from the blade's tip", d)
	}
	if laid < 2 {
		t.Errorf("the swing laid %d pieces of trail, want a trail", laid)
	}
	for t0 := 0.0; t0 < 0.5; t0 += 1.0 / 60 {
		g.animate(1.0 / 60)
		g.followTrails(1.0/60, nil, g.ownBody())
	}
	if n := g.trail.Pieces(); n != 0 {
		t.Errorf("%d pieces of trail long after the swing", n)
	}
}

// A dodge roll that takes a swing over before its hit stops its trail
// with the tuck, and the cancelled swing chips no ground; its body goes
// on to its end, unseen (#202).
func TestARollStopsTheSwingsTrailAndChip(t *testing.T) {
	was := models
	models = figure.Shapes()
	t.Cleanup(func() { models = was })
	g := fighter()
	g.mode = fighting
	g.player.OnGround = true
	if !g.attack() || g.blow != 0 {
		t.Fatal("the swing did not start")
	}
	g.anim.Advance(pose.Input{Ground: true, Ready: true, Roll: 0.5}, 1.0/120) // a roll starts
	laid := 0
	for t0 := 0.0; t0 < pose.Slash.HitTime()+0.02; t0 += 1.0 / 60 {
		g.animate(1.0 / 60)
		g.followTrails(1.0/60, nil, g.ownBody())
		laid = max(laid, g.trail.Pieces())
	}
	if act, _, _, _ := g.anim.Acting(); act != pose.Slash || !g.anim.Tucked() {
		t.Fatalf("the swing is %v, tucked %v", act, g.anim.Tucked())
	}
	if laid != 0 {
		t.Errorf("the tucked swing laid %d pieces of trail", laid)
	}
	if n := len(g.thrown.Pieces()); n != 0 {
		t.Errorf("the cancelled swing threw %d pieces from the ground", n)
	}
}
