package impact

import (
	"math"
	"math/rand/v2"
	"reflect"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
)

// alongX is an eye at the origin that looks along +X.
var alongX = rl.Camera3D{Target: rl.NewVector3(1, 0, 0), Up: rl.NewVector3(0, 1, 0), Fovy: 70}

func haloAhead(x, z float64) glow.Halo {
	return glow.Halo{At: [3]float64{x, 0, z}, Radius: 0.3, Ahead: 0.1, Colour: [3]uint8{255, 150, 40}, Strength: 0.4}
}

// The quality that draws no halos for the ability effects draws none for
// creatures either.
func TestTheQualityTurnsCreatureHalosOff(t *testing.T) {
	t.Cleanup(func() { SetQuality(High) })
	for _, c := range []struct {
		q    Quality
		want int
	}{{High, 1}, {Low, 0}, {EffectsOff, 0}} {
		SetQuality(c.q)
		if got := len(halosShown(alongX, []glow.Halo{haloAhead(5, 0)})); got != c.want {
			t.Errorf("%v: %d halos, want %d", c.q, got, c.want)
		}
	}
}

func TestOnlyHalosThatShowAreDrawn(t *testing.T) {
	dark, none := haloAhead(5, 0), haloAhead(5, 0)
	dark.Strength, none.Radius = 0, 0
	seen := []glow.Halo{haloAhead(5, 0), haloAhead(-0.2, 0)} // the second reaches past the eye
	got := halosShown(alongX, []glow.Halo{dark, seen[0], haloAhead(-5, 0), none, seen[1]})
	if !reflect.DeepEqual(got, seen) {
		t.Errorf("drew %v, want %v", got, seen)
	}
}

// Of too many the nearest are drawn, and the same ones whatever order the
// creatures come in, so that none flickers.
func TestTheNearestHalosAreKept(t *testing.T) {
	var all []glow.Halo
	for i := range 2 * MostHalos {
		// Pairs as far off as each other, one at each side.
		all = append(all, haloAhead(4+float64(i/2), float64(2*(i%2)-1)))
	}
	var first []glow.Halo
	for try := range 5 {
		mixed := append([]glow.Halo{}, all...)
		r := rand.New(rand.NewPCG(uint64(try), 1))
		r.Shuffle(len(mixed), func(a, b int) { mixed[a], mixed[b] = mixed[b], mixed[a] })
		got := append([]glow.Halo{}, halosShown(alongX, mixed)...)
		if len(got) != MostHalos {
			t.Fatalf("%d halos, want %d", len(got), MostHalos)
		}
		for _, h := range got {
			if h.At[0] >= 4+MostHalos/2 {
				t.Fatalf("kept one at %v, and left a nearer one out", h.At)
			}
		}
		if first == nil {
			first = got
		} else if !reflect.DeepEqual(got, first) {
			t.Fatal("the halos kept go by the order they came in")
		}
	}
}

// A halo is drawn a little nearer the eye than what glows, on the same line
// of sight, and never at the eye.
func TestAHaloIsDrawnALittleNearer(t *testing.T) {
	h := haloAhead(3, 4)
	at := haloAt(alongX, h)
	if d := math.Hypot(at[0], at[2]); math.Abs(d-4.9) > 1e-6 || math.Abs(at[2]/at[0]-4./3) > 1e-6 {
		t.Errorf("drawn at %v", at)
	}
	h.At = [3]float64{0.1, 0, 0}
	if at := haloAt(alongX, h); math.Abs(at[0]-0.05) > 1e-6 {
		t.Errorf("close by, drawn at %v", at)
	}
}

func BenchmarkHalosShown(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 1))
	var all []glow.Halo
	for range 24 * 32 {
		all = append(all, haloAhead(r.Float64()*40, r.Float64()*20))
	}
	room := make([]glow.Halo, len(all))
	b.ReportAllocs()
	for b.Loop() {
		copy(room, all)
		halosShown(alongX, room)
	}
}
