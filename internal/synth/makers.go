package synth

import "math"

// noise is a rush of air. Pink has as much in each octave.
func (n *Noise) make(r *random, count int) buf {
	b := make(buf, count)
	if n.Colour == "white" {
		for i := range b {
			b[i] = r.side()
		}
		return b
	}
	var p [6]float64
	for i := range b {
		w, s := r.side(), 0.0
		for j, c := range [6][2]float64{{0.997, 0.03}, {0.985, 0.05}, {0.95, 0.09}, {0.85, 0.17}, {0.6, 0.3}, {0.2, 0.45}} {
			p[j] = c[0]*p[j] + c[1]*w
			s += p[j]
		}
		b[i] = s
	}
	return b
}

// make gives the tone; times is the pitch its Hz multiplies: a note's, or
// 1. Overtones too high to be held are left out, or they would come back
// as false low ones.
func (t *Tone) make(count int, length, times float64) buf {
	b := make(buf, count)
	turn, last := 0.0, 0.0
	loud := make([]float64, len(t.Harmonics))
	pitch := func(at float64) float64 { return math.Min(times*t.Hz.At(at, length), 0.49*Rate) }
	glide(count, pitch, func(i int, hz float64) {
		if i%step == 0 && hz != last {
			last = hz
			for h, a := range t.Harmonics {
				loud[h] = a * clamp((22000-hz*float64(h+1))/2000, 0, 1)
			}
		}
		if turn += hz / Rate; turn >= 1 {
			turn--
		}
		sin, cos := math.Sincos(2 * math.Pi * turn)
		s, before, y := sin, 0.0, 0.0
		for _, a := range loud {
			y += a * s
			s, before = 2*cos*s-before, s
		}
		b[i] = y
	})
	return b
}

// rungOut is how quiet a ring is when it is over: -66 dB.
const rungOut = 0.0005

// make gives a struck thing. count 0 lasts until it has rung out. It says
// whether it still rang at its end.
func (s *Struck) make(r *random, count int, hz, tune float64) (buf, bool) {
	modes := s.Modes
	if s.Material != "" {
		m := Materials[s.Material]
		modes = m.Modes
		if hz == 0 {
			hz = m.Hz
		}
	}
	ring := s.Ring
	if ring == 0 {
		ring = 1
	}
	most, long := 0.0, 0.0
	for _, m := range modes {
		most = math.Max(most, m[1])
	}
	for _, m := range modes {
		if m[1] > most*rungOut {
			long = math.Max(long, m[2]*ring*math.Log(m[1]/(most*rungOut)))
		}
	}
	// Not even a very long bell passes the longest a sound may be.
	natural := samples(math.Min(long, MaxSeconds))
	if count == 0 {
		count = natural
	}
	b := make(buf, count)
	add := func(hz, loud float64) {
		for _, m := range modes {
			f := hz * m[0]
			phase := r.share() * 0.3
			if f > 0.45*Rate || m[1] == 0 {
				continue
			}
			// Each partial is a resonator that turns and shrinks.
			w, fall := 2*math.Pi*f/Rate, math.Exp(-1/(m[2]*ring*Rate))
			a := m[1] * loud
			c, d := 2*fall*math.Cos(w), fall*fall
			y0, y1 := a*math.Sin(phase), a*fall*math.Sin(phase+w)
			for i := range min(count, natural) {
				b[i] += y0 * math.Min(1, float64(i)/40)
				y0, y1 = y1, c*y1-d*y0
			}
		}
	}
	add(hz*tune, 1)
	if s.Twin != 0 {
		add(hz*tune*s.Twin, 0.6)
	}
	return b, count < natural
}

// make plucks a string (Karplus and Strong): a burst of noise goes round a
// delay as long as one swing, a little softer each time.
func (s *String) make(r *random, count int, hz float64) (buf, bool) {
	ring := s.RingMS / 1000
	natural := samples(ring)
	if count == 0 {
		count = natural
	}
	hz = math.Min(hz, Rate/8)
	// The averaging below takes half a sample, and an all-pass the part of
	// a sample that is left, so the string is in tune.
	whole := int(Rate/hz - 0.5 - 0.1)
	part := Rate/hz - 0.5 - float64(whole)
	c := (1 - part) / (1 + part)
	line := make(buf, whole)
	low, mean, power := 0.0, 0.0, 0.0
	for range 64 { // the filter's start is not the string's
		low += s.Bright * (r.side() - low)
	}
	for i := range line {
		low += s.Bright * (r.side() - low)
		line[i] = low
		mean += low / float64(whole)
	}
	for i := range line {
		line[i] -= mean
		power += line[i] * line[i] / float64(whole)
	}
	// Every pluck is as strong as the next.
	line.gain(math.Sqrt(s.Bright / (2 - s.Bright) / 3 / math.Max(power, 1e-12)))
	out := make(buf, count)
	fall := math.Pow(0.001, 1/(hz*ring))
	i, x1, in1, y1 := 0, 0.0, 0.0, 0.0
	for j := range min(count, natural) {
		x := line[i]
		out[j] = x * math.Min(1, float64(j)/32)
		in := fall * 0.5 * (x + x1)
		x1 = x
		y1 = c*(in-y1) + in1
		in1 = in
		line[i] = y1
		if i++; i == whole {
			i = 0
		}
	}
	return out, count < natural
}

// make scatters grains over length seconds. The last ones may ring on
// after it.
func (g *Grains) make(r *random, length, tune float64, env *Envelope) buf {
	tail := 5 * 1.5 * g.GrainMS / 1000
	b := make(buf, samples(length+tail)+step)
	end := 0
	for t := 0.0; t < length; t += r.wait() / g.PerSecond {
		hz := math.Min(g.LowHz*math.Pow(g.HighHz/g.LowHz, r.share())*tune, 0.45*Rate)
		die := g.GrainMS / 1000 * (0.5 + r.share())
		loud := 0.3 + r.share()
		if env != nil {
			loud *= env.At(t, length)
		}
		from := samples(t)
		n := min(samples(5*die), len(b)-from)
		attack := 0.0006
		if g.Of == "bubbles" {
			attack = 0.003
		}
		var f svf
		f.set(hz, 3)
		fall, turn := math.Exp(-1/(die*Rate)), 0.0
		for i := range n {
			var x float64
			if g.Of == "bubbles" { // a bubble's note rises as it comes up
				turn += hz * (1 + 5*float64(i)/Rate) / Rate
				x = math.Sin(2 * math.Pi * turn)
			} else {
				_, x, _ = f.run(r.side())
			}
			if at := float64(i) / Rate; at < attack {
				x *= at / attack
			} else {
				loud *= fall
			}
			if left := n - i; left < 48 {
				x *= float64(left) / 48
			}
			b[from+i] += x * loud
		}
		end = max(end, from+n)
	}
	return b[:max(end, min(samples(length), len(b)))]
}
