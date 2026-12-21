package main

import (
	"math"
	"reflect"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func TestAFarPieceIsDrawnByItsOutlinePastFarNear(t *testing.T) {
	p := farPiece{lo: [3]int{1000, 192, 1000}, hi: [3]int{1064, 320, 1064}}
	for _, c := range []struct {
		eye [3]float64
		far bool
	}{
		{[3]float64{1032, 250, 1032}, false},               // inside it
		{[3]float64{1064 + farNear - 1, 250, 1032}, false}, // just near enough
		{[3]float64{1064 + farNear + 1, 250, 1032}, true},  // just past
		{[3]float64{1000 - 200, 250, 1000 - 200}, true},    // 283 from its corner
		{[3]float64{1032, 320 + 300, 1032}, true},          // high over it
	} {
		if got := p.far(c.eye); got != c.far {
			t.Errorf("from %v: far %v, want %v", c.eye, got, c.far)
		}
	}
	// It stands for the chunks whose middles are in its box.
	if !p.covers([3]float64{1016, 208, 1016}) || p.covers([3]float64{1080, 208, 1016}) || p.covers([3]float64{1016, 336, 1016}) {
		t.Error("the piece covers the wrong chunks")
	}
}

func TestAFarPieceGrowsToWholeChunks(t *testing.T) {
	p := newFarPieceBox([3]int{1003, 199, 1010}, [3]int{1040, 230, 1033})
	if p.lo != [3]int{992, 192, 992} || p.hi != [3]int{1056, 256, 1056} {
		t.Errorf("the box is %v to %v", p.lo, p.hi)
	}
}

func TestABeaconIsSeenFromTheFarthestPlot(t *testing.T) {
	// docs/keep.md: at least 8 pixels tall at 1200 blocks in a 1280 × 720
	// window, and its own size up close.
	h := beaconHeight(6, 1200, 720)
	perPixel := 2 * 1200 * math.Tan(fieldOfView*math.Pi/360) / 720
	if px := h / perPixel; px < beaconPixels-1e-9 {
		t.Errorf("at 1200 blocks the beacon is %.1f pixels tall", px)
	}
	if got := beaconHeight(6, 20, 720); got != 6 {
		t.Errorf("up close the beacon is %v blocks tall, want its own 6", got)
	}
	// The Keep's fog takes at most 45% of the colour at 1200 blocks.
	if keepFog.end < 1200 || keepFog.most > 0.45 {
		t.Errorf("the Keep's fog is %+v", keepFog)
	}
}

func TestClearingFarViewReleasesItsResources(t *testing.T) {
	oldTexture, oldMaterial := unloadFarTexture, unloadFarMaterial
	defer func() { unloadFarTexture, unloadFarMaterial = oldTexture, oldMaterial }()
	var unloaded []rl.Texture2D
	unloadFarTexture = func(tex rl.Texture2D) { unloaded = append(unloaded, tex) }
	materials := 0
	unloadFarMaterial = func(rl.Material) { materials++ }

	s := scene{
		where:   map[[3]int]int{},
		glowTex: rl.Texture2D{ID: 37},
		farLit:  rl.Material{Maps: new(rl.MaterialMap)},
	}
	s.clear()
	if len(unloaded) != 1 || unloaded[0].ID != 37 {
		t.Fatalf("clear unloaded glow textures %v, want texture 37 once", unloaded)
	}
	if s.glowTex.ID != 0 {
		t.Fatalf("clear kept unloaded glow texture %d", s.glowTex.ID)
	}
	if materials != 1 || s.farLit.Maps != nil {
		t.Fatalf("clear unloaded the far-light material %d times and kept maps %v", materials, s.farLit.Maps != nil)
	}
	s.dropFarGlow()
	s.dropFar()
	if len(unloaded) != 1 || materials != 1 {
		t.Fatalf("dropping the cleared resources unloaded the glow %d times and the material %d times", len(unloaded), materials)
	}
}

// A round far piece is the columns of chunks within its round of the
// middle: it covers no chunk of the box's corners, and it is far by its
// distance across the level from that round.
func TestARoundFarPieceIsItsColumns(t *testing.T) {
	p := newFarPieceBox([3]int{1000 - 200, 224, 1000 - 200}, [3]int{1000 + 200, 512, 1000 + 200})
	p.middle[0], p.middle[2] = 1000, 1000
	p.round = 200
	for _, c := range []struct {
		m      [3]float64
		covers bool
	}{
		{[3]float64{1008, 240, 1008}, true},  // the middle
		{[3]float64{1180, 240, 1008}, true},  // its nearest point 160 out
		{[3]float64{1180, 240, 1180}, false}, // a corner of the box: 226 out
		{[3]float64{1008, 208, 1008}, false}, // under the box
	} {
		if got := p.covers(c.m); got != c.covers {
			t.Errorf("the chunk at %v: covers %v, want %v", c.m, got, c.covers)
		}
	}
	// From a corner of the box, 283 from the middle, it is near; from 600
	// out it is far.
	if p.far([3]float64{1200, 300, 1200}) || !p.far([3]float64{1600, 300, 1000}) {
		t.Error("the round piece is far from the wrong places")
	}
}

// The Keep's far piece (K4) is made from the blocks the game has: its
// outline keeps its triangle budget (docs/keep.md "The far view": at most
// 30,000), its lights theirs, the same world gives the same piece, and
// the Heartfire burns over the Spire, at the top of the world.
func TestTheKeepsFarPieceKeepsItsBudget(t *testing.T) {
	for _, players := range []int{1, worldgen.MaxPlayers} {
		l := worldgen.New(7, players)
		w := l.Generate()
		k := keepFarOf(l)
		if !k.ok {
			t.Fatal("the land has no Keep to see far away")
		}
		for _, r := range k.rounds {
			if r.Low < float64(k.piece.lo[1]) || r.High > float64(k.piece.hi[1]) {
				t.Errorf("%d players: a round from %v to %v reaches out of the piece's box (%d to %d), where the chunks are drawn", players, r.Low, r.High, k.piece.lo[1], k.piece.hi[1])
			}
		}
		m := makeKeepFar(w, k)
		outline, lights := m.outline.VertexCount()/3, m.lights.VertexCount()/3
		t.Logf("%d players: the Keep's outline has %d triangles, its lights %d", players, outline, lights)
		if outline > keepOutlineMost || outline < keepOutlineMost/4 {
			t.Errorf("%d players: the outline has %d triangles, want at most %d (and a whole Keep)", players, outline, keepOutlineMost)
		}
		if lights > keepLightsMost || lights == 0 {
			t.Errorf("%d players: the lights have %d triangles, want 1 to %d", players, lights, keepLightsMost)
		}
		if again := makeKeepFar(w, k); !reflect.DeepEqual(again.outline, m.outline) || !reflect.DeepEqual(again.lights, m.lights) {
			t.Errorf("%d players: the same world gave another far piece", players)
		}
		x, z, _, _, _ := l.KeepFar()
		if b := k.beacon; b.at[1] < world.WorldSizeY-1 || math.Hypot(b.at[0]-x, b.at[2]-(z-90)) > 0.5 || b.size <= 0 {
			t.Errorf("%d players: the Heartfire is %+v", players, b)
		}
	}
}

// The Heartfire burns day and night, brightest at night.
func TestTheHeartfireBurnsDayAndNight(t *testing.T) {
	if day, night := heartfireLight(0), heartfireLight(1); !(day > 0 && day < night && night == 1) {
		t.Errorf("the Heartfire burns %v by day and %v by night", day, night)
	}
	// The fog round the Keep is lighter than the air's, out to the far
	// side of its Chasm.
	z := keepZone(worldgen.New(7, 1))
	if !z.on || z.inner >= z.outer || z.inner < 262 {
		t.Errorf("the fog round the Keep is %+v", z)
	}
	if fogAt(keepFog, 700) >= fogAt(airFog, 700) {
		t.Error("the Keep's fog is not lighter than the air's")
	}
}
