package server

import (
	"bytes"
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// sceneServer gives a playtest server with one keeper.
func sceneServer(t *testing.T) (*Server, *player) {
	t.Helper()
	s, err := New(Config{Seed: 5, Capacity: 1, Playtest: true})
	if err != nil {
		t.Fatal(err)
	}
	who, err := s.Join(proto.Hello{Version: proto.Version, Name: "Ann", Key: [32]byte{1}})
	if err != nil {
		t.Fatal(err)
	}
	return s, s.at(who)
}

func sceneTroll(t *testing.T) playtest.Scene {
	t.Helper()
	scene, err := playtest.Find("crystal_troll")
	if err != nil {
		t.Fatal(err)
	}
	return scene.Clone()
}

// sceneOut gives the creatures out at a scene's site.
func sceneOut(t *testing.T, s *Server, scene playtest.Scene) (pk *pocket, out []*thing) {
	t.Helper()
	pk, err := s.sceneSite(*scene.Place)
	if err != nil {
		t.Fatal(err)
	}
	for range 40 {
		s.Tick(0.05)
	}
	for _, sl := range pk.slots {
		if sl.thing != nil {
			out = append(out, sl.thing)
		}
	}
	return pk, out
}

func TestSceneSetsUpAndStartsAgain(t *testing.T) {
	t.Parallel()
	s, p := sceneServer(t)
	troll := sceneTroll(t)
	scene := troll.AtLevel(4)
	scene = scene.WithWeapon("bow")
	seen := map[int]bool{}
	for round := range 2 {
		if err := s.ApplyScene(p.number, scene); err != nil {
			t.Fatal(err)
		}
		start := p.pos
		pk, out := sceneOut(t, s, scene)
		if len(out) == 0 || out[0].health != out[0].most {
			t.Fatalf("round %d: the troll is not out and whole: %d", round, len(out))
		}
		if d := pk.away(start); d < pk.zone.tune.ClearReach || d > pk.zone.tune.WakeReach {
			t.Errorf("round %d: the keeper starts %.1f from the site", round, d)
		}
		if p.char.Level != 4 || p.char.Hand.ID() != "bow" || p.health != p.most() {
			t.Errorf("round %d: level %d, %s in hand, health %v of %v", round, p.char.Level, p.char.Hand.ID(), p.health, p.most())
		}
		// The game of the keeper has the troll that is out, and no other.
		for _, e := range s.Events(p.number) {
			switch e := e.(type) {
			case proto.Thing:
				seen[e.ID] = e.Kind == out[0].kind
			case proto.Vanished:
				delete(seen, e.ID)
			}
		}
		for id, troll := range seen {
			if troll && id != out[0].id {
				t.Errorf("round %d: the game still shows the troll of the last round", round)
			}
		}
		// Spoil it all: the next round sets it back.
		out[0].health, p.health, p.char.Level = 1, 1, 1
		s.putAt(p, s.hearthside(p), 0)
	}
}

func TestSceneFromADungeonAndBack(t *testing.T) {
	t.Parallel()
	s, p := sceneServer(t)
	troll := sceneTroll(t)
	cellar := troll.Clone()
	cellar.Place = &playtest.Place{Dungeon: "root_cellar"}
	grounds := troll.Clone()
	grounds.Place = &playtest.Place{Spot: playtest.TrainingGrounds}
	for _, step := range []struct {
		scene playtest.Scene
		in    int
	}{{cellar, proto.Dungeon}, {cellar, proto.Dungeon}, {grounds, proto.Grounds}, {grounds, proto.Grounds}, {cellar, proto.Dungeon}, {troll, proto.Land}} {
		if err := s.ApplyScene(p.number, step.scene); err != nil {
			t.Fatal(err)
		}
		in := p.in
		if in >= dungeonBase {
			in = proto.Dungeon // a run's own number
		}
		if in != step.in {
			t.Fatalf("in world %d, want %d", p.in, step.in)
		}
		s.Tick(0.05)
	}
	if _, out := sceneOut(t, s, troll); len(out) == 0 {
		t.Error("no troll after the dungeon")
	}
}

// A scene past a build puts up a sample of it. The game hears of it, and what
// the tester changed on it stays when the scene starts again.
func TestSceneKeepsWhatWasBuiltOnASample(t *testing.T) {
	t.Parallel()
	s, p := sceneServer(t)
	s.Events(p.number)
	scene := sceneTroll(t)
	scene.Done = []string{"large_chair"}
	if err := s.ApplyScene(p.number, scene); err != nil {
		t.Fatal(err)
	}
	chunks := 0
	for _, e := range s.Events(p.number) {
		if _, ok := e.(proto.Chunk); ok {
			chunks++
		}
	}
	at := s.sampleChair(p.number)
	if chunks == 0 || !s.world.At(at[0], at[1]-1, at[2]).Solid() {
		t.Fatalf("no chair, or the game was not told of it: %d chunks", chunks)
	}
	s.world.Set(at[0], at[1], at[2], world.Brick)
	if err := s.ApplyScene(p.number, scene); err != nil {
		t.Fatal(err)
	}
	if s.world.At(at[0], at[1], at[2]) != world.Brick {
		t.Error("the scene took away what the tester built")
	}
}

func TestSceneOnlyInAPlaytestWorld(t *testing.T) {
	t.Parallel()
	s, p := sceneServer(t)
	if _, err := s.Snapshot().WriteTo(new(bytes.Buffer)); err == nil {
		t.Error("a playtest world was saved")
	}
	bad := sceneTroll(t)
	bad.Place.Nth = 99
	level := p.char.Level
	if err := s.ApplyScene(p.number, bad); err == nil || p.char.Level != level {
		t.Errorf("a site that is not there: %v, level %d", err, p.char.Level)
	}
	s.playtest = false
	if err := s.ApplyScene(p.number, sceneTroll(t)); !errors.Is(err, ErrNoPlaytest) {
		t.Errorf("a server for players took a scene: %v", err)
	}
}

func TestSceneHasOtherCreaturesAndNoHarm(t *testing.T) {
	t.Parallel()
	s, p := sceneServer(t)
	scene := sceneTroll(t)
	other := playtest.Creatures()[0]
	scene.Creatures = []playtest.Creature{{ID: other.ID, Level: 3, Count: 4}}
	scene.NoHarm = true
	if err := s.ApplyScene(p.number, scene); err != nil {
		t.Fatal(err)
	}
	if _, out := sceneOut(t, s, scene); len(out) != 4 {
		t.Errorf("%d of 4 creatures are out", len(out))
	}
	scene.Creatures, scene.NoCreatures = nil, true
	if err := s.ApplyScene(p.number, scene); err != nil {
		t.Fatal(err)
	}
	if _, out := sceneOut(t, s, scene); len(out) != 0 {
		t.Errorf("%d creatures in a scene with none", len(out))
	}
}

// The troll goes for a keeper who came as the game does it: in the scene
// before they join, and again with the scene started again.
func TestSceneCreaturesHurtTheKeeper(t *testing.T) {
	t.Parallel()
	s, p := sceneServer(t)
	scene := sceneTroll(t)
	scene = scene.AtLevel(4)
	if err := s.ApplyScene(p.number, scene); err != nil {
		t.Fatal(err)
	}
	s.Leave(p.number)
	if _, err := s.Join(proto.Hello{Version: proto.Version, Name: "Ann", Key: [32]byte{1}}); err != nil {
		t.Fatal(err)
	}
	for round := range 2 {
		s.Handle(p.number, proto.Moved{Pos: p.pos})
		_, out := sceneOut(t, s, scene)
		if len(out) == 0 {
			t.Fatalf("round %d: no troll", round)
		}
		hurt := false
		for range 400 { // 20 seconds, always in front of it
			at := s.onFloor(p.in, [3]float64{out[0].pos[0] + 2.5, out[0].pos[1] + 1, out[0].pos[2]}, 4)
			s.Handle(p.number, proto.Moved{Pos: at})
			s.Tick(0.05)
			if hurt = p.health < p.most(); hurt {
				break
			}
		}
		if !hurt {
			t.Errorf("round %d: the troll never hurt a keeper who stood by it", round)
		}
		if err := s.ApplyScene(p.number, scene); err != nil {
			t.Fatal(err)
		}
	}
}

// A quest's step at a thing in the Home Hex starts before it, not in it.
func TestSceneOfAQuestStartsBeforeItsThing(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"one_boot", "last_brick", "polite_weeds"} {
		s, p := sceneServer(t)
		s.Leave(p.number)
		book := quest.Written()
		at, err := s.SkipToStep(p.number, book, id, 1)
		if err != nil {
			t.Fatal(err)
		}
		place, ok := book.Quest(id).StartsAt(0)
		if ok {
			place, ok = book.Cast.Settle(place)
		}
		spot, found := s.questPlace(p, nil, "", place)
		if !ok || !found {
			t.Fatalf("%s: its first step is nowhere", id)
		}
		if d := math.Hypot(at[0]-spot.at[0], at[2]-spot.at[2]); d < 2 || d > 4 {
			t.Errorf("%s: the keeper starts %.1f blocks from the thing", id, d)
		}
		// Nor in another of the quest's things, as the small wall of last_brick.
		for _, pr := range book.Quest(id).Props {
			for _, sp := range pr.Spots {
				o, ok := s.questPlace(p, nil, "", sp.Place)
				if d := math.Hypot(at[0]-o.at[0], at[2]-o.at[2]); ok && d < 2 {
					t.Errorf("%s: the keeper starts %.1f blocks from %s", id, d, pr.ID)
				}
			}
		}
	}
}

// A scene that starts again leaves nothing of the last one on the ground: it
// would come to the new kit (#604).
func TestSceneLeavesNoLootLying(t *testing.T) {
	t.Parallel()
	s, p := sceneServer(t)
	scene := sceneTroll(t)
	grounds := scene.Clone()
	grounds.Place = &playtest.Place{Spot: playtest.TrainingGrounds}
	for _, to := range []playtest.Scene{scene, grounds} {
		if err := s.ApplyScene(p.number, scene); err != nil {
			t.Fatal(err)
		}
		had := len(p.kit.Pieces)
		s.layLoot(p, p.pos, somePieces(t, 2), anywhere)
		if len(p.drops) != 2 {
			t.Fatal("nothing lies")
		}
		ids := []int{p.drops[0].id, p.drops[1].id}
		s.Events(p.number)
		if err := s.ApplyScene(p.number, to); err != nil {
			t.Fatal(err)
		}
		pass(s, lootLies+1)
		if len(p.drops) != 0 || len(p.kit.Pieces) != had {
			t.Errorf("%d pieces lie, and the kit has %d, want %d", len(p.drops), len(p.kit.Pieces), had)
		}
		var gone []int
		for _, n := range eventsOf[proto.LootNote](s.Events(p.number)) {
			if gone = append(gone, n.ID); n.Note != proto.LootNone {
				t.Errorf("the keeper is told note %d", n.Note)
			}
		}
		if !slices.Equal(gone, ids) {
			t.Errorf("the game hears that %v are gone, want %v", gone, ids)
		}
	}
}

// The scene for #604 has what its line speaks of: tiered gear with a perk and
// a unique, a hand for each kind, leaders that drop, and what to make and
// salvage.
func TestTheSceneOfLootAndGear(t *testing.T) {
	t.Parallel()
	scene, err := playtest.Find("loot_and_gear")
	if err != nil {
		t.Fatal(err)
	}
	s, p := sceneServer(t)
	if err := s.ApplyScene(p.number, *scene); err != nil {
		t.Fatal(err)
	}
	if !p.wears("second_wind") || !p.wears("muck_walker") || p.kit.Materials["crag_crystal_shard"] != 30 || len(p.kit.Pack()) < 6 {
		t.Errorf("the kit is %+v", p.kit)
	}
	if off, ok := p.kit.WornIn(loot.OffHand); !ok || off.Tier != loot.CragCrystal {
		t.Errorf("in the off hand %+v", off)
	}
	leaders := 0
	_, out := sceneOut(t, s, *scene)
	for _, c := range out {
		if c.loot == gear.FromEnemy {
			leaders++
		}
	}
	if leaders == 0 {
		t.Error("no leader of the pack is out")
	}
	// Each roll is by chance, a piece's a small one: 40 rolls had none in one run
	// of four. No fault but one in the drops makes this many come to nothing.
	for i := 0; i < 2000 && (p.kit.Materials["crag_crystal_shard"] <= 30 || len(p.drops) == 0); i++ {
		s.zoneDrops(p, out[0], loot.CragCrystal)
	}
	if p.kit.Materials["crag_crystal_shard"] <= 30 || len(p.drops) == 0 {
		t.Errorf("the leaders drop nothing: %d lie", len(p.drops))
	}
}
