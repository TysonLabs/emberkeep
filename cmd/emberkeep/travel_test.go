package main

import (
	"math"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// joined gives a game on a real server inside the program, with its own
// copy of the world made from what the server sent.
func joined(t *testing.T) (*game, *server.Server, proto.Welcome) {
	t.Helper()
	return joinedTo(t, server.Config{Seed: 3, Capacity: 1, Armed: true})
}

// joinedOld is joined in a world from before the Home layout (#549), which has
// the giant Keep.
func joinedOld(t *testing.T) (*game, *server.Server, proto.Welcome) {
	t.Helper()
	return joinedTo(t, server.Config{Seed: 3, Capacity: 1, Armed: true, OldLayout: true})
}

func joinedTo(t *testing.T, c server.Config) (*game, *server.Server, proto.Welcome) {
	t.Helper()
	s, err := server.New(c)
	if err != nil {
		t.Fatal(err)
	}
	link, err := client.Local(s, proto.Hello{Version: proto.Version, Name: "Ann", Key: localKey})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(link.Close)
	g := &game{valley: new(world.World), land: s.Land(), link: link}
	var welcome proto.Welcome
	for _, e := range link.Events() {
		switch e := e.(type) {
		case proto.Welcome:
			welcome = e
		case proto.Chunk:
			if err := g.valley.LoadChunk(e.At[0], e.At[1], e.At[2], e.Data); err != nil {
				t.Fatal(err)
			}
		case proto.Bar:
			g.learnBar(e) // the bar the server keeps (#311)
		case proto.KeepChests:
			g.learnKeepChests(e) // #451
		case proto.KeepLedger:
			g.learnKeepLedger(e)
		}
	}
	old := me
	me = welcome.You
	t.Cleanup(func() { me = old })
	g.player.Pos = welcome.At
	g.eye = [3]float64{welcome.At[0], welcome.At[1] + physics.EyeHeight, welcome.At[2]}
	g.fight.Hold(combat.SwordAndShield)
	return g, s, welcome
}

// comeIn lets the frames pass in which a world that has come is drawn and
// the player comes into it (#545): until then the game says nothing.
func comeIn(t *testing.T, g *game) {
	t.Helper()
	for range wholeFrames {
		if g.coming.pass(1.0/60, true, true) {
			g.comesIn()
			return
		}
	}
	t.Fatal("the player does not come into a world that is ready")
}

func TestToTheTrainingGroundsAndHome(t *testing.T) {
	g, s, welcome := joined(t)

	// Away from the hearth the Guide opens, at her land, and goes anywhere;
	// only the prompt is beside the hearth.
	g.player.Pos[0] += 40
	if g.atHearth() || g.mayTravel() {
		t.Fatal("the prompt shows 40 blocks from the hearth")
	}
	g.toggleGuide()
	if !g.at.menu || g.guide.entry != guideLand {
		t.Errorf("the Guide is open: %v, at %d", g.at.menu, g.guide.entry)
	}
	if _, to, why := g.goTo(guideGrounds); to != proto.Grounds || why != "" {
		t.Errorf("away from the hearth the grounds are %d, %q", to, why)
	}
	if _, to, _ := g.goTo(guideLand); to >= 0 {
		t.Error("on her land there is a way home")
	}
	g.toggleGuide()
	// Where a player first stands is beside the hearth.
	g.player.Pos = welcome.At
	if !g.atHearth() {
		t.Fatal("where a player first stands is not beside their hearth")
	}
	if _, to, why := g.goTo(guideWorkshop); to != proto.Workshop || why != "" {
		t.Errorf("beside the hearth the workshop is %d, %q", to, why)
	}
	g.fight.Aim(1)
	g.toggleGuide()
	if _, aimed := g.fight.Aimed(); !g.at.menu || aimed != 0 || g.wantsMouse(true, false) {
		t.Fatalf("the menu is open: %v, with a skill aimed: %d, and the mouse turning the view: %v", g.at.menu, aimed, g.wantsMouse(true, false))
	}
	g.toggleGuide()
	if g.at.menu || !g.changingMode {
		t.Error("the menu did not close, or the click that closed it can be a blow")
	}

	// She goes. Until the server answers she is between worlds.
	g.travel(proto.Grounds)
	if !g.busy() || g.at.menu {
		t.Fatal("after asking she is not on the way")
	}
	g.travel(proto.Land) // asked twice: nothing more
	remesh := g.hear(g.link.Events())
	if g.busy() || g.at.realm != proto.Grounds || !g.at.cleared || !g.at.arrived || len(remesh) != 0 {
		t.Fatalf("in the grounds: %+v, with %d chunks to draw again", g.at, len(remesh))
	}
	if !g.valley.Same(s.Grounds()) {
		t.Error("her copy of the world is not the training grounds")
	}
	if g.player.Pos != server.GroundsStart || g.turned != server.GroundsStartYaw || g.mode != fighting {
		t.Errorf("she stands at %v facing %v in mode %v", g.player.Pos, g.turned, g.mode)
	}
	var dummy *seen
	for _, th := range g.things {
		dummy = th
	}
	if len(g.things) != 1 || dummy.kind != proto.Dummy {
		t.Fatalf("she sees %d things", len(g.things))
	}
	// There is nothing to build on, no land that is closed, and no build mode.
	if g.may(int(g.player.Pos[0]), int(g.player.Pos[1])-1, int(g.player.Pos[2])) || !g.open(3, 3) || g.ownLand() || g.atHearth() {
		t.Error("the rules of the land hold in the grounds")
	}
	g.changeMode()
	if g.mode != fighting {
		t.Error("she is in build mode in the grounds")
	}

	comeIn(t, g)

	// She walks up to the target and swings.
	g.player.Pos = [3]float64{dummy.pos[0], dummy.pos[1], dummy.pos[2] - 2.5}
	g.turned = math.Pi / 2
	g.report(1)
	g.changingMode = false
	if !g.attack() {
		t.Fatal("the swing did not start")
	}
	for end := time.Now().Add(5 * time.Second); dummy.health == dummy.most; {
		if time.Now().After(end) {
			t.Fatal("the swing did not land in 5 s")
		}
		time.Sleep(10 * time.Millisecond)
		g.hear(g.link.Events())
	}
	if dummy.health != dummy.most-combat.SwordAndShield.Basic.Harm {
		t.Errorf("the target has %d health", dummy.health)
	}

	// Home: T opens the way anywhere in the grounds.
	if !g.mayTravel() {
		t.Fatal("there is no way home")
	}
	g.at.cleared, g.at.arrived = false, false
	g.travel(proto.Land)
	g.hear(g.link.Events())
	if g.at.realm != proto.Land || !g.at.arrived || !g.valley.Same(s.World()) || len(g.things) != 0 {
		t.Fatalf("home: %+v; her copy is the land: %v; she sees %d things", g.at, g.valley.Same(s.World()), len(g.things))
	}
	if g.player.Pos != welcome.At {
		t.Errorf("she came home to %v, not %v", g.player.Pos, welcome.At)
	}
}

func TestAWorldThatComesInPieces(t *testing.T) {
	g := fighter()
	chunk := g.valley.StoredChunks()[0]
	data := g.valley.AppendChunk(nil, chunk[0], chunk[1], chunk[2])
	at := [3]float64{10, 20, 30}

	// What is no Entered changes nothing.
	before := g.at
	for name, e := range map[string]proto.Entered{
		"a world there is none of": {World: 9, At: at},
		"no place":                 {World: proto.Grounds, At: [3]float64{math.NaN(), 0, 0}},
		"fewer chunks than none":   {World: proto.Grounds, At: at, Chunks: -1},
		"more chunks than a world": {World: proto.Grounds, At: at, Chunks: maxArriving + 1},
	} {
		g.hear([]proto.Event{e})
		if g.at != before || g.valley.Chunks() == 0 {
			t.Errorf("%s was taken as a new world", name)
		}
	}

	g.hear([]proto.Event{
		proto.Player{Who: 2, Name: "Bob", Pos: at},
		proto.Entered{World: proto.Grounds, At: at, Yaw: 1, Chunks: 2},
		proto.Chunk{At: chunk, Data: data},
	})
	if g.at.arriving != 1 || g.at.arrived || !g.at.cleared || !g.busy() || len(g.others) != 0 {
		t.Fatalf("with one chunk of two: %+v, and %d others", g.at, len(g.others))
	}
	// Between worlds nothing is said to the server.
	link := &said{}
	g.link = link
	g.player.Pos[0]++
	g.report(1)
	g.travel(proto.Land)
	if len(link.asked) != 0 {
		t.Errorf("between worlds the server was told %+v", link.asked)
	}
	// A chunk that is none still counts: the server said how many come.
	remesh := g.hear([]proto.Event{proto.Chunk{At: [3]int{-5, 0, 0}, Data: data}})
	if g.busy() || !g.at.arrived || len(remesh) != 0 || g.valley.Chunks() != 1 {
		t.Errorf("with both: %+v, %d to draw again, %d chunks", g.at, len(remesh), g.valley.Chunks())
	}
	// After that a chunk is a change to the world, as always.
	if remesh = g.hear([]proto.Event{proto.Chunk{At: [3]int{chunk[0] + 1, chunk[1], chunk[2]}, Data: data}}); len(remesh) != 1 {
		t.Errorf("a chunk after the world had come: %d to draw again", len(remesh))
	}
}

func TestAServerThatDoesNotAnswerKeepsTheGameBetweenWorlds(t *testing.T) {
	g := fighter()
	link := &said{}
	g.link = link
	g.travel(proto.Grounds)
	g.wait(askWait / 2)
	if !g.busy() {
		t.Fatal("she gave up at once")
	}
	g.wait(askWait)
	if !g.busy() || g.said == "" || !g.at.warned || g.at.realm != proto.Land {
		t.Errorf("after the wait: %+v, told %q", g.at, g.said)
	}
	// The server may already have moved her and only its answer is late.
	// Resuming reports or another travel would be taken in the new world.
	before := len(link.asked)
	g.player.Pos[0]++
	g.report(1)
	g.travel(proto.Land)
	if len(link.asked) != before {
		t.Errorf("while the answer was late the game sent %+v", link.asked[before:])
	}
}

func TestToTheWorkshopAndHome(t *testing.T) {
	g, s, welcome := joined(t)
	g.mode = fighting
	g.travel(proto.Workshop)
	g.hear(g.link.Events())
	if g.busy() || g.at.realm != proto.Workshop || !g.at.arrived {
		t.Fatalf("in the workshop: %+v", g.at)
	}
	if !g.valley.Same(s.Workshop(me)) {
		t.Error("her copy of the world is not her workshop")
	}
	// It is for building, from the air.
	if g.mode != building || !g.flying {
		t.Errorf("she arrives in mode %v, flying %v", g.mode, g.flying)
	}
	g.changeMode()
	if g.mode != building || g.said == "" {
		t.Error("she went to fighting mode in the workshop")
	}
	// The room to build may be changed; its floor and the outside may not.
	if !g.may(workshop.Min, workshop.Floor, workshop.Min) || g.may(workshop.Min, workshop.Floor-1, workshop.Min) ||
		g.may(workshop.Min-1, workshop.Floor, workshop.Min) {
		t.Error("the workshop's rules are not the room to build")
	}
	if !g.mayTravel() || g.promptWord() != "Guide" {
		t.Errorf("the prompt says %q", g.promptWord())
	}
	g.toggleGuide()
	if g.guide.entry != guideWorkshop {
		t.Errorf("in the workshop the Guide opens at %d", g.guide.entry)
	}
	if label, to, why := g.goTo(guideLand); to != proto.Land || why != "" || label != "Go home" {
		t.Errorf("there is no way home: %q %d %q", label, to, why)
	}
	if label, to, why := g.goTo(guideGrounds); to != proto.Grounds || why != "" || label != "Go to the training grounds" {
		t.Errorf("from the workshop the grounds are %q %d %q", label, to, why)
	}
	if _, to, _ := g.goTo(guideWorkshop); to != proto.Land {
		t.Error("the workshop's page has no way home")
	}
	g.closeMenu()
	g.travel(proto.Land)
	g.hear(g.link.Events())
	if g.at.realm != proto.Land || !g.valley.Same(s.World()) || g.player.Pos != welcome.At {
		t.Fatalf("home: %+v at %v", g.at, g.player.Pos)
	}
}

func TestABlueprintFromTheWorkshopIsStampedAtHome(t *testing.T) {
	g, s, welcome := joined(t)
	if barSlotsConst != barSlots || len(build.Palette) < barSlots {
		t.Fatal("the bar's slots differ in number, or there are fewer built-in blocks than slots")
	}
	if g.bar != proto.DefaultBar() {
		t.Fatalf("on joining the bar is %+v, want the 8 blocks", g.bar)
	}
	g.travel(proto.Workshop)
	g.hear(g.link.Events())
	// Build a 2 by 2 by 2 cube of brick in the workshop.
	cell := [3]int{workshop.Min + 4, workshop.Floor, workshop.Min + 4}
	g.tell(proto.Place{Cell: cell, Size: 2, Block: world.Brick})
	g.hear(g.link.Events())
	g.saveBlueprint(3, "Cube")
	g.hear(g.link.Events())
	if shape := g.blueprints[3]; shape == nil || shape.Blocks != 8 || shape.Block != world.Brick || g.blueprintNames[3] != "Cube" {
		t.Fatalf("the game knows blueprint 4 as %+v", g.blueprints[3])
	}

	// She builds over it, then loads the blueprint back to change it: the
	// first click over a build only asks.
	g.tell(proto.Break{Cell: cell, Size: 2})
	other := [3]int{workshop.Min + 20, workshop.Floor, workshop.Min + 20}
	g.tell(proto.Place{Cell: other, Size: 2, Block: world.Planks})
	g.hear(g.link.Events())
	g.at.menu = true
	g.pickBlueprint(3)
	if g.shop.name.Text != "Cube" {
		t.Errorf("the menu offers the name %q", g.shop.name.Text)
	}
	g.loadBlueprint(3, false)
	if g.hear(g.link.Events()); g.valley.At(other[0], other[1], other[2]) != world.Planks || g.shop.ask != askLoad {
		t.Fatal("the first click replaced her build")
	}
	g.loadBlueprint(3, false)
	g.hear(g.link.Events())
	if g.valley.At(cell[0], cell[1], cell[2]) != world.Brick || g.valley.At(other[0], other[1], other[2]) != world.Air {
		t.Fatal("loading did not put the blueprint back in the workshop")
	}
	if g.at.menu {
		t.Error("the menu stayed open after loading")
	}

	g.travel(proto.Land)
	g.hear(g.link.Events())
	// She puts the blueprint on her bar and chooses it: the server keeps
	// the bar as asked, and tells nothing back.
	bar := g.bar
	bar[4] = proto.BarSlot{Kind: proto.BarBlueprint, Index: 3}
	g.setBar(bar)
	g.pickBar(4)
	g.hear(g.link.Events())
	if !g.planning() || g.chosenPlan != 3 || g.bar != bar {
		t.Fatalf("the bar is %+v, planning %v, blueprint %d", g.bar, g.planning(), g.chosenPlan)
	}
	// Aim at the ground of her own land, away from the hearth, and stand
	// near it.
	cx, cz := g.land.Grid().Centre(g.land.Layout.Place(me))
	at := [3]int{int(cx) + 40, int(welcome.At[1]) + 20, int(cz) + 40}
	for g.valley.At(at[0], at[1]-1, at[2]) == world.Air {
		at[1]--
	}
	for g.valley.At(at[0], at[1], at[2]) != world.Air {
		at[1]++
	}
	g.player.Pos = [3]float64{float64(at[0]) + 4, float64(at[1]), float64(at[2]) + 0.5}
	g.eye = [3]float64{g.player.Pos[0], g.player.Pos[1] + physics.EyeHeight, g.player.Pos[2]}
	if !g.may(at[0], at[1], at[2]) {
		t.Fatal("the test aims at land that is not hers")
	}
	g.target = target{hit: [3]int{at[0], at[1] - 1, at[2]}, before: at, ok: true}
	if e := g.stamp(); e.Changed != 8 {
		t.Fatalf("the stamp placed %d", e.Changed)
	}
	g.hear(g.link.Events())
	if !g.valley.Same(s.World()) || s.World().At(at[0], at[1]+1, at[2]) != world.Brick {
		t.Error("the land does not hold the copy, or her copy differs from the server's")
	}
	// Deleting the blueprint empties its bar slot: the server says so.
	g.shop.ask = askDelete
	g.deleteBlueprint(3)
	g.hear(g.link.Events())
	if g.bar[4] != (proto.BarSlot{}) || g.planning() {
		t.Errorf("after the delete the slot holds %+v", g.bar[4])
	}
	if e := g.stamp(); e.Changed != 0 {
		t.Error("an emptied slot placed something")
	}
}

func TestTheGuideGoesFromAnywhere(t *testing.T) {
	g, s, _ := joined(t)
	g.player.Pos[0] += 40
	far := g.player.Pos
	for _, to := range []int{proto.Grounds, proto.Workshop, proto.Grounds} {
		g.toggleGuide()
		entry := guideGrounds
		if to == proto.Workshop {
			entry = guideWorkshop
		}
		_, go2, why := g.goTo(entry)
		if go2 != to || why != "" {
			t.Fatalf("from %d the way to %d is %d, %q", g.at.realm, to, go2, why)
		}
		g.travel(go2)
		g.hear(g.link.Events())
		if g.at.realm != to || g.at.menu {
			t.Fatalf("she is in %d, the Guide open: %v", g.at.realm, g.at.menu)
		}
	}
	g.travel(proto.Land)
	g.hear(g.link.Events())
	if g.at.realm != proto.Land || g.player.Pos != far || !g.valley.Same(s.World()) {
		t.Fatalf("home she stands at %v, she left at %v", g.player.Pos, far)
	}
}

func TestAHalfBlockBrushBuildsTheSameAsTheServer(t *testing.T) {
	g, s, _ := joined(t)
	g.travel(proto.Workshop)
	g.hear(g.link.Events())
	cell := [3]int{int(workshop.Start[0]), workshop.Floor, workshop.Min + 1}
	g.brush = build.Tiny / 2
	piece := build.Piece{Cell: [3]int{cell[0], cell[1] - 1, cell[2]}, Sub: [3]int{4, 4, 4}}
	ahead := piece.Step([3]int{0, 1, 0}, g.brush)
	g.target = target{tiny: true, ok: true, piece: piece, ahead: ahead, hit: piece.Cell, before: ahead.Cell}
	if e := g.pieceEdit(buildPlace); e.Changed != 64 {
		t.Fatalf("the 1/2 brush placed %d pieces", e.Changed)
	}
	g.hear(g.link.Events())
	if p := g.valley.PartAt(cell[0], cell[1], cell[2]); p == nil || p.Left() != 64 || !p.Has(4, 0, 4) {
		t.Fatal("the cube is not at the bottom of the block above the floor")
	}
	if !g.valley.Same(s.Workshop(me)) {
		t.Fatal("the game's workshop differs from the server's")
	}
	g.target.piece = ahead
	if e := g.pieceEdit(buildBreak); e.Changed != 64 {
		t.Fatalf("the 1/2 brush broke %d pieces", e.Changed)
	}
	g.hear(g.link.Events())
	if !g.valley.Same(s.Workshop(me)) {
		t.Fatal("after the break the workshops differ")
	}
}
