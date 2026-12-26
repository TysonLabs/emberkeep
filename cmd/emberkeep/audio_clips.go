package main

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The sounds a creature's clips start (#639, docs/audio.md, "Sounds in a
// clip"): its attack's, its flinch's and its fall's, at their marks. They
// follow the times the body is drawn by. A mark that names what the game
// plays by itself at that moment (creatures.<folder>_windup and the like)
// is left out, so nothing is heard twice.

// clipSound is one playing of a creature's clip, as it is heard.
type clipSound struct {
	marks []pose.SoundMark // those still to come, At in server seconds
	loops []audio.Handle   // those that sound until the clip is over
	ends  float64          // when it is over, in server seconds
}

// clipLoopFade is how long a looping sound takes to end with its clip.
const clipLoopFade = 0.1

// newClipSound gives a playing of a clip. when gives the server's time of
// a moment of the clip, and own are the events the game plays itself.
func newClipSound(c *creature.Clip, when func(at float64) float64, own ...string) *clipSound {
	p := &clipSound{ends: when(c.Length())}
	for _, m := range c.Sounds {
		if !slices.Contains(own, m.Sound) {
			p.marks = append(p.marks, pose.SoundMark{At: when(m.At), Sound: m.Sound})
		}
	}
	return p
}

// goesOn starts every mark that has come by now, each once however long
// the frame was. One long gone is not heard (audio.Late).
func (p *clipSound) goesOn(d *director, g *game, at [3]float64, now float64) {
	if p == nil {
		return
	}
	for len(p.marks) > 0 && p.marks[0].At <= now {
		m := p.marks[0]
		p.marks = p.marks[1:]
		h := d.stamped(g, m.Sound, at, m.At)
		if e := audio.Built().Events[m.Sound]; h != 0 && e != nil && e.Loop {
			p.loops = append(p.loops, h)
		}
	}
	for _, h := range p.loops {
		d.out.Move(h, at)
	}
	if now >= p.ends {
		p.stop(d)
	}
}

// stop ends a playing: no more marks, and its loops fade.
func (p *clipSound) stop(d *director) {
	if p == nil {
		return
	}
	for _, h := range p.loops {
		d.out.End(h, clipLoopFade)
	}
	p.marks, p.loops = nil, nil
}

// clipSounds hears the clips a creature plays. name is what its own sounds
// begin with.
func (d *director) clipSounds(g *game, name string, s *beastSound, b *beast, now float64) {
	if b.kind == nil {
		return
	}
	// What was going comes to its marks first, as the frame may have been
	// long and the next clip already going. A cancelled attack's and a
	// defeated creature's do not.
	if w := s.clipOf; w != nil && (w.ended || b.fading) {
		s.attack.stop(d)
	}
	s.attack.goesOn(d, g, s.at, now)
	if w := b.wind; w != nil && w != s.clipOf && !w.ended && !b.fading {
		s.attack.stop(d)
		s.clipOf, s.attack = w, nil
		if _, clip := b.kind.Played(w.attack); clip != nil {
			windup, strike := attackSounds(name, w)
			s.attack = newClipSound(clip, func(at float64) float64 { return w.start + min(b.kind.SinceAt(w.timing(), at), w.end()) },
				windup, strike, name+"_splat")
			s.attack.goesOn(d, g, s.at, now)
		}
	}
	if b.flinchAt != s.flinchAt {
		if b.flinchAt != 0 { // else it was lost to a wind-up or a defeat
			s.flinch.goesOn(d, g, s.at, min(now, g.sclock.server(b.flinchAt)))
		}
		s.flinch.stop(d)
		s.flinchAt, s.flinch = b.flinchAt, nil
		if c := b.kind.HurtClip(); c != nil && b.flinchAt != 0 {
			from := g.sclock.server(b.flinchAt)
			s.flinch = newClipSound(c, func(at float64) float64 { return from + at*creature.FlinchTime/c.Length() }, name+"_hurt")
		}
	}
	s.flinch.goesOn(d, g, s.at, now)
	if b.fading && b.death != nil && s.fall == nil {
		s.fall = newClipSound(b.death, func(at float64) float64 { return b.fadeAt + at }, name+"_defeat")
	}
	s.fall.goesOn(d, g, s.at, now)
}

// clipsGone ends the clips of a creature that is gone. Its fall may have
// come to its last marks in the frame it went.
func (d *director) clipsGone(g *game, s *beastSound, now float64) {
	s.fall.goesOn(d, g, s.at, now)
	s.fall.stop(d)
	s.flinch.stop(d)
	s.attack.stop(d)
}
