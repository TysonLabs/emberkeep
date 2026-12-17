package impact

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
)

func TestTheLightCurveRisesHoldsAndEasesOut(t *testing.T) {
	// The slam: peak in 16 ms, hold 24 ms, ease-out cubic to 0 at 120 ms.
	for _, c := range []struct{ t, want float64 }{
		{-0.001, 0}, {0, 0}, {0.008, 0.5}, {0.016, 1}, {0.030, 1}, {0.040, 1},
		{0.080, 0.125}, // half way out: (1 − 0.5)³
		{0.120, 0}, {0.5, 0},
	} {
		if got := LightCurve(c.t, 0.016, 0.024, 0.120, 3); !near(got, c.want, 1e-9) {
			t.Errorf("the slam's curve at %v s is %v, want %v", c.t, got, c.want)
		}
	}
	// The swing tip on stone: its peak at once, ease-out quad to 0 at 80 ms.
	for _, c := range []struct{ t, want float64 }{{0, 1}, {0.040, 0.25}, {0.080, 0}} {
		if got := LightCurve(c.t, 0, 0, 0.080, 2); !near(got, c.want, 1e-9) {
			t.Errorf("the stone's curve at %v s is %v, want %v", c.t, got, c.want)
		}
	}
}

func TestTheLightFallsOffAsTheSquareOfWhatIsLeft(t *testing.T) {
	for _, c := range []struct{ d, r, want float64 }{
		{0, 5, 1}, {2.5, 5, 0.25}, {4, 5, 0.04}, {5, 5, 0}, {7, 5, 0}, {1, 0, 0},
	} {
		if got := Falloff(c.d, c.r); !near(got, c.want, 1e-12) {
			t.Errorf("Falloff(%v, %v) = %v, want %v", c.d, c.r, got, c.want)
		}
	}
}

func TestTheShadersSumMatchesTheCurveAndTheFalloff(t *testing.T) {
	var g Glows
	g.Light(Ground, [3]float64{0, 10, 0})
	g.Pass(0.016) // at its peak
	shown := g.Shown()
	if len(shown) != 1 {
		t.Fatalf("%d lights shown, want 1", len(shown))
	}
	l := shown[0]
	if l.At != [3]float32{0, 10.5, 0} || l.Reach != 5 || !near(float64(l.Strength), 1, 1e-6) {
		t.Errorf("the slam's light is %+v", l)
	}
	// 2.5 blocks below it: a quarter of its light, half way from its
	// cream core to its cool edge, added to a dim baked light, which the
	// clamp holds to 1.4 times itself.
	baked := [3]float32{0.5, 0.5, 0.5}
	got := glow.Lit([3]float32{0, 8, 0}, baked, shown)
	for c := range got {
		add := (l.Core[c] + (l.Edge[c]-l.Core[c])*0.5) * 0.25
		want := min(baked[c]+add, baked[c]*1.4)
		if !near(float64(got[c]), float64(want), 1e-6) {
			t.Errorf("colour %d: %v, want %v", c, got[c], want)
		}
	}
	if got[0] != 0.5*1.4 {
		t.Errorf("red at %v is not held to 1.4 times the baked light", got[0])
	}
	// Out of its reach nothing changes.
	if got := glow.Lit([3]float32{6, 10.5, 0}, baked, shown); got != baked {
		t.Errorf("out of reach: %v", got)
	}
}

func TestLightsGoOutAndTheOldestGoesPastTheMost(t *testing.T) {
	defer SetQuality(High)
	var g Glows
	g.Light(Heavy, [3]float64{}) // the slam on a target has no light of its own
	if g.Count() != 0 {
		t.Errorf("the heavy kind started %d lights", g.Count())
	}
	for i := range 6 {
		g.Light(Light, [3]float64{float64(i), 0, 0})
	}
	if g.Count() != 4 {
		t.Fatalf("%d lights under way, want the most, 4", g.Count())
	}
	g.Pass(0.008)
	if s := g.Shown(); len(s) != 4 || s[0].At[0] != 2 || s[3].At[0] != 5 {
		t.Errorf("shown %+v, want the newest four", s)
	}
	SetQuality(Low)
	if s := g.Shown(); len(s) != 2 || s[0].At[0] != 4 {
		t.Errorf("on Low: shown %+v, want the newest two", s)
	}
	g.Light(Creature, [3]float64{9, 0, 0})
	if g.Count() != 2 {
		t.Errorf("on Low a new light leaves %d under way", g.Count())
	}
	SetQuality(EffectsOff)
	if s := g.Shown(); len(s) != 0 {
		t.Errorf("with effects off %d lights shine", len(s))
	}
	g.Light(Light, [3]float64{})
	if g.Count() != 2 {
		t.Error("with effects off a light started")
	}
	SetQuality(High)
	g.Pass(0.2)
	if g.Count() != 0 || len(g.Shown()) != 0 {
		t.Errorf("after their time %d lights are under way", g.Count())
	}
}

func TestTheQualityIsReadByName(t *testing.T) {
	defer SetQuality(High)
	if CurrentQuality() != High {
		t.Fatalf("the quality starts as %v, want high", CurrentQuality())
	}
	for _, c := range []struct {
		name string
		want Quality
		most int
	}{{"high", High, 4}, {"Low", Low, 2}, {"OFF", EffectsOff, 0}} {
		q, err := ParseQuality(c.name)
		if err != nil || q != c.want || MostLights(q) != c.most {
			t.Errorf("%q: %v, %v, most %d", c.name, q, err, MostLights(q))
		}
	}
	if _, err := ParseQuality("ultra"); err == nil {
		t.Error("an unknown quality was read")
	}
	SetQuality(Quality(9))
	if CurrentQuality() != High {
		t.Errorf("an unknown quality was put in use as %v", CurrentQuality())
	}
}

func TestTheLightsAreTheDesignValues(t *testing.T) {
	cream := [3]float32{1, 0xF4 / 255.0, 0xDC / 255.0}
	for _, c := range []struct {
		k                  Kind
		core, edge         [3]float32
		reach, peak        float64
		attack, hold, last float64
		power              float64
	}{
		{Light, cream, cream, 3, 0.6, 0.016, 0, 0.100, 2},
		{Ground, cream, [3]float32{0xEA / 255.0, 0xF6 / 255.0, 1}, 5, 1, 0.016, 0.024, 0.120, 3},
		{Stone, [3]float32{0xF2 / 255.0, 0xC1 / 255.0, 0x4E / 255.0}, [3]float32{0xF2 / 255.0, 0xC1 / 255.0, 0x4E / 255.0}, 2, 0.35, 0, 0, 0.080, 2},
		{Creature, [3]float32{1, 0x8A / 255.0, 0x24 / 255.0}, [3]float32{1, 0x8A / 255.0, 0x24 / 255.0}, 2.5, 0.5, 0, 0, 0.100, 2},
		{Crystal, [3]float32{0xA9 / 255.0, 0xD8 / 255.0, 1}, [3]float32{0xA9 / 255.0, 0xD8 / 255.0, 1}, 4, 0.8, 0, 0, 0.150, 2},
	} {
		l := lightKinds[c.k]
		if l.core != c.core || l.edge != c.edge || l.reach != c.reach || l.peak != c.peak ||
			!near(l.attack, c.attack, 1e-12) || !near(l.hold, c.hold, 1e-12) || !near(l.last, c.last, 1e-12) || l.power != c.power {
			t.Errorf("kind %d: %+v", c.k, l)
		}
	}
	if lightKinds[Heavy].peak != 0 {
		t.Error("the slam on a target has a light of its own: the ground's light already shows for every slam")
	}
}
