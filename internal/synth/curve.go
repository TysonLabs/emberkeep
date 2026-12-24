package synth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
)

// Curve is a value that may change while a layer sounds: a pitch, a
// filter's cutoff. A file writes one that stays the same as a number.
type Curve struct {
	// Points are [ms, value] in time order. Before the first and after the
	// last the value stays.
	Points [][2]float64 `json:"points"`
	// Share says the points' times are shares of the layer's length, from
	// 0 to 1, and not ms.
	Share bool `json:"share,omitempty"`
	// Ratio moves between points by equal ratios, as the ear hears pitch,
	// and not by equal steps. Every value is then above 0.
	Ratio bool `json:"ratio,omitempty"`
	// Drop starts the value higher and lets it fall: a drum's thump.
	Drop *Drop `json:"drop,omitempty"`
	// Waves swing the value round itself: vibrato, wind.
	Waves []Wave `json:"waves,omitempty"`
}

// Drop multiplies a value by 1 + By at the start, falling to 1: after MS
// about a third of By is left.
type Drop struct {
	By float64 `json:"by"`
	MS float64 `json:"ms"`
}

// Wave multiplies a value by 1 + Depth × a sine of Hz. The waves of one
// value add their depths before they multiply it.
type Wave struct {
	Hz    float64 `json:"hz"`
	Depth float64 `json:"depth"`
	Phase float64 `json:"phase,omitempty"` // in turns, 0 to 1
	InMS  float64 `json:"in_ms,omitempty"` // the depth grows from 0 over this time
}

// UnmarshalJSON reads a number as a value that stays the same.
func (c *Curve) UnmarshalJSON(b []byte) error {
	if b = bytes.TrimSpace(b); len(b) > 0 && b[0] != '{' {
		var v float64
		if err := json.Unmarshal(b, &v); err != nil {
			return fmt.Errorf("a value is a number or {\"points\": ...}, not %s", b)
		}
		*c = Curve{Points: [][2]float64{{0, v}}}
		return nil
	}
	type plain Curve // without this method
	return json.Unmarshal(b, (*plain)(c))
}

// At gives the value t seconds into a layer that lasts length seconds.
func (c *Curve) At(t, length float64) float64 {
	v := c.along(t, length)
	if c.Drop != nil {
		v *= 1 + c.Drop.By*math.Exp(-t*1000/c.Drop.MS)
	}
	return v * swing(c.Waves, t)
}

func (c *Curve) along(t, length float64) float64 {
	x := t * 1000
	if c.Share {
		x = t / length
	}
	p := c.Points
	if len(p) == 0 {
		return 0
	}
	if x <= p[0][0] {
		return p[0][1]
	}
	for i := 1; i < len(p); i++ {
		if x < p[i][0] {
			u := (x - p[i-1][0]) / (p[i][0] - p[i-1][0])
			if c.Ratio {
				return p[i-1][1] * math.Pow(p[i][1]/p[i-1][1], u)
			}
			return p[i-1][1] + (p[i][1]-p[i-1][1])*u
		}
	}
	return p[len(p)-1][1]
}

func swing(ws []Wave, t float64) float64 {
	v := 1.0
	for _, w := range ws {
		d := w.Depth
		if w.InMS > 0 {
			d *= math.Min(1, t*1000/w.InMS)
		}
		v += d * math.Sin(2*math.Pi*(w.Hz*t+w.Phase))
	}
	return v
}

// check says what is wrong with a curve whose values go from lo to hi.
func (c *Curve) check(lo, hi float64) error {
	if n := len(c.Points); n < 1 || n > 64 {
		return fmt.Errorf("%d points: it has 1 to 64", n)
	}
	for i, p := range c.Points {
		switch {
		case !(p[0] >= 0) || c.Share && p[0] > 1 || p[0] > maxMS:
			return fmt.Errorf("point %d: the time %v is out of range", i+1, p[0])
		case i > 0 && !(p[0] > c.Points[i-1][0]):
			return fmt.Errorf("point %d: it is not after the point before", i+1)
		case !(p[1] >= lo && p[1] <= hi):
			return fmt.Errorf("point %d: %v is not from %v to %v", i+1, p[1], lo, hi)
		case c.Ratio && !(p[1] > 0):
			return fmt.Errorf("point %d: with ratio every value is above 0", i+1)
		}
	}
	if d := c.Drop; d != nil && !(d.By > -1 && d.By <= 20 && d.MS >= 1 && d.MS <= 5000) {
		return fmt.Errorf("drop: by is above -1 to 20, and ms 1 to 5000")
	}
	return checkWaves(c.Waves)
}

func checkWaves(ws []Wave) error {
	if len(ws) > 4 {
		return fmt.Errorf("%d waves; the most is 4", len(ws))
	}
	sum := 0.0
	for i, w := range ws {
		if !(w.Hz > 0 && w.Hz <= 200 && w.Depth >= 0 && w.Phase >= 0 && w.Phase <= 1 && w.InMS >= 0 && w.InMS <= maxMS) {
			return fmt.Errorf("wave %d: hz is above 0 to 200, depth 0 to 1, phase 0 to 1", i+1)
		}
		sum += w.Depth
	}
	if sum > 1 {
		return fmt.Errorf("the waves' depths add to %v: at most 1", sum)
	}
	return nil
}

// Envelope is a layer's loudness while it sounds, from 0 to 1. It has one
// of three shapes: Hit, Swell or Points.
type Envelope struct {
	Hit    *Hit   `json:"hit,omitempty"`
	Swell  *Swell `json:"swell,omitempty"`
	Points *Curve `json:"points,omitempty"`
	Waves  []Wave `json:"waves,omitempty"` // flutter
}

// Hit rises at once and dies away: after AttackMS + DecayMS about a third
// is left.
type Hit struct {
	AttackMS float64 `json:"attack_ms"`
	DecayMS  float64 `json:"decay_ms"`
}

// Swell rises and falls smoothly over the layer's whole length. Top is
// where it is loudest, a share of the length. Sharp makes it narrower
// above 1 and fuller below.
type Swell struct {
	Top   float64 `json:"top"`
	Sharp float64 `json:"sharp"`
}

// At gives the loudness t seconds into a layer that lasts length seconds.
func (e *Envelope) At(t, length float64) float64 {
	v := 1.0
	switch {
	case e.Hit != nil:
		a, d := e.Hit.AttackMS/1000, e.Hit.DecayMS/1000
		if t < a {
			v = t / a
		} else {
			v = math.Exp(-(t - a) / d)
		}
	case e.Swell != nil:
		x, p := t/length, e.Swell.Top
		switch {
		case x <= 0 || x >= 1:
			return 0
		case x < p:
			v = math.Pow(math.Sin(x/p*math.Pi/2), e.Swell.Sharp)
		default:
			v = math.Pow(math.Cos((x-p)/(1-p)*math.Pi/2), e.Swell.Sharp)
		}
	case e.Points != nil:
		v = e.Points.At(t, length)
	}
	return v * swing(e.Waves, t)
}

func (e *Envelope) check() error {
	n := 0
	if h := e.Hit; h != nil {
		n++
		if !(h.AttackMS >= 0 && h.AttackMS <= maxMS && h.DecayMS > 0 && h.DecayMS <= maxMS) {
			return fmt.Errorf("hit: attack_ms is 0 or more, and decay_ms above 0")
		}
	}
	if s := e.Swell; s != nil {
		n++
		if !(s.Top > 0 && s.Top < 1 && s.Sharp > 0 && s.Sharp <= 8) {
			return fmt.Errorf("swell: top is between 0 and 1, and sharp above 0 to 8")
		}
	}
	if e.Points != nil {
		n++
		if err := e.Points.check(0, 1); err != nil {
			return fmt.Errorf("points: %w", err)
		}
	}
	if n != 1 {
		return fmt.Errorf("it has one of hit, swell and points, not %d", n)
	}
	return checkWaves(e.Waves)
}
