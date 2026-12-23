package synth

import (
	"fmt"
	"math"
)

// New gives the maker of a bank's sounds. It keeps nothing between two
// sounds: audio.Library keeps the finished ones. The bank must not change
// while it is in use.
func New(b Bank) Maker { return maker{b} }

type maker struct{ bank Bank }

func (m maker) Make(recipe string, variation int) (*Sound, error) {
	if variation < 0 {
		return nil, fmt.Errorf("%s: variation %d: the first is 0", recipe, variation)
	}
	if err := m.bank.Check(recipe); err != nil {
		return nil, err
	}
	r := m.bank[recipe]
	p := (&making{bank: m.bank, variation: variation, done: map[string]pair{}}).recipe(recipe)
	s := &Sound{L: p.l.samples(), Loop: r.Loop != nil}
	if p.r != nil {
		s.R = p.r.samples()
	}
	return s, nil
}

// samples are what a finished sound holds.
func (b buf) samples() []float32 {
	out := make([]float32, len(b))
	for i, v := range b {
		out[i] = float32(v)
	}
	return out
}

// pair is a sound in the making. r is nil when both ears hear the same.
type pair struct{ l, r buf }

func (p *pair) ears() []buf {
	if p.r == nil {
		return []buf{p.l}
	}
	return []buf{p.l, p.r}
}

func (p *pair) top() float64 { return math.Max(p.l.top(), p.r.top()) }

func (p *pair) wide() {
	if p.r == nil {
		p.r = append(make(buf, 0, cap(p.l)), p.l...)
	}
}

// fit makes it count samples long.
func (p *pair) fit(count int) {
	fit := func(b buf) buf {
		if count <= len(b) {
			return b[:count]
		}
		return append(b, make(buf, count-len(b))...)
	}
	p.l = fit(p.l)
	if p.r != nil {
		p.r = fit(p.r)
	}
}

// add lays a layer's sound over this one, from sample at on.
func (p *pair) add(o pair, at int, gain, pan float64) {
	if o.r != nil || pan != 0 {
		p.wide()
	}
	if n := at + len(o.l); n > len(p.l) {
		p.fit(n)
	}
	// The two ears together are as loud wherever a layer sits, and one in
	// the middle is as loud as in a sound with one ear.
	l, r := gain, gain
	if pan != 0 {
		a := (pan + 1) * math.Pi / 4
		l, r = gain*math.Sqrt2*math.Cos(a), gain*math.Sqrt2*math.Sin(a)
	}
	for i, v := range o.l {
		p.l[at+i] += v * l
	}
	if p.r == nil {
		return
	}
	from := o.r
	if from == nil {
		from = o.l
	}
	for i, v := range from {
		p.r[at+i] += v * r
	}
}

// making is one call of Make.
type making struct {
	bank      Bank
	variation int
	done      map[string]pair // recipes used as layers: a drum is made once
}

// change is what a variation draws: pitch and loudness as ratios.
type change struct{ pitch, gain float64 }

func (m *making) draw(v *Vary, r *random) change {
	c := change{1, 1}
	if m.variation == 0 || v == nil {
		return c
	}
	c.pitch = math.Pow(2, r.side()*v.Semitones/12)
	c.gain = 1 + r.side()*v.Gain
	return c
}

func (m *making) recipe(name string) pair {
	if p, ok := m.done[name]; ok {
		return p
	}
	r := m.bank[name]
	// The whole's own numbers come after the last layer's.
	whole := m.draw(r.Vary, split(LayerSeed(r.Seed, m.variation, MaxLayers), 0))
	var out pair
	for i := range r.Layers {
		m.layer(&out, r, i, whole.pitch)
	}
	ears := out.ears()
	if r.Drive > 0 {
		for _, b := range ears {
			b.drive(r.Drive)
		}
	}
	if r.Room != nil {
		out.room(r.Room)
	}
	length := samples(r.LengthMS / 1000)
	switch {
	case r.Loop != nil && r.Loop.Ring:
		out.ring(length)
	case r.Loop != nil:
		out.fit(length)
		out.cross(samples(r.Loop.CrossMS / 1000))
	case length > 0:
		out.fit(min(length, len(out.l)))
	default:
		out.trim()
	}
	peak := math.Min(r.Peak*whole.gain, 0.89)
	if top := out.top(); top > 0 {
		for _, b := range out.ears() {
			b.gain(peak / top)
		}
	}
	if r.Loop == nil {
		fade := r.FadeOutMS
		if fade == 0 {
			fade = 30
		}
		for _, b := range out.ears() {
			b.fadeEnd(samples(fade / 1000))
		}
	}
	m.done[name] = out
	return out
}

// layer makes one layer, once for each of its notes, and lays it over out.
func (m *making) layer(out *pair, r *Recipe, i int, tune float64) {
	l := &r.Layers[i]
	seed := LayerSeed(r.Seed, m.variation, i)
	luck := split(seed, 0)
	own := m.draw(l.Vary, luck)
	tune *= own.pitch
	play := func(j int, at, seconds, note float64) {
		if m.variation > 0 && l.Vary != nil {
			at += luck.side() * l.Vary.AtMS / 1000
		}
		// Each note has its own random numbers, so that one more note
		// leaves the others as they were.
		p := m.sound(l, split(seed, j+1), seconds, note, tune)
		out.add(p, max(0, samples(at)), l.Gain*own.gain, l.Pan)
	}
	if l.Notes == nil {
		play(0, l.AtMS/1000, l.LengthMS/1000, -1)
		return
	}
	beat := 60 / r.BPM
	for j, n := range l.Notes {
		seconds := n[2] * beat
		if seconds == 0 {
			seconds = l.LengthMS / 1000
		}
		play(j, l.AtMS/1000+n[1]*beat, seconds, n[0])
	}
}

// sound makes a layer once. seconds of 0 is as long as its maker says, and
// note below 0 is none.
func (m *making) sound(l *Layer, r *random, seconds, note, tune float64) pair {
	count := samples(seconds)
	pitch := func(hz float64) float64 {
		if note >= 0 {
			return NoteHz(note)
		}
		return hz
	}
	var p pair
	cut := false // it still sounds where it ends
	env := l.Envelope
	switch {
	case l.Noise != nil:
		p.l = l.Noise.make(r, count)
	case l.Tone != nil:
		times := tune
		if note >= 0 {
			times *= NoteHz(note)
		}
		p.l = l.Tone.make(count, seconds, times)
	case l.Struck != nil:
		p.l, cut = l.Struck.make(r, count, pitch(l.Struck.Hz), tune)
	case l.String != nil:
		p.l, cut = l.String.make(r, count, pitch(l.String.Hz)*tune)
	case l.Grains != nil:
		p.l = l.Grains.make(r, seconds, tune, env)
		env = nil
	case l.Voice != nil:
		p.l = l.Voice.make(r, pitch(l.Voice.Hz)*tune)
		cut = count > 0 && count < len(p.l)
	case l.Recipe != nil:
		speed := tune
		if l.Recipe.Speed != 0 {
			speed *= l.Recipe.Speed
		}
		if note >= 0 {
			speed *= math.Pow(2, (note-60)/12)
		}
		of := m.recipe(l.Recipe.Name)
		p.l = of.l.faster(speed)
		if of.r != nil {
			p.r = of.r.faster(speed)
		}
		cut = count > 0 && count < len(p.l)
	}
	if count > 0 && l.Grains == nil {
		p.fit(count)
	} else if seconds == 0 {
		seconds = float64(len(p.l)) / Rate
	}
	ears := p.ears()
	if l.Peak > 0 {
		if top := p.top(); top > 0 {
			for _, b := range ears {
				b.gain(l.Peak / top)
			}
		}
	}
	for _, b := range ears {
		if l.Drive > 0 {
			b.drive(l.Drive)
		}
		for i := range l.Filters {
			l.Filters[i].run(b, seconds, tune)
		}
	}
	env.shape(seconds, ears...)
	for _, b := range ears {
		switch {
		case cut: // a ring that is stopped dies away, it does not click
			b.fadeEnd(len(b) / 4)
		case l.Grains == nil:
			b.fadeEnd(min(samples(0.003), len(b)/4))
		}
	}
	return p
}

// room puts the sound in a space, and lets the space ring out.
func (p *pair) room(r *Room) {
	n := len(p.l)
	p.wide()
	p.fit(n + samples(r.Seconds))
	e := newEcho(r)
	for i := range p.l {
		l, r1 := e.tick(p.l[i], p.r[i])
		p.l[i] += l * r.Wet
		p.r[i] += r1 * r.Wet
	}
}

// ring lays all that sounds after count samples over the start, as often
// as it takes.
func (p *pair) ring(count int) {
	n := len(p.l)
	p.fit(max(n, count))
	for _, b := range p.ears() {
		for i := count; i < n; i++ {
			b[i%count] += b[i]
		}
	}
	p.fit(count)
}

// cross folds the last n samples over the first.
func (p *pair) cross(n int) {
	keep := len(p.l) - n
	for _, b := range p.ears() {
		for i := range n {
			in, out := math.Sincos(float64(i) / float64(n) * math.Pi / 2)
			b[i] = b[i]*in + b[keep+i]*out
		}
	}
	p.fit(keep)
}

// trim takes off the end what nobody hears: under -60 dB of the loudest.
func (p *pair) trim() {
	least := p.top() * 0.001
	n := len(p.l)
	for n > 1 && math.Abs(p.l[n-1]) <= least && (p.r == nil || math.Abs(p.r[n-1]) <= least) {
		n--
	}
	p.fit(n)
}
