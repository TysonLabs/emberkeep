package audio

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

// This file is the audio thread's half of the mixer. Nothing in it
// allocates, takes a lock, or reads a table or a file. The game's half and
// what lies between the two are in mixer.go.

const (
	// chunk is how many samples are worked out together. Loudness and
	// filters move in a straight line from one chunk's end to the next's.
	// No delay of an echo is shorter.
	chunk = 128
	// How fast things move to where they should be, in seconds: a sound's
	// place and what stands before it, the sliders, music and places
	// stepping back and coming again, and the limiter letting go.
	placeTime  = 0.025
	sliderTime = 0.03
	duckTime   = 0.06
	unduckTime = 0.5
	limitTime  = 0.2
	// roomTime is how long the echo of a room that was left is heard.
	roomTime = 0.4

	open     = 20000.0 // Hz: a filter this high does nothing
	ceiling  = 0.89    // -1 dB: the loudest that comes out
	underCut = 500.0   // Hz: what is left of a sound under water
)

// output is what the audio thread keeps.
type output struct {
	voices [places]voice
	groups [Groups]float64 // each loudness as it is now, without the ducking
	duck   float64         // how far music and places have stepped back
	master float64
	limit  float32 // what the limiter multiplies by

	echo, left *echo   // the room, and the one that was left
	leftGain   float32 // how much of that is still heard

	l, r, send, none [chunk]float32
}

// voice is one sound as it plays.
type voice struct {
	want
	on      bool
	started bool
	at      float64 // where it is in its samples

	in, ends       float64 // the fades at the start and the end, 0 to 1
	endStep        float64 // how much of the end's fade goes by with each sample
	level, levelBy float64 // the game's gain as it is now, and its step

	aim  aim // where it should be, and
	now  aim // where it is on its way there
	tell float64

	// The loudness at the end of the last chunk, with everything in it.
	outL, outR, outSend float32
	low                 [2][2]float32 // the filters' memory, left and right
}

// aim is how a sound reaches the ears from where it is.
type aim struct {
	l, r float64 // loudness
	send float64 // how much goes into the room
	cut  float64 // the filters' share of each new sample: 1 is all of it
}

func (o *output) init() {
	o.limit = 1
	o.master = 1
	for g := range o.groups {
		o.groups[g] = 1
	}
}

// Mix is the audio thread's.
func (m *mixer) Mix(out []float32) {
	o := &m.out
	frame := m.frames.Load()
	e, _ := m.hears.get()
	if frame == 0 { // the first sound comes at the loudness Settings says
		o.master, o.groups = e.master, e.groups
	}
	if e.echo != o.echo && o.left == nil {
		o.left, o.echo, o.leftGain = o.echo, e.echo, 1
	}
	for i := range o.voices {
		v := &o.voices[i]
		if w, isNew := m.wants[i].get(); isNew {
			v.take(w)
		}
		if v.on {
			v.aimFrom(e)
		}
	}
	for done := 0; done < len(out)/2; {
		n := min(chunk, len(out)/2-done)
		m.mixChunk(out[2*done:2*(done+n)], frame+int64(done), e)
		done += n
	}
	m.frames.Store(frame + int64(len(out)/2))
}

// take reads the game's newest wish.
func (v *voice) take(w *want) {
	if w.h != v.h {
		*v = voice{on: w.h != 0, ends: 1, level: w.gain}
	} else if w.gains != v.gains {
		v.levelBy = math.Abs(w.gain-v.level) / (w.gainOver * synth.Rate)
	}
	v.want = *w
	if w.stop {
		v.endStep = max(v.endStep, 1/(w.stopOver*synth.Rate))
	}
}

// aimFrom works out how the sound should reach the ears.
func (v *voice) aimFrom(e *ears) {
	loud, cut := 1.0, open
	l, r, send := 1.0, 1.0, 0.0
	switch {
	case v.placed:
		var d [3]float64
		for i := range d {
			d[i] = v.pos[i] - e.at.Pos[i]
		}
		away := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
		loud = Carries(away, v.near, v.far)
		cut = max(1500, open*math.Exp(-max(0, away-v.near)/80))
		// Left and right with the same power wherever it is. A sound at
		// the ears is in the middle, and none is ever in one ear alone.
		sin, cos := math.Sincos(e.at.Yaw)
		side := (d[2]*cos - d[0]*sin) / (away + 1.6)
		sr, sl := math.Sincos((0.85*side + 1) * math.Pi / 4)
		l, r = sl*math.Sqrt2, sr*math.Sqrt2
		send = 0.1 + 0.3*min(1, away/60)
	case v.group == Effects:
		send = 0.1 // the player's own, close by
	}
	if v.group == Menus || v.group == Music {
		send = 0
	}
	if v.muffle > 0 && v.group != Menus {
		loud *= 1 - 0.6*v.muffle
		cut *= math.Exp(-3.5 * v.muffle)
	}
	if e.at.Under && (v.group == Effects || v.group == Places) {
		loud *= 0.6
		cut = min(cut, underCut)
	}
	v.tell = min(1, 2*loud)
	loud *= v.loud
	v.aim = aim{l: l * loud, r: r * loud, send: send * loud, cut: 1}
	if cut < open {
		v.aim.cut = 1 - math.Exp(-2*math.Pi*cut/synth.Rate)
	}
}

// Carries is how loud a sound is so many blocks away, 0 to 1: all of it up
// to near, nothing from far on.
func Carries(away, near, far float64) float64 {
	switch {
	case away <= near:
		return 1
	case away >= far:
		return 0
	}
	t := (away - near) / (far - near)
	return math.Pow(near/away, 0.7) * (1 - t*t)
}

// after is how much of its way a thing goes in n samples when it takes
// about so many seconds.
func after(n int, seconds float64) float64 {
	return 1 - math.Exp(-float64(n)/(seconds*synth.Rate))
}

// towards moves x to its aim, and all the way when it is as good as there.
func towards(x, aim, by float64) float64 {
	if x += (aim - x) * by; math.Abs(aim-x) < 1e-5 {
		return aim
	}
	return x
}

// step moves x to its aim by no more than by.
func step(x, aim, by float64) float64 {
	return min(max(aim, x-by), x+by)
}

func (m *mixer) mixChunk(out []float32, frame int64, e *ears) {
	o := &m.out
	n := len(out) / 2
	clear(out)
	clear(o.send[:n])

	// The loudness of each group at the start of the chunk and at its end.
	var g0, g1 [Groups]float64
	duck := 0.0
	for i := range o.voices {
		if v := &o.voices[i]; v.on && v.started && v.duck > 0 && e.groups[v.group] > 0 {
			duck = max(duck, v.duck*v.tell*v.in*v.ends*min(1, v.level))
		}
	}
	duckIn := duckTime
	if duck < o.duck {
		duckIn = unduckTime
	}
	duck0 := o.duck
	o.duck = towards(o.duck, duck, after(n, duckIn))
	slide := after(n, sliderTime)
	for g := range g0 {
		g0[g] = o.groups[g]
		o.groups[g] = towards(o.groups[g], e.groups[g], slide)
		g1[g] = o.groups[g]
		if g := Group(g); g == Music || g == Places {
			g0[g] *= 1 - duck0
			g1[g] *= 1 - o.duck
		}
	}

	moved := after(n, placeTime)
	sent := false
	for i := range o.voices {
		v := &o.voices[i]
		if !v.on {
			continue
		}
		from := 0
		if !v.started {
			if v.start >= frame+int64(n) && !v.stop {
				continue // its time is still to come
			}
			if from = int(max(0, v.start-frame)); v.stop {
				v.on = false // it ended before it began
			} else {
				v.begin(frame, g0[v.group])
			}
		}
		if v.on {
			if v.chunk(o, out, from, g1[v.group], moved) {
				sent = true
			}
		}
		if !v.on {
			v.sound = nil
			m.done[i].Store(uint64(v.h))
		}
	}

	if o.echo != nil && (sent || !o.echo.silent()) {
		wet := float32(o.echo.room.Wet)
		o.echo.add(o.send[:n], out, wet, wet)
	}
	if o.left != nil {
		g := max(0, o.leftGain-float32(n)/(roomTime*synth.Rate))
		wet := float32(o.left.room.Wet)
		o.left.add(o.none[:n], out, o.leftGain*wet, g*wet)
		if o.leftGain = g; g == 0 {
			o.left = nil
		}
	}
	m0 := o.master
	o.master = towards(o.master, e.master, slide)
	o.finish(out, float32(m0), float32(o.master))
}

// begin starts a voice at a frame, its loudness already where it belongs.
func (v *voice) begin(frame int64, group float64) {
	v.started = true
	v.now = v.aim
	if v.sound.Loop {
		// A loop may be loud from its first sample, so it comes in over a
		// few ms. One that is late joins in where it would be by now, so
		// that stems with one At are always together.
		v.fadeIn = max(v.fadeIn, quick/2)
		if late := frame - v.start; v.start > 0 && late > 0 {
			v.at = math.Mod(float64(late)*v.speed, float64(len(v.sound.L)))
		}
	}
	if v.fadeIn <= 0 {
		v.in = 1
	}
	v.setOut(group)
}

// setOut works out the loudness as it is now, with everything in it.
func (v *voice) setOut(group float64) {
	g := v.level * v.in * v.ends * group
	v.outL, v.outR, v.outSend = float32(v.now.l*g), float32(v.now.r*g), float32(v.now.send*g)
}

// chunk adds the voice's next samples to out, from its sample from on, and
// to the room, and says whether the room got any. It turns the voice off
// when it has ended.
func (v *voice) chunk(o *output, out []float32, from int, group, moved float64) (sent bool) {
	n := len(out)/2 - from
	l0, r0, s0, c0 := v.outL, v.outR, v.outSend, v.now.cut
	v.now.l = towards(v.now.l, v.aim.l, moved)
	v.now.r = towards(v.now.r, v.aim.r, moved)
	v.now.send = towards(v.now.send, v.aim.send, moved)
	v.now.cut = towards(v.now.cut, v.aim.cut, moved)
	if v.in < 1 {
		v.in = min(1, v.in+float64(n)/(v.fadeIn*synth.Rate))
	}
	v.level = step(v.level, v.gain, v.levelBy*float64(n))
	v.ends = max(0, v.ends-v.endStep*float64(n))
	v.setOut(group)

	if l0 == 0 && r0 == 0 && v.outL == 0 && v.outR == 0 {
		v.skip(n) // too far off, or silenced: only its time goes by
	} else {
		l, r := o.l[:n], o.r[:n]
		two := v.read(l, r)
		if two && v.placed { // one point in the world: its sides are added
			for i := range l {
				l[i] = (l[i] + r[i]) / 2
			}
			two = false
		}
		v.filter(0, l, c0)
		if two {
			v.filter(1, r, c0)
		} else {
			r = l
		}
		lay(out[2*from:], l, r, l0, r0, v.outL, v.outR)
		if o.echo != nil && (s0 != 0 || v.outSend != 0) {
			sent = true
			g, by := s0/2, (v.outSend-s0)/2/float32(n)
			for i := range l {
				o.send[from+i] += (l[i] + r[i]) * g
				g += by
			}
		}
	}
	if v.ends == 0 || !v.sound.Loop && v.at >= float64(len(v.sound.L)) {
		v.on = false
	}
	return sent
}

// lay adds two sides to out, each loudness moving in a straight line.
func lay(out, l, r []float32, l0, r0, l1, r1 float32) {
	n := len(l)
	r, out = r[:n], out[:2*n]
	byL, byR := (l1-l0)/float32(n), (r1-r0)/float32(n)
	for i := range l {
		out[2*i] += l[i] * l0
		out[2*i+1] += r[i] * r0
		l0 += byL
		r0 += byR
	}
}

// skip lets the time of n samples go by.
func (v *voice) skip(n int) {
	v.at += float64(n) * v.speed
	if size := float64(len(v.sound.L)); v.sound.Loop && v.at >= size {
		v.at = math.Mod(v.at, size)
	}
}

// read fills l with the next samples, and r when the sound has two sides,
// which it says. After the end of a sound there is silence.
func (v *voice) read(l, r []float32) (two bool) {
	a, b, loop := v.sound.L, v.sound.R, v.sound.Loop
	two = b != nil
	if p := int(v.at); v.speed == 1 && float64(p) == v.at {
		for i := 0; i < len(l); {
			if p >= len(a) {
				if !loop {
					clear(l[i:])
					clear(r[i:])
					break
				}
				p = 0
			}
			c := copy(l[i:], a[p:])
			if two {
				copy(r[i:i+c], b[p:])
			}
			i, p = i+c, p+c
		}
		v.at = float64(p)
		return two
	}
	size, at := float64(len(a)), v.at
	for i := range l {
		for loop && at >= size {
			at -= size
		}
		p := int(at)
		if p >= len(a) {
			clear(l[i:])
			clear(r[i:])
			break
		}
		// The sample after the last is the first of a loop, or silence.
		q, f, rest := p+1, float32(at-float64(p)), float32(1)
		if q == len(a) {
			if q = 0; !loop {
				rest = 0
			}
		}
		l[i] = a[p] + (a[q]*rest-a[p])*f
		if two {
			r[i] = b[p] + (b[q]*rest-b[p])*f
		}
		at += v.speed
	}
	v.at = at
	return two
}

// filter takes the high part away: two simple filters, one after the
// other. c0 is the cut at the start; v.now.cut is that at the end.
func (v *voice) filter(side int, x []float32, c0 float64) {
	m := &v.low[side]
	if c0 == 1 && v.now.cut == 1 {
		m[0] = x[len(x)-1]
		m[1] = m[0]
		return
	}
	const tiny = 1e-20 // keeps numbers from getting so small that they are slow
	a, b, c := m[0], m[1], float32(c0)
	by := (float32(v.now.cut) - c) / float32(len(x))
	for i := range x {
		a += c * (x[i] + tiny - a)
		b += c * (a - b)
		x[i] = b
		c += by
	}
	m[0], m[1] = a, b
}

// finish makes the whole as loud as Settings says, and never louder than
// the ceiling: the limiter turns everything down together, at once, and
// lets go slowly. What still sticks out while it turns down is bent.
func (o *output) finish(out []float32, m0, m1 float32) {
	n := len(out) / 2
	by := (m1 - m0) / float32(n)
	var peak float32
	for i := range n {
		out[2*i] *= m0
		out[2*i+1] *= m0
		m0 += by
		peak = max(peak, abs(out[2*i]), abs(out[2*i+1]))
	}
	was, limit := o.limit, float32(1)
	if peak > ceiling {
		limit = ceiling / peak
	}
	if limit > was {
		limit = was + (limit-was)*float32(after(n, limitTime))
		if limit > 0.9999 {
			limit = 1
		}
	}
	o.limit = limit
	if was == 1 && limit == 1 {
		return
	}
	by = (limit - was) / float32(n)
	for i := range n {
		out[2*i] = bend(out[2*i] * was)
		out[2*i+1] = bend(out[2*i+1] * was)
		was += by
	}
}

// bend leaves a sample as it is up to the ceiling, and rounds what is
// above so that it never goes past 1.
func bend(x float32) float32 {
	over := abs(x) - ceiling
	if over <= 0 {
		return x
	}
	const room = 1 - ceiling
	y := ceiling + room*float32(math.Tanh(float64(over/room)))
	if x < 0 {
		return -y
	}
	return y
}
