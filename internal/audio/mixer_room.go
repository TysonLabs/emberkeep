package audio

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

// echo is the sound of a room: eight delays that feed each other. It is
// made by the game's thread, because it allocates, and run by the audio
// thread. A nil *echo is open air.
type echo struct {
	room  synth.Room
	line  [8][]float32
	at    [8]int
	low   [8]float32 // what each line's damping has let through
	back  [8]float32 // how much comes back, so that it rings for Seconds
	quiet int        // samples since it was last heard
}

// The delays, in samples at size 1: primes, so that they never agree.
var echoLines = [8]int{1423, 1777, 2039, 2473, 2837, 3259, 3671, 4093}

func newEcho(r synth.Room) *echo {
	e := &echo{room: r}
	size, seconds := min(max(r.Size, 0.2), 3), min(max(r.Seconds, 0.05), 10)
	for i, n := range echoLines {
		n = int(float64(n) * size)
		e.line[i] = make([]float32, n)
		e.back[i] = float32(math.Pow(0.001, float64(n)/synth.Rate/seconds))
	}
	e.quiet = math.MaxInt32 // nothing in it yet
	return e
}

// silent says that nothing in it can be heard any more.
func (e *echo) silent() bool { return e.quiet > 3*4093 }

// tooQuiet is a level nobody hears: -110 dB.
const tooQuiet = 3e-6

// add puts in through the room and adds what comes back to out, left and
// right by turns, its loudness moving from g0 to g1.
func (e *echo) add(in []float32, out []float32, g0, g1 float32) {
	const tiny = 1e-20 // keeps numbers from getting so small that they are slow
	pass := 1 - float32(e.room.Damp)
	g, step := g0*0.35, (g1-g0)*0.35/float32(len(in))
	var loud float32
	for i, x := range in {
		var v [8]float32
		var sum float32
		for j := range v {
			e.low[j] += pass * (e.line[j][e.at[j]] - e.low[j])
			v[j] = e.low[j] * e.back[j]
			sum += v[j]
		}
		sum = sum*0.25 - x - tiny
		for j := range v {
			e.line[j][e.at[j]] = v[j] - sum
			if e.at[j]++; e.at[j] == len(e.line[j]) {
				e.at[j] = 0
			}
		}
		l, r := v[0]+v[2]+v[4]+v[6], v[1]+v[3]+v[5]+v[7]
		loud = max(loud, abs(l), abs(r), abs(x))
		out[2*i] += l * g
		out[2*i+1] += r * g
		g += step
	}
	if loud > tooQuiet {
		e.quiet = 0
	} else if e.quiet < math.MaxInt32/2 {
		e.quiet += len(in)
	}
}

func abs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

// Echo gives a sound as it is heard in a room, ringing on after it. It is
// for sounds that bring their own room with them (Voice.Room), and takes
// a while: never call it on the audio thread.
func Echo(s *synth.Sound, r synth.Room) *synth.Sound {
	n := len(s.L) + int(r.Seconds*0.9*synth.Rate)
	e := newEcho(r)
	mono, wet := make([]float32, n), make([]float32, 2*n)
	for i, x := range s.L {
		if s.R != nil {
			x = (x + s.R[i]) / 2
		}
		mono[i] = x
	}
	e.add(mono, wet, float32(r.Wet), float32(r.Wet))
	out := &synth.Sound{L: make([]float32, n), R: make([]float32, n)}
	for i := range mono {
		out.L[i], out.R[i] = wet[2*i], wet[2*i+1]
		if i < len(s.L) {
			out.L[i] += s.L[i]
			if s.R != nil {
				out.R[i] += s.R[i]
			} else {
				out.R[i] += s.L[i]
			}
		}
	}
	for i := range min(n, synth.Rate/20) { // never cut the ring off
		g := float32(i) / (synth.Rate / 20)
		out.L[n-1-i] *= g
		out.R[n-1-i] *= g
	}
	return out
}
