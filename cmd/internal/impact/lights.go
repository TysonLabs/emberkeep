package impact

import (
	"fmt"
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
)

// The flash of light a big hit gives (issue #205, spec section 8.1): a
// point light at the hit that rises, holds and eases out over a few tens
// of milliseconds. The shaders add it to the baked light (cmd/internal/glow).
// Each kind of hit has its own light in the effect settings, under
// "lights". How many may shine at once depends on the effects quality.

// Quality is how much of the effects the game draws.
type Quality int

const (
	High       Quality = iota // everything: the default
	Low                       // fewer lights
	EffectsOff                // no lights
	qualities                 // how many there are; keep last
)

var qualityNames = [qualities]string{"high", "low", "off"}

func (q Quality) String() string {
	if q < 0 || q >= qualities {
		return fmt.Sprintf("Quality(%d)", int(q))
	}
	return qualityNames[q]
}

// ParseQuality reads a quality by its name: high, low or off.
func ParseQuality(name string) (Quality, error) {
	for q, n := range qualityNames {
		if strings.EqualFold(name, n) {
			return Quality(q), nil
		}
	}
	return High, fmt.Errorf("%q is not an effects quality: high, low or off", name)
}

// quality is the effects quality in use. It is the one place the effects
// read it from: a Settings choice or a playground switch sets it with
// SetQuality.
var quality = High

// SetQuality puts an effects quality in use. A quality that is not known
// is taken as High. It is not safe to call while effects are drawn or
// passed on another goroutine.
func SetQuality(q Quality) {
	if q < 0 || q >= qualities {
		q = High
	}
	quality = q
}

// CurrentQuality gives the effects quality in use.
func CurrentQuality() Quality { return quality }

// MostLights gives how many lights may shine at once at a quality.
func MostLights(q Quality) int {
	if q < 0 || q >= qualities {
		q = High
	}
	return mostLights[q]
}

// Set from the effect settings (useLights).
var (
	mostLights [qualities]int
	lightKinds [Kinds]lightKind
)

// lightKind is one kind of hit's light, ready to use: times in seconds,
// colours from 0 to 1.
type lightKind struct {
	core, edge         [3]float32
	reach, lift, peak  float64
	attack, hold, last float64
	power              float64 // how the light goes out: 1 linear, 2 quad, 3 cubic
}

// eases are the ways a light may go out, by name, and their powers.
var eases = map[string]float64{"linear": 1, "quad": 2, "cubic": 3}

func useLights(l LightsFile) {
	mostLights = [qualities]int{High: l.MostByQuality.High, Low: l.MostByQuality.Low, EffectsOff: l.MostByQuality.Off}
	for k, f := range l.Kinds.All() {
		core, _ := HexColour(f.Colour)
		edge, _ := HexColour(f.EdgeColour)
		lightKinds[k] = lightKind{
			core:   [3]float32{float32(core.R) / 255, float32(core.G) / 255, float32(core.B) / 255},
			edge:   [3]float32{float32(edge.R) / 255, float32(edge.G) / 255, float32(edge.B) / 255},
			reach:  f.RadiusBlocks,
			lift:   f.LiftBlocks,
			peak:   f.Peak,
			attack: f.AttackMS / 1000,
			hold:   f.HoldMS / 1000,
			last:   f.LengthMS / 1000,
			power:  eases[f.Ease],
		}
	}
}

// LightCurve gives how bright a light is, from 0 to 1 of its peak, t
// seconds after it starts: it rises in a straight line over attack, stays
// at 1 for hold, then goes out as (1 − u)^power, where u goes from 0 at
// the end of the hold to 1 at last. Before its start and from last on it
// is 0.
func LightCurve(t, attack, hold, last, power float64) float64 {
	switch {
	case !(t >= 0) || t >= last:
		return 0
	case t < attack:
		return t / attack
	case t < attack+hold:
		return 1
	}
	out := last - attack - hold
	if !(out > 0) {
		return 0
	}
	return math.Pow(1-(t-attack-hold)/out, power)
}

// Falloff gives how much of a light reaches a point d blocks from it:
// (1 − d/r)², and 0 from its reach r on.
func Falloff(d, r float64) float64 {
	if !(r > 0) || !(d < r) {
		return 0
	}
	if d < 0 {
		d = 0
	}
	f := 1 - d/r
	return f * f
}

// Glows are the hits' lights shining now. The zero value has none.
type Glows struct {
	lit []shining // the oldest first
}

// shining is one light under way.
type shining struct {
	kind  Kind
	at    [3]float64
	age   float64
	share float64 // of its peak: less with Reduced motion (#479)
}

// Light starts the light of a kind of hit at a place, in blocks: the
// light itself is its lift above it. A kind with no light starts none.
// Past the most the effects quality allows, the oldest light goes.
func (g *Glows) Light(k Kind, at [3]float64) {
	if k < 0 || k >= Kinds {
		return
	}
	lk := &lightKinds[k]
	most := MostLights(quality)
	if lk.peak <= 0 || most <= 0 {
		return
	}
	g.lit = append(g.lit, shining{kind: k, at: [3]float64{at[0], at[1] + lk.lift, at[2]}, share: FlashShare()})
	if n := len(g.lit); n > most {
		g.lit = append(g.lit[:0], g.lit[n-most:]...)
	}
}

// Pass lets dt seconds go by. A light that has gone out is dropped.
func (g *Glows) Pass(dt float64) {
	if !(dt > 0) {
		return
	}
	keep := g.lit[:0]
	for _, l := range g.lit {
		l.age += dt
		if l.age < lightKinds[l.kind].last {
			keep = append(keep, l)
		}
	}
	g.lit = keep
}

// Count gives how many lights are under way.
func (g Glows) Count() int { return len(g.lit) }

// Shown gives the lights to shine this frame, as the shaders take them:
// the newest the effects quality allows, never more than glow.Most.
func (g Glows) Shown() []glow.Light {
	most := min(MostLights(quality), glow.Most)
	from := max(0, len(g.lit)-most)
	var out []glow.Light
	for _, l := range g.lit[from:] {
		lk := &lightKinds[l.kind]
		s := lk.peak * l.share * LightCurve(l.age, lk.attack, lk.hold, lk.last, lk.power)
		if !(s > 0) {
			continue
		}
		out = append(out, glow.Light{
			At:       [3]float32{float32(l.at[0]), float32(l.at[1]), float32(l.at[2])},
			Reach:    float32(lk.reach),
			Core:     lk.core,
			Edge:     lk.edge,
			Strength: float32(s),
		})
	}
	return out
}

// Clone gives a copy that shares nothing with g.
func (g Glows) Clone() Glows {
	g.lit = append([]shining(nil), g.lit...)
	return g
}
