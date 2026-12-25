package main

import (
	"fmt"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// told is a link that keeps what the game asks.
type told struct {
	client.Link
	asked []proto.Request
}

func (l *told) Send(r proto.Request) { l.asked = append(l.asked, r) }

// putStand puts a stand on the ground so far from the player.
func putStand(t *testing.T, g *game, dx, dz int) gear.Place {
	t.Helper()
	p := g.player.Pos
	at := gear.Place{Home: [3]int{int(p[0]) + dx, int(p[1]), int(p[2]) + dz}, Fitting: world.Fitting{ID: fitting.ArmourStand, At: [3]uint8{7, 0, 7}}}
	if !g.valley.AddFitting(at.Home[0], at.Home[1], at.Home[2], at.Fitting) {
		t.Fatalf("no stand at %v", at)
	}
	return at
}

func tierStand(who int, at gear.Place, tier loot.Tier) proto.Stand {
	e := proto.Stand{Who: who, At: at, Weapon: progress.NoWeapon}
	e.Gear[loot.Helm].Tier = tier
	return e
}

// The gear looks the way the wood does: a point of the fitting's front turns
// with it as the fitting's own box does.
func TestStandGearTurnsWithTheWood(t *testing.T) {
	f := world.Fitting{ID: fitting.ArmourStand, At: [3]uint8{7, 0, 7}}
	front := [2]float64{0, 1} // towards +z, as drawn
	for turn := range 4 {
		at := gear.Place{Home: [3]int{10, 20, 30}, Fitting: f}
		foot, yaw := standSpot(at)
		if foot[1] != 20 || math.Abs(foot[0]-10.5) > 0.04 || math.Abs(foot[2]-30.5) > 0.04 {
			t.Errorf("turn %d: its foot is at %v", turn, foot)
		}
		// The model looks along (cos, sin) of its yaw (rig.Yaw takes +x to +z).
		if x, z := math.Cos(yaw), math.Sin(yaw); math.Hypot(x-front[0], z-front[1]) > 1e-9 {
			t.Errorf("turn %d: the gear looks along %.1f %.1f, the wood along %v", turn, x, z, front)
		}
		f = f.Turned(1)
		front = [2]float64{-front[1], front[0]} // as Turned moves a place: x, z to -z, x
	}
}

func TestStandsAreDrawnWhereTheyStand(t *testing.T) {
	g := fighter()
	at := putStand(t, g, 3, 0)
	g.hear([]proto.Event{tierStand(2, at, loot.AmberGilt)})
	eye := g.eye
	if got := g.standsNow(eye); len(got) != 1 || got[0].of.look.Helm != loot.AmberGilt.ID() {
		t.Fatalf("a friend's stand: %+v", got)
	}
	far := eye
	far[0] += standsFar + 5
	if len(g.standsNow(far)) != 0 {
		t.Error("gear is drawn far away")
	}
	g.at.realm = proto.Grounds
	if len(g.standsNow(eye)) != 0 {
		t.Error("the land's stands are drawn in the training grounds")
	}
	g.at.realm = proto.Land
	g.valley.TakeFitting(at.Home[0], at.Home[1], at.Home[2], at.Fitting)
	if len(g.standsNow(eye)) != 0 {
		t.Error("gear hangs in the air where its stand was")
	}
	g.hear([]proto.Event{proto.Stand{Who: 2, At: at, Weapon: progress.NoWeapon}})
	if len(g.stands.seen) != 0 {
		t.Error("a bare stand is kept")
	}
}

// What is drawn, and what is on the graphics card, has a bound: however many
// stands and looks there are and however far the keeper walks.
func TestStandModelsAreBoundedAndFreed(t *testing.T) {
	g := fighter()
	for i := range 40 {
		at := putStand(t, g, i%10-5, i/10+2)
		g.learnStand(tierStand(2, at, loot.MeadowCopper))
	}
	now := g.standsNow(g.eye)
	if len(now) != standsDrawn {
		t.Fatalf("%d stands are drawn", len(now))
	}
	for i := range now[1:] {
		if now[i].far > now[i+1].far {
			t.Fatal("not the nearest first")
		}
	}
	live := 0
	m := standMade{build: func(standWears) *figure.Stand { live++; return &figure.Stand{} }, drop: func(*figure.Stand) { live-- }}
	m.tend(now, 0, 5)
	if live != 1 {
		t.Errorf("%d models for one look", live)
	}
	var many []standDrawn
	for i := range 3 * standModels {
		many = append(many, standDrawn{of: standWears{look: figure.Look{Helm: string(rune('a' + i))}}})
	}
	if m.tend(many[:standsDrawn], 1, 1); live != 2 {
		t.Errorf("%d models made in one frame", live-1)
	}
	for i := range many {
		if m.tend(many[i:i+1], 2+float64(i)/100, 1); live > standModels || live != len(m.made) {
			t.Fatalf("%d models live, %d known", live, len(m.made))
		}
	}
	if m.tend(nil, 100, 1); live != 0 {
		t.Errorf("%d models stay with no stand near", live)
	}
	m.tend(many[:1], 101, 1)
	if m.unload(); live != 0 {
		t.Error("unload leaves a model")
	}
}

// Every weapon type is seen on a stand, a tier's sword as the tier's.
func TestEveryWeaponShowsOnAStand(t *testing.T) {
	withShapes(t)
	for _, f := range progress.AllBuilt() {
		var seen [loot.Slots]gear.Shown
		seen[loot.MainHand].Tier = loot.CragCrystal
		l := standLookOf(seen, f)
		if (f == progress.SwordShield) != (l.look.MainHand == loot.CragCrystal.ID()) || (l.look.MainHand != "") == (l.weapon == f) {
			t.Errorf("%s: %+v", f.ID(), l)
		}
		s := buildStand(l)
		if s == nil {
			t.Fatalf("%s cannot be made", f.ID())
		}
		lo, hi := s.Box()
		if math.Abs(lo[1]) > 1e-6 || hi[1] < 0.3 || hi[1] > 2*standRadius+1 {
			t.Errorf("%s stands from %.3f to %.3f", f.ID(), lo[1], hi[1])
		}
	}
	for slot, want := range map[loot.Slot]bool{loot.Helm: true, loot.Cape: true, loot.Ring: false, loot.Amulet: false} {
		if got := showsOnStand(gear.Piece{Slot: slot, Tier: loot.MeadowCopper}); got != want {
			t.Errorf("a %s shows: %v", slot.ID(), got)
		}
	}
	if showsOnStand(gear.Piece{Slot: loot.Helm}) || !showsOnStand(gear.Piece{Slot: loot.MainHand, Type: progress.Bow}) {
		t.Error("a Spring hood has no look of its own, and a Spring bow has")
	}
}

func TestFOpensTheKeepersOwnStand(t *testing.T) {
	g := fighter()
	if _, ok := g.standHere(); ok || g.promptWord() == "Armour stand" {
		t.Fatal("a stand where there is none")
	}
	putStand(t, g, 4, 0)
	if _, ok := g.standHere(); ok {
		t.Fatal("a stand out of reach")
	}
	at := putStand(t, g, 1, 0)
	if g.promptWord() != "Armour stand" || promptKey(g.promptWord()) != "F" {
		t.Fatalf("the prompt says %q", g.promptWord())
	}
	g.pressUseKey(true)
	if !g.hudPress {
		t.Error("the click held before F can press a button of the stand")
	}
	if !g.stands.pane.open || g.stands.pane.at != at || !g.inMenu() || !drawsGameUI("x.png", false, g) {
		t.Fatal("F did not open the stand")
	}
	if g.pressRPG(rpgInventory); g.rpg.open != rpgNone { // I in the same frame as F
		t.Fatal("Inventory opened over the stand")
	}
	if g.escape(); g.stands.pane.open || g.menu.open {
		t.Fatal("Esc did not close it alone")
	}
	g.land = worldgen.New(1, 0)
	if _, ok := g.standHere(); ok {
		t.Error("another keeper's stand opens")
	}
}

func TestTheStandScreenShowsTheStandAndThePack(t *testing.T) {
	g := fighter()
	at := putStand(t, g, 1, 0)
	g.gear.last.Kit = demoStandKit(at)
	g.openStand(at)
	v, ids := g.standView()
	kit := g.kit()
	if v.Worn[loot.Chest] == nil || v.Worn[loot.Helm] != nil || len(v.Pack) != len(kit.Pack()) {
		t.Fatalf("%d on it, %d in the pack", standPieces(kit.StandAt(at)), len(v.Pack))
	}
	for _, p := range v.Pack {
		if id := ids[p.ID]; kit.IsWorn(id) || kit.OnStand(id) {
			t.Errorf("%s is in the pack and in use", p.name())
		}
	}
	for _, p := range kit.Pieces {
		c := standCard(p, kit.OnStand(p.ID))
		for _, r := range c.rows {
			if r.by != 0 {
				t.Errorf("%s: a stand changes %s by %d", c.name, r.name, r.by)
			}
		}
	}
	l := new(told)
	g.link = l
	g.dressStand(proto.StandClear, 0)
	if len(l.asked) != 1 || l.asked[0] != (proto.StandAct{Do: proto.StandClear, At: at}) {
		t.Errorf("asked %+v", l.asked)
	}
}

// The one call for the keeper's own pane, by the pane's own button.
func TestAPieceGoesToTheNearestStandWithRoom(t *testing.T) {
	g := fighter()
	l := new(told)
	g.link = l
	g.gear.last.Kit = demoStandKit(gear.Place{})
	g.gear.last.Kit.Stands = nil
	helm, chest := uint32(0), uint32(0)
	for _, p := range g.kit().Pack() {
		if p.Slot == loot.Helm {
			helm = p.ID
		} else if p.Slot == loot.Chest {
			chest = p.ID
		}
	}
	g.toStand(helm)
	if len(l.asked) != 0 || g.gear.said == "" {
		t.Fatalf("with no stand: asked %v, said %q", l.asked, g.gear.said)
	}
	far, near := putStand(t, g, 6, 0), putStand(t, g, 2, 0)
	g.toStand(helm)
	kit, err := g.kit().Show(near, helm)
	if err != nil || len(l.asked) != 1 || l.asked[0] != (proto.StandAct{Do: proto.StandShow, At: near, Piece: helm}) {
		t.Fatalf("%v, asked %+v", err, l.asked)
	}
	g.gear.last.Kit = kit
	other := uint32(0)
	for _, p := range kit.Pack() {
		if p.Slot == loot.Helm {
			other = p.ID
		}
	}
	g.kitLoot().Stand(fmt.Sprint(other)) // the near stand has a helm
	g.toStand(chest)                     // and no chest
	if len(l.asked) != 3 || l.asked[1].(proto.StandAct).At != far || l.asked[2].(proto.StandAct).At != near {
		t.Errorf("asked %+v", l.asked)
	}
	g.kitLoot().Stand(fmt.Sprint(kit.Worn[loot.MainHand]))
	if len(l.asked) != 3 || g.gear.said != "Take it off first. Then you can show it." {
		t.Errorf("a worn piece: asked %+v, said %q", l.asked[3:], g.gear.said)
	}
}

// With gear on the most stands there may be, a bare stand near by does not hide
// a dressed one that has room; with no room there the server says why.
func TestABareStandTooManyIsPassedOver(t *testing.T) {
	g := fighter()
	l := new(told)
	g.link = l
	kit := gear.Start(gear.Built(), progress.Bow)
	bare := putStand(t, g, 1, 0)
	var first gear.Place
	for i := range gear.MaxStands {
		at := putStand(t, g, i%10-5, i/10+3)
		var err error
		if kit, err = kit.Show(at, owned(t, &kit, loot.Chest, loot.BogHide, loot.Rare, progress.NoWeapon)); err != nil {
			t.Fatal(err)
		}
		if i == 5 {
			first = at // straight behind the keeper: the nearest of them
		}
	}
	helm := owned(t, &kit, loot.Helm, loot.BogHide, loot.Rare, progress.NoWeapon)
	chest := owned(t, &kit, loot.Chest, loot.BogHide, loot.Rare, progress.NoWeapon)
	g.gear.last.Kit = kit
	g.toStand(helm)
	g.toStand(chest)
	if len(l.asked) != 2 || l.asked[0].(proto.StandAct).At != first || l.asked[1].(proto.StandAct).At != bare {
		t.Errorf("asked %+v, want the stands at %v and %v", l.asked, first, bare)
	}
}

func TestTheStandDemoFlag(t *testing.T) {
	defer parseStandDemo("", "")
	for _, c := range []struct {
		flag, join string
		ok         bool
	}{{"", "a.example", true}, {"row", "", true}, {"hall", "", true}, {"screen", "", true}, {"rows", "", false}, {"hall", "a.example", false}} {
		if err := parseStandDemo(c.flag, c.join); (err == nil) != c.ok || !c.ok && standAsked != "" {
			t.Errorf("-stand-demo %q: %v, %q", c.flag, err, standAsked)
		}
	}
	for i := range demoStands {
		if e := demoStand(gear.Place{}, i); standLookOf(e.Gear, e.Weapon).bare() {
			t.Errorf("stand %d is bare", i)
		}
	}
}

func BenchmarkStandGear(b *testing.B) {
	was, had := models, starters
	models, starters = figure.Shapes(), figure.StarterItems(false)
	defer func() { models, starters = was, had }()
	e := demoStand(gear.Place{}, 0)
	for b.Loop() {
		buildStand(standLookOf(e.Gear, e.Weapon))
	}
}
