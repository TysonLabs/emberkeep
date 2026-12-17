package main

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/pose"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Onion skinning (N), for the arcs and the spacing of an action, in the
// third-person view: the poses at the key before and after the moment
// shown as ghost skeletons; or the paths the weapon's tip, the weapon
// fist and the shield trace through one playing, with a short tick for
// the blade's edge every frame and a ghost at each key. The first-person
// view shows the same paths and ticks as the viewmodel moves. See "Onion
// skinning" in docs/playground.md.

const (
	onionOff = iota
	onionKeys
	onionPath
	onionModes
)

var onionNames = [onionModes]string{"", "onion: keys", "onion: paths"}

var (
	ghostBefore = rl.NewColor(52, 138, 160, 255) // the key before, and the weapon's path
	ghostAfter  = rl.NewColor(214, 120, 40, 255) // the key after, and the shield's path
	ghostKey    = rl.NewColor(120, 120, 130, 255)
	ghostFist   = rl.NewColor(150, 60, 170, 255) // the weapon fist's path
	ghostEdge   = rl.NewColor(196, 40, 40, 255)  // the ticks of the blade's edge
)

// edgeTick is how long a tick of the blade's edge is, in blocks, and
// edgeEvery how far apart in time the ticks are: one a frame at 60 frames
// a second.
const (
	edgeTick  = 0.12
	edgeEvery = 1.0 / 60
)

// onionNamed gives the onion skin mode -onion names: "", keys or paths.
func onionNamed(name string) (int, error) {
	switch name {
	case "":
		return onionOff, nil
	case "keys":
		return onionKeys, nil
	case "paths":
		return onionPath, nil
	}
	return 0, fmt.Errorf("-onion is keys or paths, not %q", name)
}

// pathStep is how far apart in time the points of a path are.
const pathStep = 1.0 / 120

// onion is what onion skinning keeps: its mode, and the paths, worked out
// again only when what they trace changes.
type onion struct {
	mode int
	for_ onionKey
	paths
	keys []float64 // the clock's times of the keys in that playing
	// fp are the paths as the first-person view shows them.
	fpFor onionKey
	fp    paths
}

// paths are what a playing traces.
type paths struct {
	main  []rl.Vector3    // the weapon's tip, through one playing
	off   []rl.Vector3    // the shield's middle
	fist  []rl.Vector3    // the weapon fist's middle
	ticks [][2]rl.Vector3 // the blade's edge, from the tip, every edgeEvery
}

// reset empties the paths, keeping their room.
func (p *paths) reset() {
	p.main, p.off, p.fist, p.ticks = p.main[:0], p.off[:0], p.fist[:0], p.ticks[:0]
}

// tracer is where a playing's points are at a time: the weapon's tip and
// its edge (ok false with no weapon), the shield's middle and the weapon
// fist's.
type tracer func(t float64) (tip, edge, off, fist [3]float64, ok bool)

// trace fills the paths through a playing, from one time to another.
func (p *paths) trace(from, to float64, at tracer) {
	p.reset()
	vec := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
	nextTick := from
	add := func(t float64) {
		tip, edge, off, fist, ok := at(t)
		p.main = append(p.main, vec(tip))
		p.off = append(p.off, vec(off))
		p.fist = append(p.fist, vec(fist))
		if ok && t >= nextTick-nearly {
			end := tip
			for k := range end {
				end[k] += edge[k] * edgeTick
			}
			p.ticks = append(p.ticks, [2]rl.Vector3{vec(tip), vec(end)})
			nextTick += edgeEvery
		}
	}
	add(from)
	for t := from + pathStep; t < to-nearly; t += pathStep {
		add(t)
	}
	if to > from+nearly {
		add(to)
	}
}

// draw draws the paths and the ticks, inside a 3D mode.
func (p *paths) draw() {
	for i, path := range [][]rl.Vector3{p.main, p.off, p.fist} {
		c := []rl.Color{ghostBefore, ghostAfter, ghostFist}[i]
		for k := 1; k < len(path); k++ {
			rl.DrawLine3D(path[k-1], path[k], c)
		}
	}
	for _, t := range p.ticks {
		rl.DrawLine3D(t[0], t[1], ghostEdge)
	}
}

// onionKey is what the paths were worked out for. A change to a clip, or
// its undo, lays the movement out again as a new clip.
type onionKey struct {
	c          *clip
	start      float64
	model      *figure.Model
	main, off  *figure.Item
	fp         bool
	reduced    bool
	yaw, pitch float64
}

// playing gives the clock's times of one playing of the movement shown:
// the action to its end, or a loop or a stride once round.
func (v *viewer) playing() (from, to float64) {
	start, _ := v.clip.cycle(v.clock)
	if v.clip.m.Act != nil {
		return start, start + v.clip.phaseEnds()[2]
	}
	if l := v.clip.length(); l > 0 {
		return start, start + l
	}
	return start, start + 1
}

// ghostAt gives the character as it is at a time of the clock.
func (v *viewer) ghostAt(who *figure.Figure, t float64) figure.Figure {
	g := *who
	mo := v.clip.at(t)
	g.Pose = mo.anim.Pose()
	return g
}

// onionKeys gives the clock's times of the keys of the clip shown, in
// the playing at the time shown: the track posed (Tab), or the clip's own.
func (v *viewer) onionKeys() []float64 {
	a := v.clip.edited()
	if a == nil {
		return nil
	}
	var out []float64
	for _, k := range a.Track(v.posed.on && v.posed.fp).Keys() {
		out = append(out, v.clockAt(k.At))
	}
	return out
}

// keysAround gives the keys before and after the time shown, if any.
func keysAround(keys []float64, now float64) (before, after float64, hasBefore, hasAfter bool) {
	for _, k := range keys {
		switch {
		case k < now-nearly:
			before, hasBefore = k, true
		case k > now+nearly && !hasAfter:
			after, hasAfter = k, true
		}
	}
	return before, after, hasBefore, hasAfter
}

// tracePaths works out the paths, when what they trace has changed.
func (v *viewer) tracePaths(who *figure.Figure) {
	from, to := v.playing()
	key := onionKey{c: v.clip, start: from, model: who.Model, main: who.Main, off: who.Off, fp: v.posed.on && v.posed.fp}
	if key == v.onion.for_ && v.onion.main != nil {
		return
	}
	v.onion.for_ = key
	v.onion.paths.trace(from, to, func(t float64) (tip, edge, off, fist [3]float64, ok bool) {
		g := v.ghostAt(who, t)
		tip, edge, ok = g.Blade()
		if !ok {
			tip = g.Tip(figure.MainHand)
		}
		return tip, edge, g.Tip(figure.OffHand), g.Fist(figure.MainHand), ok
	})
	v.onion.keys = v.onionKeys()
}

// traceFirst works out the paths as the first-person view shows them,
// when what they trace has changed: the viewmodel at each time, as
// firstAt places it, with the bob and the sway of that time.
func (v *viewer) traceFirst(who *figure.Figure, firstAt func(p pose.Pose, off pose.Offsets, g pose.Gait) *figure.FirstPerson) {
	from, to := v.playing()
	camera := firstAt(pose.Pose{}, pose.NoOffsets, pose.Gait{})
	key := onionKey{
		c: v.clip, start: from, model: who.Model, main: who.Main, off: who.Off,
		fp: true, reduced: v.fx.reduced, yaw: camera.Yaw, pitch: camera.Pitch,
	}
	if key == v.onion.fpFor && v.onion.fp.main != nil {
		return
	}
	v.onion.fpFor = key
	v.onion.fp.trace(from, to, func(t float64) (tip, edge, off, fist [3]float64, ok bool) {
		mo := v.clip.at(t)
		p, o := mo.anim.FirstPerson()
		if v.fx.reduced {
			p, o = mo.anim.FirstPersonTravel(viewmodel.Tuned().Motion.ReducedTravel)
		}
		fp := firstAt(p, o, mo.anim.Gait())
		tip, edge, ok = fp.Blade()
		if !ok {
			tip = fp.Fist(figure.MainHand)
		}
		if c, held := fp.ItemCorners(figure.OffHand); held {
			for _, k := range c {
				for i := range off {
					off[i] += k[i] / 8
				}
			}
		} else {
			off = fp.Fist(figure.OffHand)
		}
		return tip, edge, off, fp.Fist(figure.MainHand), ok
	})
}

// drawFirstOnion draws the paths over the first-person view, inside its
// 3D mode, while the onion skin shows paths. The keys' ghosts are drawn
// in third person only.
func (v *viewer) drawFirstOnion(who *figure.Figure, firstAt func(p pose.Pose, off pose.Offsets, g pose.Gait) *figure.FirstPerson) {
	if v.onion.mode != onionPath || v.clip == nil || who.Model.Kind != nil {
		return
	}
	v.traceFirst(who, firstAt)
	rl.DrawRenderBatchActive()
	rl.DisableDepthTest()
	v.onion.fp.draw()
	rl.DrawRenderBatchActive()
	rl.EnableDepthTest()
}

// drawOnion draws the onion skin over the third-person view.
func (v *viewer) drawOnion(who *figure.Figure, lens rl.Camera3D) {
	if v.onion.mode != onionOff && who.Model.Kind != nil && v.beastClip() != nil {
		v.drawBeastOnion(who, lens)
		return
	}
	if v.onion.mode == onionOff || v.clip == nil || who.Model.Kind != nil {
		return
	}
	rl.BeginMode3D(lens)
	rl.DrawRenderBatchActive()
	rl.DisableDepthTest()
	switch v.onion.mode {
	case onionKeys:
		before, after, hb, ha := keysAround(v.onionKeys(), v.clock)
		if hb {
			g := v.ghostAt(who, before)
			drawGhost(&g, ghostBefore, 0.05)
		}
		if ha {
			g := v.ghostAt(who, after)
			drawGhost(&g, ghostAfter, 0.05)
		}
	case onionPath:
		v.tracePaths(who)
		v.onion.paths.draw()
		for _, k := range v.onion.keys {
			g := v.ghostAt(who, k)
			drawGhost(&g, ghostKey, 0.03)
			for i, slot := range []figure.Slot{figure.MainHand, figure.OffHand} {
				p := g.Tip(slot)
				rl.DrawSphere(rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])), 0.06, []rl.Color{ghostBefore, ghostAfter}[i])
			}
		}
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthTest()
	rl.EndMode3D()
}

// drawGhost draws a character's skeleton in one colour, inside a 3D mode.
func drawGhost(g *figure.Figure, c rl.Color, joint float32) {
	at := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
	for _, j := range g.Joints() {
		if !j.Root {
			rl.DrawLine3D(at(j.Parent), at(j.At), c)
		}
		rl.DrawSphere(at(j.At), joint, c)
	}
}

// beastGhostAt gives the creature as it is at a time of the clock.
func (v *viewer) beastGhostAt(who *figure.Figure, t float64) figure.Figure {
	g := *who
	s, lift, shift, side, squash := v.beastAt(t)
	g.Stance, g.Lift, g.X, g.Z, g.Squash = s, lift, float32(shift), float32(side), float32(squash)
	return g
}

// drawBeastOnion draws the onion skin of a creature's clip: the keys
// before and after the moment shown, or with paths a ghost at every key.
// A creature holds nothing, so it has no paths of a weapon or a shield.
func (v *viewer) drawBeastOnion(who *figure.Figure, lens rl.Camera3D) {
	rl.BeginMode3D(lens)
	rl.DrawRenderBatchActive()
	rl.DisableDepthTest()
	keys := v.beastKeyTimes()
	switch v.onion.mode {
	case onionKeys:
		before, after, hb, ha := keysAround(keys, v.clock)
		if hb {
			g := v.beastGhostAt(who, before)
			drawGhost(&g, ghostBefore, 0.05)
		}
		if ha {
			g := v.beastGhostAt(who, after)
			drawGhost(&g, ghostAfter, 0.05)
		}
	case onionPath:
		for _, k := range keys {
			g := v.beastGhostAt(who, k)
			drawGhost(&g, ghostKey, 0.03)
		}
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthTest()
	rl.EndMode3D()
}
