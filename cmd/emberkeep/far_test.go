package main

import (
	"context"
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/mesh"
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

func TestFarDemoWorldIsFinishedBeforeInitialMeshing(t *testing.T) {
	w := new(world.World)
	land := worldgen.New(3, 1)
	var plan heartDemoPlan
	seen := make(chan bool, 1)
	results := startInitialMeshing(context.Background(), w, [][3]int{{0, 0, 0}}, 1,
		func(w *world.World, _, _, _ int) *mesh.ChunkMesh {
			x, y, z := int(plan.beacon.at[0]), int(plan.beacon.at[1])-5, int(plan.beacon.at[2])
			seen <- w.At(x, y, z) == world.Stone
			return new(mesh.ChunkMesh)
		}, func() {
			plan = prepareHeartDemo(w, land)
		})
	for range results {
	}
	if !<-seen {
		t.Fatal("initial meshing began before the far-demo tower was finished")
	}
}

func TestClearingFarViewReleasesItsGlowTexture(t *testing.T) {
	old := unloadFarTexture
	defer func() { unloadFarTexture = old }()
	var unloaded []rl.Texture2D
	unloadFarTexture = func(tex rl.Texture2D) { unloaded = append(unloaded, tex) }

	s := scene{where: map[[3]int]int{}, glowTex: rl.Texture2D{ID: 37}}
	s.clear()
	if len(unloaded) != 1 || unloaded[0].ID != 37 {
		t.Fatalf("clear unloaded glow textures %v, want texture 37 once", unloaded)
	}
	if s.glowTex.ID != 0 {
		t.Fatalf("clear kept unloaded glow texture %d", s.glowTex.ID)
	}
	s.dropFarGlow()
	if len(unloaded) != 1 {
		t.Fatalf("dropping the cleared glow unloaded it %d times", len(unloaded))
	}
}
