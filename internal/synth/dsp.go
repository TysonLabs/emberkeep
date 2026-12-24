package synth

import "math"

// random is the synth's own source of random numbers, so that no Go
// version and no computer can change a sound.
type random uint64

func (r *random) next() uint64 {
	*r += 0x9e3779b97f4a7c15
	x := uint64(*r)
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return x ^ x>>31
}

// share is from 0 to 1, side from -1 to 1. wait is the time to the next of
// things that come once each unit of time on average, and bell is spread
// round 0 as a bell curve.
func (r *random) share() float64 { return float64(r.next()>>11) / (1 << 53) }
func (r *random) side() float64  { return r.share()*2 - 1 }
func (r *random) wait() float64  { return -math.Log(1 - r.share()) }
func (r *random) bell() float64 {
	return math.Sqrt(2*r.wait()) * math.Cos(2*math.Pi*r.share())
}

// split gives the i-th source of its own, whatever has been drawn before.
func split(seed int64, i int) *random {
	r := random(uint64(seed) + uint64(i+1)*0xd1342543de82ef95)
	r = random(r.next())
	return &r
}

func clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }
func lerp(a, b, u float64) float64    { return a + (b-a)*u }

func samples(seconds float64) int { return int(math.Round(seconds * Rate)) }

// buf is samples in the making, one ear's.
type buf []float64

func (b buf) gain(g float64) {
	for i := range b {
		b[i] *= g
	}
}

func (b buf) top() float64 {
	m := 0.0
	for _, v := range b {
		m = math.Max(m, math.Abs(v))
	}
	return m
}

// drive bends loud peaks.
func (b buf) drive(d float64) {
	k := 1 / math.Tanh(d)
	for i, v := range b {
		b[i] = math.Tanh(v*d) * k
	}
}

// fadeEnd takes the last n samples down to nothing.
func (b buf) fadeEnd(n int) {
	n = min(n, len(b))
	for i := range n {
		b[len(b)-1-i] *= 0.5 - 0.5*math.Cos(math.Pi*float64(i)/float64(n))
	}
}

// step is how many samples a pitch, a cutoff or a loudness is worked out
// for at once, 0.33 ms; between them it goes in a straight line.
const step = 16

// glide calls use with the value of f at each of n samples.
func glide(n int, f func(t float64) float64, use func(i int, v float64)) {
	v := f(0)
	for i := 0; i < n; i += step {
		w := f(float64(i+step) / Rate)
		d := (w - v) / step
		for j := i; j < min(i+step, n); j++ {
			use(j, v)
			v += d
		}
		v = w
	}
}

// steady says a value never changes.
func (c *Curve) steady() bool { return len(c.Points) == 1 && c.Drop == nil && len(c.Waves) == 0 }

// shape lays the envelope over the samples of a layer that lasts length
// seconds.
func (e *Envelope) shape(length float64, ears ...buf) {
	if e == nil || len(ears[0]) == 0 {
		return
	}
	lay := func(i int, v float64) {
		for _, b := range ears {
			b[i] *= v
		}
	}
	if e.Hit == nil {
		glide(len(ears[0]), func(t float64) float64 { return e.At(t, length) }, lay)
		return
	}
	// A hit's start is too quick for steps.
	a, fall := e.Hit.AttackMS/1000, math.Exp(-1000/(e.Hit.DecayMS*Rate))
	v := -1.0
	for i := range ears[0] {
		t := float64(i) / Rate
		switch {
		case t < a:
			lay(i, t/a)
		case v < 0:
			v = math.Exp(-(t - a) * 1000 / e.Hit.DecayMS)
			lay(i, v)
		default:
			v *= fall
			lay(i, v)
		}
	}
	if len(e.Waves) > 0 {
		glide(len(ears[0]), func(t float64) float64 { return swing(e.Waves, t) }, lay)
	}
}

// svf is a filter whose cutoff may move without clicking.
type svf struct{ g, k, d, a, b float64 }

func (s *svf) set(hz, q float64) {
	s.g = math.Tan(math.Pi * clamp(hz, 10, 0.45*Rate) / Rate)
	s.k = 1 / q
	s.d = 1 / (1 + s.g*(s.g+s.k))
}

// run gives what is below, round and above the cutoff. The band's own top
// is as loud as it went in.
func (s *svf) run(x float64) (low, band, high float64) {
	high = (x - (s.g+s.k)*s.a - s.b) * s.d
	v := s.g * high
	bp := v + s.a
	s.a = v + bp
	v = s.g * bp
	low = v + s.b
	s.b = v + low
	return low, bp * s.k, high
}

// run filters samples; tune is a variation's change of pitch.
func (f *Filter) run(b buf, length, tune float64) {
	var s svf
	still := f.Hz.steady()
	for i, x := range b {
		if i == 0 || !still && i%step == 0 {
			s.set(f.Hz.At(float64(i)/Rate, length)*tune, f.Q)
		}
		low, band, high := s.run(x)
		switch f.Pass {
		case "low":
			b[i] = low
		case "band":
			b[i] = band
		default:
			b[i] = high
		}
	}
}

// echo is a room: eight delays that feed each other.
type echo struct {
	line [8]buf
	at   [8]int
	soft [8]float64
	fall [8]float64
	damp float64
}

func newEcho(r *Room) *echo {
	e := &echo{damp: r.Damp}
	for j, n := range [8]int{1423, 1777, 2039, 2473, 2837, 3259, 3671, 4093} {
		long := int(float64(n) * r.Size)
		e.line[j] = make(buf, long)
		e.fall[j] = math.Pow(0.001, float64(long)/Rate/r.Seconds)
	}
	return e
}

// tick takes one sample of each ear and gives what comes back.
func (e *echo) tick(l, r float64) (outL, outR float64) {
	var v [8]float64
	sum := 0.0
	for j := range v {
		e.soft[j] += (1 - e.damp) * (e.line[j][e.at[j]] - e.soft[j])
		v[j] = e.soft[j] * e.fall[j]
		sum += v[j]
	}
	sum *= 0.25
	for j := range v {
		in := l
		if j%2 == 0 {
			outL += v[j]
		} else {
			outR += v[j]
			in = r
		}
		e.line[j][e.at[j]] = in + v[j] - sum
		if e.at[j]++; e.at[j] == len(e.line[j]) {
			e.at[j] = 0
		}
	}
	return outL * 0.35, outR * 0.35
}

// The table of the resampler: one side of a windowed sinc.
const (
	sincReach = 16  // zero crossings each side
	sincFine  = 256 // entries between two crossings
)

var sinc = func() (t [sincReach*sincFine + 2]float64) {
	t[0] = 1
	for i := 1; i < sincReach*sincFine; i++ {
		x := float64(i) / sincFine
		w := x / sincReach * math.Pi
		t[i] = math.Sin(math.Pi*x) / (math.Pi * x) * (0.42 + 0.5*math.Cos(w) + 0.08*math.Cos(2*w))
	}
	return t
}()

// faster gives samples played speed times as fast, and as much higher.
func (b buf) faster(speed float64) buf {
	if speed == 1 {
		return append(buf{}, b...)
	}
	cut := math.Min(1, 1/speed) // nothing above what the ear's rate can hold
	reach := sincReach / cut
	out := make(buf, int(float64(len(b))/speed))
	for i := range out {
		p := float64(i) * speed
		from, to := max(0, int(math.Ceil(p-reach))), min(len(b)-1, int(p+reach))
		y := 0.0
		for k := from; k <= to; k++ {
			x := math.Abs(float64(k)-p) * cut * sincFine
			j := int(x)
			y += b[k] * lerp(sinc[j], sinc[j+1], x-float64(j))
		}
		out[i] = y * cut
	}
	return out
}
