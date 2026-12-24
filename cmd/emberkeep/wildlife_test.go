package main

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func nearVec(a, b rl.Vector3) bool {
	return math.Abs(float64(a.X-b.X)) < 1e-4 && math.Abs(float64(a.Y-b.Y)) < 1e-4 && math.Abs(float64(a.Z-b.Z)) < 1e-4
}

func TestAnAnimalFacesItsHeading(t *testing.T) {
	a := &wildlife.Animal{Pos: [3]float64{10, 20, 30}, Yaw: math.Pi / 2}
	nose := rl.Vector3Transform(rl.NewVector3(1, 0, 0), animalAt(a))
	if want := rl.NewVector3(10, 20, 31); !nearVec(nose, want) {
		t.Fatalf("a nose 1 block ahead is at %v, want %v: a quarter turn faces +z", nose, want)
	}
	a.Yaw, a.Pitch = 0, 0.5
	if nose := rl.Vector3Transform(rl.NewVector3(1, 0, 0), animalAt(a)); nose.Y <= 20 {
		t.Fatalf("a pitch up leaves the nose at %v", nose)
	}
}

func TestPartsTurnTheRightWay(t *testing.T) {
	a := &wildlife.Animal{Kind: new(wildlife.Kind), Wings: 0.5, Head: 0.5, Legs: 0.5}
	if p := rl.Vector3Transform(rl.NewVector3(0, 0, -1), partTurn(a.Hold(&wildlife.Part{Role: wildlife.RoleWingLeft}))); p.Y <= 0 {
		t.Fatalf("the left wing's tip goes to %v: want up", p)
	}
	if p := rl.Vector3Transform(rl.NewVector3(0, 0, 1), partTurn(a.Hold(&wildlife.Part{Role: wildlife.RoleWingRight}))); p.Y <= 0 {
		t.Fatalf("the right wing's tip goes to %v: want up", p)
	}
	if p := rl.Vector3Transform(rl.NewVector3(1, 0, 0), partTurn(a.Hold(&wildlife.Part{Role: wildlife.RoleHead}))); p.Y >= 0 {
		t.Fatalf("a head dip takes the nose to %v: want down", p)
	}
	front := rl.Vector3Transform(rl.NewVector3(0, -1, 0), partTurn(a.Hold(&wildlife.Part{Role: wildlife.RoleLegFront})))
	back := rl.Vector3Transform(rl.NewVector3(0, -1, 0), partTurn(a.Hold(&wildlife.Part{Role: wildlife.RoleLegBack})))
	if front.X*back.X >= 0 {
		t.Fatalf("the front foot goes to %v and the back foot to %v: want opposite ways", front, back)
	}
}

func TestAPartIsSculptedFromItsSlabs(t *testing.T) {
	p := wildlife.Part{Role: wildlife.RoleBody, Joint: [3]float64{0, 0, 0}, Slabs: []wildlife.Slab{
		{Box: []int{0, 0, 0, 1, 0, 0}, Colour: "#ff0000"},
		{Box: []int{0, 1, 0, 0, 1, 0}, Colour: wildlife.Tint},
	}}
	pos, col := partVertices(p, 2, rl.NewColor(0, 0, 255, 255))
	if len(pos) != 2*6*6*3 || len(col) != 2*6*6*4 {
		t.Fatalf("%d corners and %d colours, want 6 faces of 2 triangles for each slab", len(pos)/3, len(col)/4)
	}
	// Voxel 0 is centred on the joint; at scale 2 a voxel is 1/8 block.
	lo, hi := float32(math.Inf(1)), float32(math.Inf(-1))
	for i := 0; i < len(pos); i += 3 {
		lo, hi = min(lo, pos[i]), max(hi, pos[i])
	}
	// The second slab is a hair larger, so that it is seen in the side of
	// the first.
	if lo >= -1.0/16 || lo < -1.0/16-0.001 || hi != 3.0/16 {
		t.Fatalf("x from %v to %v, want a hair under -1/16, to 3/16", lo, hi)
	}
	if col[0] == 0 || col[2] != 0 || col[len(col)-2] == 0 || col[len(col)-4] != 0 {
		t.Fatalf("colours %v...%v: the first slab red, the tinted one blue", col[:4], col[len(col)-4:])
	}
}

func TestTheWildlifeFlagIsChecked(t *testing.T) {
	for _, s := range []string{"on", "off", "night", "gallery", "gallery:fox"} {
		if err := checkWildMode(s); err != nil {
			t.Fatal(err)
		}
	}
	if checkWildMode("gallery:dragon") == nil {
		t.Fatal("-wildlife gallery:dragon was taken")
	}
	if checkWildMode("lots") == nil {
		t.Fatal("-wildlife lots was taken")
	}
}

func TestWildlifeGalleryLeavesWithTheLand(t *testing.T) {
	tuning := wildlife.Built()
	w := &wild{
		herd:    wildlife.New(tuning, 1),
		on:      true,
		gallery: true,
		lineup:  wildlife.Lineup(tuning, "", 0, 0, 0, 0, 1),
		valley:  new(world.World),
	}
	g := &game{}
	g.at.realm = proto.Grounds
	w.update(g, [3]float64{}, true, 1.0/60)
	if len(w.lineup) != 0 || w.valley != nil {
		t.Fatalf("gallery stayed after travel: %d animals, valley %p", len(w.lineup), w.valley)
	}
}

// A hedgehog does not run, so it is heard when it rolls up: once.
func TestAHedgehogIsHeardToRollUp(t *testing.T) {
	w := new(world.World)
	for x := range 96 {
		for z := range 96 {
			w.Set(x, 9, z, world.Grass)
		}
	}
	land := wildlife.Terrain{W: w, Hearths: [][2]float64{{48, 48}}}
	centre := [3]float64{48, 10, 48}
	var hog *wildlife.Animal
	var h *wildlife.Herd
	k := wildlife.Keeper{Pos: [3]float64{1e6, 10, 1e6}}
	for seed := uint32(1); hog == nil && seed < 50; seed++ {
		h = wildlife.New(wildlife.Built(), seed)
		h.SpawnPerFrame = 0
		h.SetTime(20, true)
		h.Update(land, centre, k, 0, 0.05)
		for _, a := range h.Visible(centre, nil) {
			if a.Kind.ID == "hedgehog" {
				hog = a
				break
			}
		}
	}
	if hog == nil {
		t.Fatal("no hedgehog by the hearth in 50 worlds")
	}
	heard := &heardList{t: t, loops: map[string]string{}}
	d := newDirector(heard)
	s := &animalSound{pos: hog.Pos, call: 100}
	k = wildlife.Keeper{Pos: hog.Pos}
	for range 40 {
		h.Update(land, centre, k, 0, 0.05)
		d.animal(s, hog, 0.05)
	}
	if got := heard.take(); !hog.Curled() || len(got) != 1 || got[0] != "wildlife.hedgehog_flee" {
		t.Fatalf("curled %v, heard %v: want it to roll up, once", hog.Curled(), got)
	}
}
