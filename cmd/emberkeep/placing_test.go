package main

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheNudgeKeysMoveTheCopyAsTheCameraLooks(t *testing.T) {
	g := &game{pasting: true} // a copy to place
	g.target.before = [3]int{100, 40, 100}
	g.nudgeKeys(true, false, false, false, false, false) // away, looking along +x
	g.nudgeKeys(false, false, false, true, false, false) // right: +z
	g.nudgeKeys(false, false, false, false, true, false) // up
	if at := g.planAt(); at != [3]int{101, 41, 101} {
		t.Fatalf("the copy is at %v", at)
	}
	g.cam.Yaw = math.Pi // looking along -x: away is -x, right is -z
	g.nudgeKeys(true, false, false, true, false, false)
	if g.nudge != [3]int{0, 1, 0} {
		t.Errorf("turned round, the nudge is %v", g.nudge)
	}
	for range maxNudge + 5 {
		g.nudgeKeys(false, false, false, false, false, true)
	}
	if g.nudge[1] != -maxNudge {
		t.Errorf("the nudge went %d down", -g.nudge[1])
	}
	g.pasting, g.bar[g.slot] = false, proto.BarSlot{}
	g.nudgeKeys(true, false, false, false, false, false)
	if g.nudge[0] != 0 {
		t.Error("the keys nudge with no copy to place")
	}
}

func TestUndoAndRedoWorkOnTheLandAsInTheWorkshop(t *testing.T) {
	for _, realm := range []int{proto.Land, proto.Workshop, proto.Grounds} {
		link := new(said)
		g := &game{link: link, at: travel{realm: realm}}
		g.markStep(true, [2]bool{false, true})
		g.markStep(false, [2]bool{false, true}) // the mouse is free
		g.markStep(true, [2]bool{})             // held, not pressed
		g.undoKeys(true, false, true, false)
		g.undoKeys(true, false, false, true)
		g.undoKeys(true, true, true, false)
		g.undoKeys(false, false, true, true)
		want := []proto.Request{proto.EditStep{}, proto.Undo{}, proto.Redo{}, proto.Redo{}}
		if realm == proto.Grounds {
			want = nil // nobody builds there
		}
		if !slices.Equal(link.asked, want) {
			t.Errorf("in world %d: asked %#v", realm, link.asked)
		}
	}
}

func TestTheGhostHoldsOnlyTheCellsThePlaceFills(t *testing.T) {
	src := new(world.World)
	src.Set(8, 0, 8, world.Brick)
	src.Set(9, 0, 8, world.Planks)
	shape, err := build.ReadBlueprint(src.AppendChunk(nil, 0, 0, 0))
	if err != nil || shape == nil {
		t.Fatal(err)
	}
	at := [3]int{40, 40, 40}
	all := build.StampPlan(new(world.World), shape, build.Copy{At: at}, build.Rules{}).Cells
	if len(all) != 2 {
		t.Fatalf("the plan has %d cells", len(all))
	}
	w, chunks := ghostWorld(&copyGhost{shape: shape, copy: build.Copy{At: at}, cells: all[:1]})
	if len(chunks) != 1 || chunks[0] != [3]int{1, 1, 1} {
		t.Errorf("the ghost is in chunks %v", chunks)
	}
	kept, left := all[0], all[1]
	if w.At(kept[0], kept[1], kept[2]) == world.Air || w.At(left[0], left[1], left[2]) != world.Air {
		t.Error("the ghost has a cell the place does not fill, or lacks one it does")
	}
	m := mesh.Build(w, 1, 1, 1)
	see(&m.Opaque)
	for i := 3; i < len(m.Opaque.Colors); i += 4 {
		if m.Opaque.Colors[i] > ghostAlpha {
			t.Fatal("the ghost is solid")
		}
	}
}

func TestTheGhostCacheChangesWhenItsCellsChange(t *testing.T) {
	shape := new(build.Shape)
	first := &copyGhost{shape: shape, copy: build.Copy{At: [3]int{40, 40, 40}}, cells: [][3]int{{39, 40, 40}}}
	cached := ghost{
		key:   ghostKey{first.shape, first.copy, len(first.cells)},
		cells: append([][3]int(nil), first.cells...),
	}
	if !cached.matches(first) {
		t.Fatal("the unchanged ghost did not use its cache")
	}
	second := &copyGhost{shape: shape, copy: first.copy, cells: [][3]int{{41, 40, 40}}}
	if cached.matches(second) {
		t.Error("a ghost with different filled cells used the old mesh")
	}
}
