package synth

import (
	"math"
	"strings"
)

// The four strongest pitches of the throat in each vowel.
var vowels = map[rune][4]float64{
	'a': {760, 1250, 2550, 3500}, 'e': {500, 1850, 2550, 3500}, 'i': {310, 2250, 3000, 3600},
	'o': {470, 850, 2450, 3400}, 'u': {340, 900, 2250, 3300}, 'y': {340, 2000, 2700, 3500},
}

type sayKind int

const (
	sayVowel sayKind = iota
	sayGlide
	sayHum
	sayStop
	sayHiss
	sayRest
)

// said is one letter's part of the voice.
type said struct {
	kind    sayKind
	throat  [4]float64
	seconds float64
	loud    float64
}

// letters turns made-up letters into parts. A letter written twice is one.
func (v *Voice) letters(r *random) []said {
	var out []said
	add := func(kind sayKind, throat [4]float64, seconds, loud float64) {
		out = append(out, said{kind, throat, seconds / v.Rate, loud})
	}
	words := strings.Fields(v.Say)
	for w, word := range words {
		var prev rune
		for _, c := range word {
			throat, vowel := vowels[c]
			_, after := vowels[prev]
			switch {
			case vowel && !after:
				add(sayVowel, throat, 0.085+0.045*r.share(), 1)
			case vowel: // the second of a pair bends the first
				add(sayGlide, throat, 0.05, 0.9)
			case c == prev:
			case strings.ContainsRune("ptkbdgcqx", c):
				add(sayStop, vowels['e'], 0.045, 0)
			case strings.ContainsRune("sfzhj", c):
				add(sayHiss, vowels['i'], 0.05, 0)
			case strings.ContainsRune("mn", c):
				add(sayHum, [4]float64{270, 1100, 2100, 3200}, 0.055, 0.55)
			case strings.ContainsRune("lrwv", c):
				add(sayGlide, [4]float64{380, 1050, 2200, 3300}, 0.045, 0.7)
			}
			prev = c
		}
		if w < len(words)-1 {
			add(sayRest, vowels['u'], 0.025, 0)
		}
	}
	return out
}

// make says the letters at a pitch: a buzz and some breath through a
// throat that moves from letter to letter.
func (v *Voice) make(r *random, hz float64) buf {
	parts := v.letters(r)
	const tail = 0.12 // the last part dies away in it
	long := 0.0
	for _, p := range parts {
		long += p.seconds
	}
	out := make(buf, 0, samples(long+tail)+len(parts))
	var throat [4]svf
	var hiss svf
	at := vowels['a']
	loud, turn, shake, below, breath, tune := 0.0, 0.0, 0.0, 0.0, 0.0, 0.0
	for pi, p := range parts {
		lift := 0.0
		if p.kind == sayVowel {
			lift = r.share()*2 - 0.9
		}
		n := samples(p.seconds)
		last := pi == len(parts)-1
		if last {
			n += samples(tail)
		}
		switch p.kind {
		case sayStop:
			hiss.set(1700*v.Tract, 1.2)
		case sayHiss:
			hiss.set(4300*math.Sqrt(v.Tract), 1.5)
		}
		for j := range n {
			t, x := float64(len(out))/Rate, float64(j)/float64(n)
			for m := range at {
				at[m] += (p.throat[m]*v.Tract - at[m]) * 0.0011 * v.Rate
			}
			if len(out)%step == 0 {
				for m := range throat {
					throat[m].set(at[m], 7+float64(m)*2)
				}
			}
			want := p.loud
			if last && x > 0.45 {
				want = 0
			}
			loud += (want - loud) * 0.0028 * math.Sqrt(v.Rate)
			tune += (lift - tune) * 0.0006 * v.Rate
			if len(out)%200 == 0 {
				shake = r.bell()
			}
			f := hz * (1.08 - 0.2*t/long) * math.Pow(2, tune*v.Semitones/12) *
				(1 + 0.012*v.Wobble*math.Sin(2*math.Pi*5.3*t) + 0.006*v.Rough*shake)
			turn += clamp(f, 0, Rate/4) / Rate
			if turn >= 1 {
				turn--
			}
			open := 0.0 // the voice's own pulse, rounded
			if turn < 0.6 {
				open = math.Sin(math.Pi*turn/0.6) * turn
			}
			air := r.side()
			src := (open - below) * 3.2
			below += (open - below) * 0.12
			breath += 0.22 * (air - breath) // breath is soft air, not hiss
			src = src*(1-v.Breath) + breath*v.Breath*0.6*(0.3+open)
			y := src * 0.12
			for m, w := range [4]float64{1, 0.62, 0.3, 0.16} {
				_, band, _ := throat[m].run(src)
				y += band * (7 + float64(m)*2) * w * 0.34
			}
			y *= loud
			switch {
			case p.kind == sayStop && x > 0.72:
				_, band, _ := hiss.run(air)
				y += band * 1.2 * 0.35 * (1 - x) * 3
			case p.kind == sayHiss:
				_, band, _ := hiss.run(air)
				y += band * 1.5 * 0.16 * math.Sin(math.Pi*x)
			}
			out = append(out, y)
		}
	}
	if top := out.top(); top > 0 {
		out.gain(0.8 / top)
	}
	out.drive(1.3)
	return out
}
