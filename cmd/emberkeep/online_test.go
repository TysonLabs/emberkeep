package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/wire"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func TestArenaOnlySkipsRoomsWithAStartingDungeon(t *testing.T) {
	oldArena, oldDungeon := startInArena, startInDungeon
	t.Cleanup(func() { startInArena, startInDungeon = oldArena, oldDungeon })

	startInArena, startInDungeon = true, ""
	if got := localServerConfig(7); got.SkipTo != 0 {
		t.Fatalf("-arena without -dungeon skips to room %d", got.SkipTo)
	}
	startInDungeon = "root_cellar"
	if got := localServerConfig(7); got.SkipTo != dungeon.MaxRooms {
		t.Fatalf("-arena with -dungeon skips to room %d", got.SkipTo)
	}
}

func TestBlueprintEventEmptiesTheSlot(t *testing.T) {
	w := new(world.World)
	w.Set(1, 1, 1, world.Brick)
	g := new(game)
	g.learnBlueprint(proto.Blueprint{Slot: 3, Data: w.AppendChunk(nil, 0, 0, 0)})
	if g.blueprints[3] == nil {
		t.Fatal("a filled blueprint event left the slot empty")
	}
	g.learnBlueprint(proto.Blueprint{Slot: 3})
	if g.blueprints[3] != nil {
		t.Fatal("an empty blueprint event left the old blueprint in the slot")
	}
}

func TestSavingBlueprintHidesTheOldShapeUntilTheAnswer(t *testing.T) {
	w := new(world.World)
	w.Set(1, 1, 1, world.Brick)
	link := new(said)
	room := workshop.Build()
	room.Set(workshop.Min, workshop.Floor, workshop.Min, world.Planks)
	g := &game{valley: room, link: link}
	g.learnBlueprint(proto.Blueprint{Slot: 3, Data: w.AppendChunk(nil, 0, 0, 0)})
	g.saveBlueprint(3, " New  stairs ") // over a filled slot: it asks first
	if len(link.asked) != 0 || g.blueprints[3] == nil || g.shop.ask != askReplace {
		t.Fatal("saving over a filled slot did not ask first")
	}
	g.saveBlueprint(3, " New  stairs ")
	if g.blueprints[3] != nil {
		t.Fatal("the old blueprint remained usable while its replacement was pending")
	}
	if len(link.asked) != 1 || link.asked[0] != (proto.SaveBlueprint{Slot: 3, Name: "New stairs"}) {
		t.Fatalf("saving asked %#v", link.asked)
	}
}

func TestLoadingABlueprintRemeshesTheWorkshopChunkNeighbours(t *testing.T) {
	w := workshop.Build()
	g := &game{valley: w, at: travel{realm: proto.Workshop}}
	loaded := workshop.Build()
	loaded.Set(workshop.Min, workshop.Floor, workshop.Min, world.Brick)

	again := g.hear([]proto.Event{
		proto.Chunk{At: workshop.Chunk, Data: loaded.AppendChunk(nil, workshop.Chunk[0], workshop.Chunk[1], workshop.Chunk[2])},
	})
	want := map[[3]int]bool{workshop.Chunk: true}
	for axis := range workshop.Chunk {
		for _, step := range [2]int{-1, 1} {
			n := workshop.Chunk
			n[axis] += step
			want[n] = true
		}
	}
	if len(again) != len(want) {
		t.Fatalf("loading named chunks %v to remesh, want the room and its neighbours", again)
	}
	for _, c := range again {
		delete(want, c)
	}
	if len(want) != 0 {
		t.Errorf("loading did not remesh neighbouring chunks %v", want)
	}
}

// said keeps what a game asks a server, for a test, and apart from that the
// entries of the Codex it says its keeper met (#483): a first block or a first
// weapon says so beside what is asked.
type said struct {
	asked []proto.Request
	met   []proto.CodexMet
}

func (s *said) Send(r proto.Request) {
	if m, ok := r.(proto.CodexMet); ok {
		s.met = append(s.met, m)
		return
	}
	s.asked = append(s.asked, r)
}

func (s *said) Events() []proto.Event { return nil }
func (s *said) Err() error            { return nil }
func (s *said) Close()                {}

// oneOf gives the first event of a kind among some.
func oneOf[T proto.Event](all []proto.Event) (e T, ok bool) {
	for _, a := range all {
		if e, ok = a.(T); ok {
			return e, true
		}
	}
	return e, false
}

func TestAGameOfItsOwnJoinsAServerInside(t *testing.T) {
	oldPlayers, oldJoin := startPlayers, joinAddr
	startPlayers, joinAddr = 2, ""
	defer func() { startPlayers, joinAddr = oldPlayers, oldJoin }()
	link, welcome, valley, rest, err := enter(5, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer link.Close()
	// The other events are the time of day (#400), the new player's
	// build bar (#311), their Season 1 progress (#322), their starting
	// gear (#323), their dungeon deeds (#324), their Keep secrets (#444),
	// the Keep's chests (a new world has none, #549) and their ledger of chests and bounties (#451),
	// their health and their party (#326), and then the quests: the
	// journal and who of the cast is where (#462).
	if welcome.You != 1 || welcome.Seed != 5 || welcome.Players != 2 || len(rest) < 11 {
		t.Fatalf("the welcome is %+v, with %d other events", welcome, len(rest))
	}
	if c, ok := rest[0].(proto.Clock); !ok || c.Length <= 0 {
		t.Errorf("the first other event is %#v, want the time of day", rest[0])
	}
	rest = rest[1:]
	if bar, ok := rest[0].(proto.Bar); !ok || bar.Seq != 0 || bar.Slots != proto.DefaultBar() {
		t.Errorf("the first other event is %#v, want the default bar", rest[0])
	}
	if p, ok := rest[1].(proto.Progress); !ok || p.Character != progress.Newcomer() || p.XP != 0 {
		t.Errorf("the second other event is %#v, want a new keeper's progress", rest[1])
	}
	if g, ok := rest[2].(proto.Gear); !ok || !g.Kit.Equal(gear.StartBare(gear.Built())) {
		t.Errorf("the third other event is %#v, want the starting kit", rest[2])
	}
	if d, ok := rest[3].(proto.Deeds); !ok || len(d.Deeds.Cleared) != 0 {
		t.Errorf("the fourth other event is %#v, want no deeds", rest[3])
	}
	if f, ok := rest[4].(proto.Secrets); !ok || len(f.Finds.Keys) != 0 || len(f.Finds.Found) != 0 {
		t.Errorf("the fifth other event is %#v, want no secrets found", rest[4])
	}
	if c, ok := rest[5].(proto.KeepChests); !ok || len(c.Chests) != 0 {
		t.Errorf("the sixth other event is %#v, want no chests, for a new world has no giant Keep", rest[5])
	}
	if l, ok := rest[6].(proto.KeepLedger); !ok || len(l.Offers) != 3 {
		t.Errorf("the seventh other event is %#v, want the keeper's ledger", rest[6])
	}
	if v, ok := oneOf[proto.Vitals](rest); !ok || v.Health != v.Most || v.Most < 100 {
		t.Errorf("their health is %#v, want whole health", v)
	}
	if p, ok := oneOf[proto.Party](rest); !ok || len(p.Members) != 1 || p.Members[0].Who != 1 || len(p.Keepers) != 0 {
		t.Errorf("their party is %#v, want a party of one", p)
	}
	if _, ok := oneOf[proto.Journal](rest); !ok {
		t.Error("no journal came")
	}
	// The copy of the world is the land of that seed, whole.
	if !valley.Same(worldgen.Fresh(5, 2).Generate()) || welcome.Chunks != len(valley.StoredChunks()) {
		t.Error("the world that came is not the land of the seed")
	}
	// What the game builds in its copy, the server builds too, and has
	// nothing to put right.
	l, err := worldgen.Make(welcome.Seed, welcome.Players, hexgrid.Layout(welcome.Layout), welcome.KeepStage, welcome.Zones)
	if err != nil || l != worldgen.Fresh(5, 2) {
		t.Fatalf("the welcome's land is %+v, %v", l, err)
	}
	g := newGame(l, valley, welcome.At[0], welcome.At[2])
	g.link = link
	x, z := l.Grid().Centre(l.Layout.Place(1))
	// A cell on her own land whose block above is inside one chunk, not on
	// a chunk's border, so that putting it right sends that chunk alone.
	inside := func(v int) bool { return v%world.ChunkSize != 0 && v%world.ChunkSize != world.ChunkSize-1 }
	var cell [3]int
	for d := 40; ; d++ {
		cell = [3]int{int(x) + 40, l.Ground(int(x)+40, int(z)+d), int(z) + d}
		if inside(cell[0]) && inside(cell[1]+1) && inside(cell[2]) {
			break
		}
	}
	g.target, g.brush = aimDown(cell), build.Tiny
	g.player.Pos = [3]float64{float64(cell[0]) - 2, float64(cell[1]), float64(cell[2])}
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	if e := g.edit(buildPlace); e.Changed != 1 { // and asks the server
		t.Fatalf("placing on her own land changed %d", e.Changed)
	}
	if again := g.hear(link.Events()); again != nil {
		t.Errorf("the server's chunk differed from the game's own: %v", again)
	}
	// A block the game has and the server refused is taken out again.
	off := [3]int{cell[0], cell[1] + 1, cell[2]}
	valley.Set(off[0], off[1], off[2], world.Brick)
	g.tell(proto.Place{Cell: off, Size: 1, Block: world.Water}) // not a block to build with
	// Its chunk is drawn again, and those a lantern near it lights.
	want := build.ChangedIn(valley, [][3]int{off}, false)
	if again := g.hear(link.Events()); !slices.Equal(again, want) || valley.At(off[0], off[1], off[2]) != world.Air {
		t.Errorf("the game's copy was not put right: %v, want %v", again, want)
	}
}

func TestTheShowcaseSendsTheSizeOfItsPieces(t *testing.T) {
	oldJoin, oldBrush, oldChips := joinAddr, demoBrush, chipDemo
	joinAddr, demoBrush, chipDemo = "server", 1, false
	t.Cleanup(func() { joinAddr, demoBrush, chipDemo = oldJoin, oldBrush, oldChips })

	link := new(said)
	g := &game{valley: new(world.World), link: link}
	// Keep the showcase outside the world so no meshes need graphics in this
	// test. It still sends every request to a network server.
	g.player.Pos = [3]float64{-100, 10, -100}
	g.showcase(new(scene))

	pieces := 0
	for _, asked := range link.asked {
		if r, ok := asked.(proto.PlacePiece); ok {
			pieces++
			if r.Size != 1 {
				t.Fatalf("the showcase sent a piece with size %d", r.Size)
			}
		}
	}
	if pieces == 0 {
		t.Fatal("the showcase sent no pieces")
	}
}

func TestWhatTheServerSays(t *testing.T) {
	l := worldgen.New(1, 2)
	w := l.Generate()
	x, z := l.Grid().Centre(hexgrid.Old.Place(1))
	g := newGame(l, w, x, z)
	old := me
	me = 1
	defer func() { me = old }()

	nan := math.NaN()
	g.hear([]proto.Event{
		proto.Player{Who: 2, Name: "Bob", Pos: [3]float64{x + 3, 40, z}, Yaw: 1},
		proto.Player{Who: 1, Name: "Me", Pos: [3]float64{x, 40, z}},    // this player: not another
		proto.Player{Who: 3, Name: "Nan", Pos: [3]float64{nan, 40, z}}, // nowhere
		proto.Player{Who: 4, Name: "Inf", Pos: [3]float64{x, 40, z}, Yaw: math.Inf(1)},
	})
	if len(g.others) != 1 || g.others[2].name != "Bob" || g.here() != "here: Bob" {
		t.Fatalf("the others are %+v", g.others)
	}
	// He is told of again: the same player, moved.
	g.hear([]proto.Event{proto.Player{Who: 2, Name: "Robert", Pos: [3]float64{x + 5, 40, z}, Yaw: 2}})
	if o := g.others[2]; len(g.others) != 1 || o.name != "Robert" || o.pos[0] != x+5 || o.shown[0] != x+3 {
		t.Errorf("after he moved: %+v", g.others[2])
	}
	// Nobody places a block into him.
	feet := [3]int{int(x) + 5, 40, int(z)}
	g.target, g.brush = aimDown(feet), build.Tiny
	g.player.Pos = [3]float64{x + 2, 40, z}
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	if len(g.bodies()) != 2 {
		t.Fatalf("%d bodies", len(g.bodies()))
	}
	if e := g.edit(buildPlace); e.Changed != 0 {
		t.Error("a block was placed into another player")
	}
	g.hear([]proto.Event{proto.Gone{Who: 2}, proto.Gone{Who: 9}})
	if len(g.others) != 0 || g.here() != "nobody else is here" {
		t.Errorf("after he left: %+v", g.others)
	}

	// A chunk that is as the game has it is not drawn again. One that
	// differs is loaded, and every chunk named with it is drawn again.
	c := [3]int{int(x) / world.ChunkSize, 1, int(z) / world.ChunkSize}
	same := w.AppendChunk(nil, c[0], c[1], c[2])
	if again := g.hear([]proto.Event{proto.Chunk{At: c, Data: same}}); again != nil {
		t.Errorf("a chunk that is the same is drawn again: %v", again)
	}
	other := new(world.World)
	other.LoadChunk(c[0], c[1], c[2], same)
	other.Set(c[0]*world.ChunkSize+1, c[1]*world.ChunkSize+1, c[2]*world.ChunkSize+1, world.Brick)
	differs := other.AppendChunk(nil, c[0], c[1], c[2])
	beside := [3]int{c[0] + 1, c[1], c[2]}
	again := g.hear([]proto.Event{
		proto.Chunk{At: beside, Data: w.AppendChunk(nil, beside[0], beside[1], beside[2])},
		proto.Chunk{At: c, Data: differs},
		proto.Chunk{At: [3]int{-1, 0, 0}, Data: differs},      // nowhere
		proto.Chunk{At: [3]int{1 << 40, 0, 0}, Data: differs}, // nowhere
		proto.Chunk{At: c, Data: []byte{9, 9, 9}},             // not a chunk
	})
	if len(again) != 2 || w.At(c[0]*world.ChunkSize+1, c[1]*world.ChunkSize+1, c[2]*world.ChunkSize+1) != world.Brick {
		t.Errorf("after a chunk that differs, drawn again: %v", again)
	}
}

func TestTheServerIsToldWhereThePlayerIs(t *testing.T) {
	l := worldgen.New(1, 1)
	x, z := l.Grid().Centre(hexgrid.Old.Place(1))
	g := newGame(l, l.Generate(), x, z)
	link := &said{}
	g.link = link
	g.report(1) // the first time: where they stand
	if len(link.asked) != 1 || link.asked[0].(proto.Moved).Pos != g.player.Pos {
		t.Fatalf("at the start the server was told %v", link.asked)
	}
	for i := 0; i < 100; i++ {
		g.report(0.01) // standing still for a second
	}
	if len(link.asked) != 1 {
		t.Fatalf("standing still, the server was told %d times", len(link.asked))
	}
	// Walking for a second: told about 20 times, not 100.
	for i := 0; i < 100; i++ {
		g.player.Pos[0] += 0.05
		g.report(0.01)
	}
	if n := len(link.asked) - 1; n < 15 || n > 21 {
		t.Errorf("walking for a second, the server was told %d times", n)
	}
	if last := link.asked[len(link.asked)-1].(proto.Moved); math.Abs(last.Pos[0]-g.player.Pos[0]) > 0.3 {
		t.Errorf("the server thinks the player is at %v, and they are at %v", last.Pos[0], g.player.Pos[0])
	}
	// Turning on the spot is told too.
	g.turned += 1
	g.report(1)
	if last := link.asked[len(link.asked)-1].(proto.Moved); last.Yaw != g.turned {
		t.Error("a turn was not told")
	}
	// A game with no server asks nothing and does not fall over.
	alone := newGame(l, g.valley, x, z)
	alone.tell(proto.Break{})
	alone.report(1)
}

func TestTheExitCodeTellsAServersFaultFromTheGames(t *testing.T) {
	refused := client.Refused{Reason: wire.Password}
	if got := exitCode(outside{refused}); got != client.ExitOutside {
		t.Errorf("a server that turned the game away: exit code %d", got)
	}
	if got := exitCode(fmt.Errorf("could not join: %w", outside{refused})); got != client.ExitOutside {
		t.Errorf("the same, wrapped: exit code %d", got)
	}
	if got := exitCode(errors.New("could not open a window")); got != 1 {
		t.Errorf("a game that cannot start: exit code %d", got)
	}
	// The player still reads the server's own words.
	if got := (outside{refused}).Error(); got != refused.Error() {
		t.Errorf("the error says %q", got)
	}
	var r client.Refused
	if !errors.As(error(outside{refused}), &r) || r.Reason != wire.Password {
		t.Error("the reason is lost")
	}
}
