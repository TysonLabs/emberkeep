package figure

import (
	"image/color"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/rig"
	voxfile "github.com/TysonLabs/emberkeep/internal/vox"
)

// Colours of the test's parts: plain, emitting with no strength, and
// emitting faintly and strongly.
const (
	stone = 1 + iota
	ember
	faint
	bright
)

// glowFile makes a part from its voxels.
func glowFile(size [3]int, voxels map[[3]uint8]uint8) *voxfile.File {
	f := &voxfile.File{Models: []voxfile.Model{{Size: size}}}
	f.Palette[stone] = color.RGBA{80, 80, 80, 255}
	f.Palette[ember] = color.RGBA{255, 140, 40, 255}
	f.Palette[faint] = color.RGBA{40, 90, 200, 255}
	f.Palette[bright] = color.RGBA{240, 200, 100, 255}
	f.Emit[ember], f.Emit[faint], f.Emit[bright] = true, true, true
	f.Emission[faint] = 0.25
	f.Emission[bright], f.Flux[bright] = 1, 4
	for x := range size[0] {
		for y := range size[1] {
			for z := range size[2] {
				p := [3]uint8{uint8(x), uint8(y), uint8(z)}
				if c := voxels[p]; c != 0 {
					f.Models[0].Voxels = append(f.Models[0].Voxels, voxfile.Voxel{X: p[0], Y: p[1], Z: p[2], Colour: c})
				}
			}
		}
	}
	return f
}

// block fills a box of the size with stone, and then paints some voxels.
func block(size [3]int, paint map[[3]uint8]uint8) *voxfile.File {
	all := map[[3]uint8]uint8{}
	for x := range size[0] {
		for y := range size[1] {
			for z := range size[2] {
				all[[3]uint8{uint8(x), uint8(y), uint8(z)}] = stone
			}
		}
	}
	for p, c := range paint {
		all[p] = c
	}
	return glowFile(size, all)
}

func partOf(t testing.TB, f *voxfile.File, joint [3]float64) *grid {
	t.Helper()
	g, err := fromVox(f, joint, nil, 16, true)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// Two eyes are two spots, each in the middle of its own voxels, with their
// colour and strength.
func TestEachEyeIsASpot(t *testing.T) {
	// A head 10 wide, facing the editor's front (-Y), with an eye two wide
	// at each side of its front.
	g := partOf(t, block([3]int{10, 8, 8}, map[[3]uint8]uint8{
		{1, 0, 5}: bright, {2, 0, 5}: bright,
		{7, 0, 5}: faint, {8, 0, 5}: faint,
	}), [3]float64{5, 4, 0})
	if len(g.spots) != 2 {
		t.Fatalf("%d spots, want 2: %+v", len(g.spots), g.spots)
	}
	for _, s := range g.spots {
		// Forward is the front of the head; right is the editor's low X.
		want, strength, colour := [3]float64{3.5 / 16, 5.5 / 16, 3. / 16}, 1., [3]float64{240, 200, 100}
		if s.at[2] < 0 {
			want[2], strength, colour = -want[2], 0.1, [3]float64{40, 90, 200}
		}
		for a := range want {
			if math.Abs(s.at[a]-want[a]) > 1e-6 || math.Abs(s.colour[a]-colour[a]) > 1e-3 {
				t.Errorf("a spot at %v of colour %v, want %v of %v", s.at, s.colour, want, colour)
				break
			}
		}
		if math.Abs(s.strength-strength) > 1e-6 || math.Abs(s.half-1./16) > 1e-6 {
			t.Errorf("a spot of strength %v and half %v, want %v and %v", s.strength, s.half, strength, 1./16)
		}
	}
}

// The strength of a colour changes no voxel: the part with it is, cell for
// cell and face for face, the part without it, and only the halo is new.
func TestAStrengthChangesNoVoxel(t *testing.T) {
	paint := map[[3]uint8]uint8{{1, 0, 5}: bright, {2, 0, 5}: faint, {7, 0, 5}: ember}
	with := block([3]int{10, 8, 8}, paint)
	without := block([3]int{10, 8, 8}, paint)
	without.Emission, without.Flux = [256]float32{}, [256]float32{}
	a, b := partOf(t, with, [3]float64{5, 4, 0}), partOf(t, without, [3]float64{5, 4, 0})
	if len(a.spots) == 0 || b.spots != nil {
		t.Fatalf("%d spots with a strength and %d without", len(a.spots), len(b.spots))
	}
	aAt, aFacing, aColour := a.faces()
	bAt, bFacing, bColour := b.faces()
	if !reflect.DeepEqual(aAt, bAt) || !reflect.DeepEqual(aFacing, bFacing) || !reflect.DeepEqual(aColour, bColour) {
		t.Error("a strength changed the faces")
	}
	a.spots = nil
	if !reflect.DeepEqual(a, b) {
		t.Error("a strength changed the voxels")
	}
	glows, plain := 0, 0
	for _, c := range a.cells {
		switch c.A {
		case alphaGlow:
			glows++
		case 0:
		default:
			plain++
		}
	}
	if glows != 3 || plain != 10*8*8-3 {
		t.Errorf("%d voxels glow and %d do not, want 3 and %d", glows, plain, 10*8*8-3)
	}
}

// The first built-in creatures were made before there were halos, and none
// of them has one until its files ask for it, as the Bubbling Bog's (#567),
// three of the Mossy Meadowlands' (#570), three of the Goblin Crags' (#575),
// the Whispering Amberwood's (#576) and the mountain's (#578) do.
func TestTheBuiltInCreaturesHaveNoHalo(t *testing.T) {
	for _, k := range creature.Kinds {
		parts, err := creatureParts(k)
		if err != nil {
			t.Fatal(err)
		}
		asks := slices.Contains([]string{"barf_blob", "bog_goblin_mage", "swamp_bear", "barf_hound",
			"mossy_ruin_golem", "glasswing_moth", "vine_lash",
			"goblin_sapper", "goblin_shaman", "crystal_troll_boss",
			"lantern_myconid", "hollow_scarecrow", "shrine_wisp", "amber_treant", "elder_owlbear",
			"skeleton_warrior", "skeleton_mage", "keep_phantom", "ashen_dread_knight", "cinder_hatchling", "obsidian_gargoyle"}, k.Folder)
		if h := newCreature(k, parts, false).halos; (len(h) != 0) != asks {
			t.Errorf("%s has %d halos", k.Name, len(h))
		}
	}
}

func TestSpotsAreFewAndAlwaysTheSame(t *testing.T) {
	sprinkle := map[[3]uint8]uint8{} // 1 in 8 of a wide back, none touching
	for x := 0; x < 40; x += 2 {
		for y := 0; y < 60; y += 2 {
			sprinkle[[3]uint8{uint8(x), uint8(y), 3}] = bright
		}
	}
	strip := map[[3]uint8]uint8{} // a line of light 40 voxels long
	for y := range 40 {
		strip[[3]uint8{2, uint8(y), 3}] = bright
	}
	inside := map[[3]uint8]uint8{{2, 2, 1}: bright} // stone all round it
	for _, c := range []struct {
		name        string
		size        [3]int
		paint       map[[3]uint8]uint8
		least, most int
	}{
		{"a sprinkle", [3]int{40, 60, 4}, sprinkle, 4, partSpots},
		{"a long strip", [3]int{5, 40, 4}, strip, 3, partSpots},
		{"one inside", [3]int{5, 5, 4}, inside, 0, 0},
	} {
		first := partOf(t, block(c.size, c.paint), [3]float64{2, 2, 0}).spots
		if len(first) < c.least || len(first) > c.most {
			t.Errorf("%s: %d spots, want %d to %d", c.name, len(first), c.least, c.most)
		}
		for range 5 {
			if again := partOf(t, block(c.size, c.paint), [3]float64{2, 2, 0}).spots; !reflect.DeepEqual(again, first) {
				t.Fatalf("%s: the spots change from one reading to the next", c.name)
			}
		}
	}
	// A strip's spots follow it, rather than being one ball at its middle.
	for _, s := range partOf(t, block([3]int{5, 40, 4}, strip), [3]float64{2, 2, 0}).spots {
		if s.half > spotSpan/2+1e-6 {
			t.Errorf("a spot %v blocks long, want at most %v", 2*s.half, spotSpan)
		}
	}
}

func TestACreatureKeepsItsBrightestSpots(t *testing.T) {
	parts := map[int]*grid{}
	for bone := 1; bone <= 10; bone++ {
		g := &grid{}
		for range partSpots {
			g.spots = append(g.spots, spot{strength: float64(bone) / 10})
		}
		parts[bone] = g
	}
	got := creatureHalos(12, parts)
	if len(got) != creatureSpots {
		t.Fatalf("%d halos, want %d", len(got), creatureSpots)
	}
	for _, s := range got {
		if s.bone < 7 {
			t.Errorf("kept a faint one, of bone %d", s.bone)
		}
	}
}

// A left part is the right one mirrored, and so is its halo.
func TestAMirroredPartHasItsHaloMirrored(t *testing.T) {
	g := partOf(t, block([3]int{4, 4, 4}, map[[3]uint8]uint8{{0, 0, 3}: bright}), [3]float64{3, 2, 0})
	m := g.mirror()
	if len(g.spots) != 1 || len(m.spots) != 1 {
		t.Fatalf("%d and %d spots", len(g.spots), len(m.spots))
	}
	want := g.spots[0]
	want.at[2] = -want.at[2]
	if want.at[2] == 0 || m.spots[0] != want {
		t.Errorf("mirrored to %+v, want %+v", m.spots[0], want)
	}
}

// A halo goes where its bone goes, and grows, squashes and fades with the
// creature.
func TestAHaloIsCarriedByItsBone(t *testing.T) {
	r, err := rig.New([]rig.Bone{{Name: "root", Parent: -1}, {Name: "neck", Parent: 0, At: [3]float64{1, 0, 0}}, {Name: "head", Parent: 1, At: [3]float64{1, 0, 0}}})
	if err != nil {
		t.Fatal(err)
	}
	m := Model{Kind: &creature.Kind{Rig: r}, Rig: r, halos: []boneSpot{{2, spot{at: [3]float64{0.5, 0, 0}, half: 0.1, colour: [3]float64{250, 120, 30}, strength: 1}}}}
	f := Figure{Model: &m, X: 10, Y: 5, Z: -3, Stance: make(rig.Stance, 3)}
	is := func(what string, want [3]float64) (radius, strength float64) {
		t.Helper()
		h := f.Halos(nil)
		if len(h) != 1 {
			t.Fatalf("%s: %d halos", what, len(h))
		}
		for a := range want {
			if math.Abs(h[0].At[a]-want[a]) > 1e-6 {
				t.Fatalf("%s: at %v, want %v", what, h[0].At, want)
			}
		}
		if h[0].Colour != [3]uint8{250, 120, 30} {
			t.Errorf("%s: colour %v", what, h[0].Colour)
		}
		return h[0].Radius, h[0].Strength
	}
	radius, strength := is("still", [3]float64{12.5, 5, -3})
	f.Stance[1][0] = rig.Turn{Axis: rig.Pitch, Angle: math.Pi / 2}
	is("neck up", [3]float64{11, 6.5, -3})
	f.Scale, f.Fade = 0.5, 0.75
	small, dim := is("small and fading", [3]float64{10.5, 5.75, -3})
	if math.Abs(small-radius/2) > 1e-9 || math.Abs(dim-strength/4) > 1e-9 {
		t.Errorf("half as large and three quarters faded: radius %v of %v, strength %v of %v", small, radius, dim, strength)
	}
	f.Fade = 1
	if h := f.Halos(nil); len(h) != 0 {
		t.Error("a creature that has faded away has a halo")
	}
	f.Fade, m.halos = 0, nil
	if h := f.Halos(nil); h != nil {
		t.Error("a creature with no glow has a halo")
	}
}

// BenchmarkHalos places the halos of 24 creatures with as many spots as a
// creature may have, as a frame of the game does.
func BenchmarkHalos(b *testing.B) {
	k := creature.Cinderhound
	m := Model{Kind: k, Rig: k.Rig}
	for i := range creatureSpots {
		m.halos = append(m.halos, boneSpot{1 + i%(len(k.Rig.Bones)-1), spot{half: 0.1, strength: 1}})
	}
	f := Figure{Model: &m, Stance: make(rig.Stance, len(k.Rig.Bones))}
	halos := f.Halos(nil)
	b.ReportAllocs()
	for b.Loop() {
		halos = halos[:0]
		for range 24 {
			halos = f.Halos(halos)
		}
	}
}
