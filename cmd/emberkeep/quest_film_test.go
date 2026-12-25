package main

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The pictures of a build are those of its checks, each filled by itself, or
// one for each thing that is counted.
func TestTheBuildPictures(t *testing.T) {
	filled := func(e quest.Entry) (out []bool) {
		g := inWritten(e)
		o, ok := g.objectiveOf(e.ID)
		if !ok {
			t.Fatalf("%s is no objective", e.ID)
		}
		for _, p := range g.buildPictures(o) {
			out = append(out, p.filled)
		}
		if (len(out) > 0) != (g.planTrackerIn(1280, 720, asWide).build.H > 0) {
			t.Error("the tracker has no room for them")
		}
		return out
	}
	if f := filled(quest.Entry{ID: "playhouse_please", Step: "playhouse", Count: 1, Marks: []string{"bed"}}); len(f) != 3 || f[0] || f[1] && f[2] || !(f[1] || f[2]) {
		t.Errorf("with a bed alone %v are filled", f)
	}
	if f := filled(quest.Entry{ID: "window_box_wars", Step: "flowers", Count: 4}); len(f) != 6 || !f[3] || f[4] {
		t.Errorf("with four flowers %v are filled", f)
	}
	if f := filled(quest.Entry{ID: "large_chair", Step: "chair", Count: 1, Marks: []string{"giant_seat"}}); len(f) != 2 || !f[0] || f[1] {
		t.Errorf("with a seat %v are filled", f)
	}
	if f := filled(quest.Entry{ID: "playhouse_please", Step: "visitor"}); len(f) != 0 {
		t.Errorf("a scene has pictures: %v", f)
	}
}

// Who comes smaller gets there smoothly, and who has leaned back for a while
// has the helmet off until they stand up.
func TestTheCastGrowsAndLeansBack(t *testing.T) {
	g := inWritten(quest.Entry{ID: "large_chair", Step: "sits"})
	at := func(size float64, clip string) *castSpot {
		g.castAt(proto.CastAt{Who: "captain", Shown: true, Awake: true, Size: size, Clip: clip})
		return &g.folk[0]
	}
	if s := at(1.6, castmodel.Stand); s.scale() != 1.6 {
		t.Errorf("at first it is %v as large", s.scale())
	}
	s := at(0.5, castmodel.Ease)
	g.castGrows(growEach)
	if math.Abs(s.scale()-1.05) > 0.01 {
		t.Errorf("half way it is %v as large", s.scale())
	}
	if _, off := s.Faint[hatBone]; off {
		t.Error("the helmet is off at once")
	}
	for range 200 {
		g.castGrows(0.05)
	}
	if k, off := s.Faint[hatBone]; s.scale() != 0.5 || !off || k != 0 {
		t.Errorf("then it is %v as large, the helmet off: %v", s.scale(), off)
	}
	s = at(0, castmodel.Stand)
	for range 400 {
		g.castGrows(0.05)
	}
	if _, off := s.Faint[hatBone]; off || s.scale() != 1 {
		t.Errorf("standing it is %v as large, the helmet off: %v", s.scale(), off)
	}
}

// A scene in the world shows its bar while it plays, and not once the keeper
// walked away.
func TestTheFilmInTheWorld(t *testing.T) {
	g := inWritten(quest.Entry{ID: "playhouse_please", Step: "visitor"})
	id := g.questBook().Quest("playhouse_please").Steps[2].Scene.ID
	now := g.sclock.server(g.now())
	g.questHears(proto.SceneState{Quest: "playhouse_please", Scene: id, From: now - 5, Until: now + 5})
	if s, on := g.filmNow(); !on || s < 0.4 || s > 0.7 {
		t.Errorf("half way it is at %v, on: %v", s, on)
	}
	g.questHears(proto.SceneState{Quest: "playhouse_please", Scene: id, Phase: 2})
	if _, on := g.filmNow(); on {
		t.Error("it plays for who walked away")
	}
}

// The outline of the Show hint is there for each such build, and only then.
func TestTheOutlineOfABuild(t *testing.T) {
	for _, e := range []quest.Entry{{ID: "playhouse_please", Step: "playhouse"}, {ID: "window_box_wars", Step: "flowers"}, {ID: "large_chair", Step: "chair"}} {
		g := inWritten(e)
		g.quests.journal.Following = e.ID
		x, z := g.land.Grid().Centre(hexgrid.Old.Place(me))
		g.cam.X, g.cam.Z = float32(x), float32(z)
		if len(g.buildOutline()) != 0 {
			t.Errorf("%s: it is there before the hint", e.ID)
		}
		if g.quests.shown = true; len(g.buildOutline()) == 0 {
			t.Errorf("%s: there is none", e.ID)
		}
	}
}

// The stand's fitting is the one the game puts keepsakes on, and each has a
// piece.
func TestTheTrophyStand(t *testing.T) {
	c, err := fitting.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	k := c.Spec(standID)
	if k == nil || k.Earned != "trophy_stand" {
		t.Errorf("fitting %d is %+v", standID, k)
	}
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range standShows {
		if _, ok := gear.KeepsakeOf(k.keepsake); !ok {
			t.Errorf("there is no keepsake %s", k.keepsake)
		}
		if lib.Piece(k.piece) == nil {
			t.Errorf("there is no piece %s", k.piece)
		}
	}
	for _, k := range gear.Keepsakes() {
		if !slices.ContainsFunc(standShows, func(s standShow) bool { return s.keepsake == k.ID }) {
			t.Errorf("nothing stands for %s", k.ID)
		}
	}
}
