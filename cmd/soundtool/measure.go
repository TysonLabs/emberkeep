package main

import (
	"math"
	"math/bits"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

// numbers is what can be said of a sound without ears.
type numbers struct {
	seconds  float64
	peak     float64 // dBFS, of the samples
	truePeak float64 // dBFS, of the wave between them
	loud     float64 // LUFS, of its loudest 400 ms
	mean     float64 // DC: how far it stands off the middle, over a second at least
	start    float64 // the step it starts with, and ends with, of its peak
	end      float64
	seam     float64 // for a loop: the step at the seam, in times of its largest others
	lead     float64 // seconds before it is heard
	tail     float64 // seconds of silence at its end
	bright   float64 // Hz: half of its power is below
}

func db(v float64) float64 { return 20 * math.Log10(math.Max(v, 1e-9)) }

func ears(s *synth.Sound) [][]float32 {
	if s.R == nil {
		return [][]float32{s.L}
	}
	return [][]float32{s.L, s.R}
}

func measure(s *synth.Sound) numbers {
	n := numbers{seconds: s.Seconds(), lead: s.Seconds(), tail: s.Seconds(), loud: loudness(s), bright: middle(s)}
	top, between := 0.0, 0.0
	for _, e := range ears(s) {
		for _, v := range e {
			top = math.Max(top, math.Abs(float64(v)))
		}
		between = math.Max(between, truePeak(e))
	}
	n.peak, n.truePeak = db(top), db(math.Max(top, between))
	if top == 0 {
		return n
	}
	for _, e := range ears(s) {
		sum, last := 0.0, len(e)-1
		first, final := -1, 0
		steps := make([]float64, 0, len(e))
		for i, v := range e {
			sum += float64(v)
			if math.Abs(float64(v)) > 0.001*top {
				if first < 0 {
					first = i
				}
				final = i
			}
			if i > 0 {
				steps = append(steps, math.Abs(float64(v-e[i-1])))
			}
		}
		// A short sound's few swings need not cancel: that is no DC.
		if mean := sum / float64(max(len(e), synth.Rate)); math.Abs(mean) > math.Abs(n.mean) {
			n.mean = mean
		}
		if first >= 0 {
			n.lead = math.Min(n.lead, float64(first)/synth.Rate)
			n.tail = math.Min(n.tail, float64(last-final)/synth.Rate)
		}
		n.start = math.Max(n.start, math.Abs(float64(e[0]))/top)
		n.end = math.Max(n.end, math.Abs(float64(e[last]))/top)
		if s.Loop && len(steps) > 100 {
			slices.Sort(steps)
			usual := math.Max(steps[len(steps)*999/1000], 0.001*top)
			n.seam = math.Max(n.seam, math.Abs(float64(e[0]-e[last]))/usual)
		}
	}
	return n
}

// truePeak is the highest the wave goes between samples, looked for at
// three places between each two of the louder ones.
func truePeak(e []float32) float64 {
	const reach = 12
	var part [3][2 * reach]float64
	for p := range part {
		for k := range part[p] {
			x := float64(k-reach+1) - float64(p+1)/4
			w := x / (reach + 0.5) * math.Pi
			part[p][k] = math.Sin(math.Pi*x) / (math.Pi * x) * (0.42 + 0.5*math.Cos(w) + 0.08*math.Cos(2*w))
		}
	}
	top := 0.0
	for i := 0; i+1 < len(e); i++ {
		if math.Max(math.Abs(float64(e[i])), math.Abs(float64(e[i+1]))) < 0.5 {
			continue
		}
		for p := range part {
			y := 0.0
			for k, c := range part[p] {
				if j := i + k - reach + 1; j >= 0 && j < len(e) {
					y += c * float64(e[j])
				}
			}
			top = math.Max(top, math.Abs(y))
		}
	}
	return top
}

// loudness is a sound's loudest 400 ms as the ear weighs pitches (ITU-R
// BS.1770), in LUFS. A sound of one ear is heard with both.
func loudness(s *synth.Sound) float64 {
	const window, hop = synth.Rate * 4 / 10, synth.Rate / 10
	sums := make([]float64, len(s.L)/hop+1)
	for _, e := range ears(s) {
		weigh := 2.0
		if s.R != nil {
			weigh = 1
		}
		var a1, a2, b1, b2 float64
		for i, v := range e {
			// a shelf for the head, then a high-pass
			x := float64(v)
			w := x + 1.69065929318241*a1 - 0.73248077421585*a2
			x = 1.53512485958697*w - 2.69169618940638*a1 + 1.19839281085285*a2
			a1, a2 = w, a1
			w = x + 1.99004745483398*b1 - 0.99007225036621*b2
			x = w - 2*b1 + b2
			b1, b2 = w, b1
			sums[i/hop] += weigh * x * x
		}
	}
	most := 0.0
	for i := range sums {
		sum := 0.0
		for _, v := range sums[i:min(i+4, len(sums))] {
			sum += v
		}
		most = math.Max(most, sum)
	}
	return -0.691 + 10*math.Log10(math.Max(most/window, 1e-12))
}

// both gives the two ears added, as a sound with a place is heard.
func both(s *synth.Sound) []float32 {
	if s.R == nil {
		return s.L
	}
	out := make([]float32, len(s.L))
	for i := range out {
		out[i] = (s.L[i] + s.R[i]) / 2
	}
	return out
}

const fftSize = 2048

// spectrum gives the power of fftSize samples round a place in a sound, in
// fftSize/2 even steps up to half its rate.
func spectrum(e []float32, middle int) []float64 {
	a := make([]complex128, fftSize)
	for i := range a {
		if j := middle - fftSize/2 + i; j >= 0 && j < len(e) {
			w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/fftSize)
			a[bits.Reverse32(uint32(i))>>(32-11)] = complex(w*float64(e[j]), 0)
		}
	}
	for n := 2; n <= fftSize; n *= 2 {
		sin, cos := math.Sincos(-2 * math.Pi / float64(n))
		turn := complex(cos, sin)
		for at := 0; at < fftSize; at += n {
			w := complex(1, 0)
			for i := at; i < at+n/2; i++ {
				x, y := a[i], a[i+n/2]*w
				a[i], a[i+n/2] = x+y, x-y
				w *= turn
			}
		}
	}
	out := make([]float64, fftSize/2)
	for i := range out {
		out[i] = (real(a[i])*real(a[i]) + imag(a[i])*imag(a[i])) / (fftSize * fftSize / 16)
	}
	return out
}

const binHz = float64(synth.Rate) / fftSize

// middle is the pitch that has half of a sound's power below it.
func middle(s *synth.Sound) float64 {
	e, sum, all := both(s), make([]float64, fftSize/2), 0.0
	for at := 0; at < len(e); at += fftSize / 2 {
		for i, p := range spectrum(e, at) {
			sum[i] += p
			all += p
		}
	}
	half := 0.0
	for i, p := range sum {
		if half += p; half > all/2 {
			return float64(i) * binHz
		}
	}
	return 0
}

// The picture of a sound that two are compared by: half octaves by 40 ms.
const (
	likeBands = 17
	likeStep  = synth.Rate / 25
)

func likeness(s *synth.Sound) [][likeBands]float64 {
	e := both(s)
	var out [][likeBands]float64
	for at := 0; at < len(e); at += likeStep {
		var row [likeBands]float64
		for _, shift := range [2]int{likeStep / 4, likeStep * 3 / 4} {
			for i, p := range spectrum(e, at+shift) {
				b := int(math.Floor(2 * math.Log2(math.Max(1, float64(i))*binHz/60)))
				if b >= 0 && b < likeBands {
					row[b] += p / 2
				}
			}
		}
		out = append(out, row)
	}
	return out
}

// apart says how different two sounds are: the mean difference in dB of
// what is heard of them, the loud parts counting most. The same sound is
// 0 apart, and another take of the same noise about 1 to 2.
func apart(a, b [][likeBands]float64) float64 {
	top := 1e-12
	for _, s := range [][][likeBands]float64{a, b} {
		for _, row := range s {
			for _, p := range row {
				top = math.Max(top, p)
			}
		}
	}
	floor := top * 1e-6
	sum, weigh := 0.0, 0.0
	for i := range max(len(a), len(b)) {
		var x, y [likeBands]float64
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		for k := range x {
			w := math.Sqrt(math.Max(x[k], y[k]) / top)
			if w < 0.01 {
				continue
			}
			sum += w * math.Abs(10*math.Log10((x[k]+floor)/(y[k]+floor)))
			weigh += w
		}
	}
	return sum / math.Max(weigh, 1e-9)
}
