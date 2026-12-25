package server

import (
	"bytes"
	"errors"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/proto"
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
