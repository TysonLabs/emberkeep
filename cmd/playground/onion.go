package main

import (
	"fmt"

	"math"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/animcheck"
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
	ghostBody   = rl.NewColor(30, 140, 60, 255)  // the body's path on the ground: a blow's step (#235)
	// edgeOver marks a tick, and the readout, of a frame whose edge turns
	// further off the path than the checks file's limit (#220): yellow,
	// not the danger orange or red.
	edgeOver = rl.NewColor(236, 206, 20, 255)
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

// onionRange is the part of a playing the paths are drawn for (#220):
// from and to, in seconds from the start of the movement. Off draws the
// whole playing.
type onionRange struct {
	on       bool
	from, to float64
}

// onionRangeNamed reads -onion-range: two times in ms from the start, the
// first before the second, split by a comma. "" is no range.
func onionRangeNamed(s string) (onionRange, error) {
	if s == "" {
		return onionRange{}, nil
	}
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return onionRange{}, fmt.Errorf("-onion-range %q: give two times in ms, split by a comma, for example 220,410", s)
	}
	var ms [2]float64
	for i, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return onionRange{}, fmt.Errorf("-onion-range %q: %q is not a time in ms from 0", s, p)
		}
		ms[i] = v
	}
	if !(ms[1] > ms[0]) {
		return onionRange{}, fmt.Errorf("-onion-range %q: the second time must be after the first", s)
	}
	return onionRange{on: true, from: ms[0] / 1000, to: ms[1] / 1000}, nil
}

// String gives the range as the window shows it.
func (r onionRange) String() string {
	if !r.on {
		return ""
	}
	return fmt.Sprintf("%d-%d ms", int(math.Round(r.from*1000)), int(math.Round(r.to*1000)))
}

// clip gives the part of a playing, from start to end on the clock, that
// a range keeps, and whether any is left.
func (r onionRange) clip(start, end float64) (from, to float64, ok bool) {
	if !r.on {
		return start, end, true
	}
	from, to = math.Max(start, start+r.from), math.Min(end, start+r.to)
	return from, to, to > from+nearly
}

// onion is what onion skinning keeps: its mode, and the paths, worked out
// again only when what they trace changes.
type onion struct {
	mode int
	// span is the part of a playing the paths are drawn for; setting
	// says how far Shift N has gone in setting it in the window: 0 not,
	// 1 the start is set.
	span    onionRange
	setting int
	// edge and edgeFirst are the edge against the path at the moment
	// shown, in third person and in first person, while paths show.
	edge, edgeFirst edgeAngle
	for_            onionKey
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
	body  []rl.Vector3    // the feet, on the ground: where a blow's step carries the body (#235)
	ticks [][2]rl.Vector3 // the blade's edge, from the tip, every edgeEvery
	// angles are the edge against the path at each tick.
	angles []edgeAngle
}

// reset empties the paths, keeping their room.
func (p *paths) reset() {
	p.main, p.off, p.fist, p.body, p.ticks, p.angles = p.main[:0], p.off[:0], p.fist[:0], p.body[:0], p.ticks[:0], p.angles[:0]
}

// edgeAngle is how far the blade's edge turns off the way the tip
// travels at a moment (#220), in degrees from 0, the edge leading, to 180,
// the back of the blade leading. still says the tip hardly moves, so
// there is no way of travel and no angle; ok is false with no blade.
type edgeAngle struct {
	deg       float64
	still, ok bool
}

// over reports whether the angle is past the checks file's limit.
func (e edgeAngle) over() bool {
	return e.ok && !e.still && e.deg > animcheck.Current().EdgeLimit
}

// words gives the angle as the window and -check say it.
func (e edgeAngle) words() string {
	switch {
	case !e.ok:
		return ""
	case e.still:
		return "edge vs path: still"
	case e.over():
		return fmt.Sprintf("edge vs path: %.0f° (over %.0f°)", e.deg, animcheck.Current().EdgeLimit)
	}
	return fmt.Sprintf("edge vs path: %.0f°", e.deg)
}

// edgeStep is how far either side of a moment the tip's way of travel is
// taken from, in seconds.
const edgeStep = 1.0 / 240

// edgeVsPath gives the angle between a blade's edge and the way its tip
// travels, from where the tip is dt seconds apart: before and after.
func edgeVsPath(edge, before, after [3]float64, dt float64) edgeAngle {
	var way [3]float64
	var n, en, dot float64
	for k := range way {
		way[k] = after[k] - before[k]
		n += way[k] * way[k]
		en += edge[k] * edge[k]
		dot += way[k] * edge[k]
	}
	n = math.Sqrt(n)
	if !(dt > 0) || n/dt < animcheck.Current().Still || en == 0 {
		return edgeAngle{still: true, ok: true}
	}
	c := max(-1, min(1, dot/(n*math.Sqrt(en))))
	return edgeAngle{deg: math.Acos(c) * 180 / math.Pi, ok: true}
}

// edgeAt gives the edge against the path at a time of a playing from one
// time to another, from a tracer.
func edgeAt(at tracer, t, from, to float64) edgeAngle {
	_, edge, _, _, ok := at(t)
	if !ok {
		return edgeAngle{}
	}
	a, b := math.Max(from, t-edgeStep), math.Min(to, t+edgeStep)
	before, _, _, _, _ := at(a)
	after, _, _, _, _ := at(b)
	return edgeVsPath(edge, before, after, b-a)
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
			p.angles = append(p.angles, edgeAt(at, t, from, to))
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

// traceBody fills the body's path: where the feet are on the ground
// through a playing, as the blows' forward steps carry them (#235). A
// playing with no step leaves it empty.
func (p *paths) traceBody(from, to float64, c *clip) {
	p.body = p.body[:0]
	moved := false
	for t := from; ; t += pathStep {
		t = math.Min(t, to)
		b := c.at(t).body
		moved = moved || b != [2]float64{}
		p.body = append(p.body, rl.NewVector3(float32(b[0]), bodyPathLift, float32(b[1])))
		if t >= to-nearly {
			break
		}
	}
	if !moved {
		p.body = p.body[:0]
	}
}

// bodyPathLift is how far above the ground the body's path is drawn, so
// the ground does not hide it.
const bodyPathLift = 0.02

// bodyPathWidth is half the width of the body's path, in blocks.
const bodyPathWidth = 0.025

// draw draws the paths and the ticks, inside a 3D mode.
func (p *paths) draw() {
	// The body's path is short, on the ground and under the feet: a thick
	// line, with a dot where each blow's step ends.
	for k := 1; k < len(p.body); k++ {
		rl.DrawCylinderEx(p.body[k-1], p.body[k], bodyPathWidth, bodyPathWidth, 6, ghostBody)
	}
	if n := len(p.body); n > 0 {
		rl.DrawSphere(p.body[0], 2*bodyPathWidth, ghostBody)
		rl.DrawSphere(p.body[n-1], 2*bodyPathWidth, ghostBody)
	}
	for i, path := range [][]rl.Vector3{p.main, p.off, p.fist} {
		c := []rl.Color{ghostBefore, ghostAfter, ghostFist}[i]
		for k := 1; k < len(path); k++ {
			rl.DrawLine3D(path[k-1], path[k], c)
		}
	}
	for i, t := range p.ticks {
		c := ghostEdge
		if i < len(p.angles) && p.angles[i].over() {
			c = edgeOver
		}
		rl.DrawLine3D(t[0], t[1], c)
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
	span       onionRange
	limit      float64 // the checks file's edge limit, which colours the ticks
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

// setOnionRange is Shift N (#220): the first press starts the paths'
// range at the moment shown, the second ends it there, and the third
// shows the whole playing again.
func (v *viewer) setOnionRange() {
	start, end := v.playing()
	at := math.Max(0, math.Min(v.clock, end)-start)
	switch {
	case v.onion.setting == 0 && !v.onion.span.on:
		v.onion.span, v.onion.setting = onionRange{from: at, to: at}, 1
	case v.onion.setting == 1:
		from := v.onion.span.from
		if at < from {
			from, at = at, from
		}
		v.onion.setting = 0
		if at > from+nearly {
			v.onion.span = onionRange{on: true, from: from, to: at}
		} else {
			v.onion.span = onionRange{}
		}
	default:
		v.onion.span, v.onion.setting = onionRange{}, 0
	}
}

// onionRangeWords says the paths' range, for the window's second line.
func (v *viewer) onionRangeWords() string {
	switch {
	case v.onion.setting == 1:
		return fmt.Sprintf(" from %d ms (Shift N at the end)", int(math.Round(v.onion.span.from*1000)))
	case v.onion.span.on:
		return " " + v.onion.span.String()
	}
	return ""
}

// traced gives the part of the playing the paths are drawn for: the
// whole playing, or the part the range keeps.
func (v *viewer) traced() (from, to float64, ok bool) {
	start, end := v.playing()
	return v.onion.span.clip(start, end)
}

// thirdTracer gives where a playing's points are at each time, in third
// person.
func (v *viewer) thirdTracer(who *figure.Figure) tracer {
	return func(t float64) (tip, edge, off, fist [3]float64, ok bool) {
		g := v.ghostAt(who, t)
		tip, edge, ok = g.Blade()
		if !ok {
			tip = g.Tip(figure.MainHand)
		}
		return tip, edge, g.Tip(figure.OffHand), g.Fist(figure.MainHand), ok
	}
}

// ghostAt gives the character as it is at a time of the clock.
func (v *viewer) ghostAt(who *figure.Figure, t float64) figure.Figure {
	g := *who
	mo := v.clip.at(t)
	g.Pose = mo.anim.Pose()
	g.Yaw = float32(mo.anim.Facing())
	g.X, g.Z = float32(mo.body[0]), float32(mo.body[1])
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
	start, _ := v.playing()
	from, to, ok := v.traced()
	key := onionKey{c: v.clip, start: start, model: who.Model, main: who.Main, off: who.Off, fp: v.posed.on && v.posed.fp, span: v.onion.span, limit: animcheck.Current().EdgeLimit}
	if key == v.onion.for_ && v.onion.main != nil {
		return
	}
	v.onion.for_ = key
	if !ok {
		v.onion.paths.reset()
		v.onion.keys = nil
		return
	}
	v.onion.paths.trace(from, to, v.thirdTracer(who))
	v.onion.paths.traceBody(from, to, v.clip)
	v.onion.keys = nil
	for _, k := range v.onionKeys() {
		if k >= from-nearly && k <= to+nearly {
			v.onion.keys = append(v.onion.keys, k)
		}
	}
}

// edgeNow gives the edge against the path at the moment shown, in third
// person; ok is false outside the playing or with no blade.
func (v *viewer) edgeNow(who *figure.Figure) edgeAngle {
	from, to := v.playing()
	if v.clock < from-nearly || v.clock > to+nearly {
		return edgeAngle{}
	}
	return edgeAt(v.thirdTracer(who), v.clock, from, to)
}

// traceFirst works out the paths as the first-person view shows them,
// when what they trace has changed: the viewmodel at each time, as
// firstAt places it, with the bob and the sway of that time.
func (v *viewer) traceFirst(who *figure.Figure, firstAt func(p pose.Pose, off pose.Offsets, g pose.Gait) *figure.FirstPerson) {
	start, _ := v.playing()
	from, to, ok := v.traced()
	camera := firstAt(pose.Pose{}, pose.NoOffsets, pose.Gait{})
	key := onionKey{
		c: v.clip, start: start, model: who.Model, main: who.Main, off: who.Off,
		fp: true, reduced: v.fx.reduced, yaw: camera.Yaw, pitch: camera.Pitch,
		span: v.onion.span, limit: animcheck.Current().EdgeLimit,
	}
	if key == v.onion.fpFor && v.onion.fp.main != nil {
		return
	}
	v.onion.fpFor = key
	if !ok {
		v.onion.fp.reset()
		return
	}
	v.onion.fp.trace(from, to, v.firstTracer(firstAt))
}

// firstTracer gives where a playing's points are at each time, as the
// first-person view shows them: the viewmodel at each time, as firstAt
// places it, with the bob and the sway of that time.
func (v *viewer) firstTracer(firstAt func(p pose.Pose, off pose.Offsets, g pose.Gait) *figure.FirstPerson) tracer {
	return func(t float64) (tip, edge, off, fist [3]float64, ok bool) {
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
	}
}

// edgeNowFirst gives the edge against the path at the moment shown, as
// the first-person view shows it.
func (v *viewer) edgeNowFirst(firstAt func(p pose.Pose, off pose.Offsets, g pose.Gait) *figure.FirstPerson) edgeAngle {
	from, to := v.playing()
	if v.clock < from-nearly || v.clock > to+nearly {
		return edgeAngle{}
	}
	return edgeAt(v.firstTracer(firstAt), v.clock, from, to)
}

// drawFirstOnion draws the paths over the first-person view, inside its
// 3D mode, while the onion skin shows paths. The keys' ghosts are drawn
// in third person only.
func (v *viewer) drawFirstOnion(who *figure.Figure, firstAt func(p pose.Pose, off pose.Offsets, g pose.Gait) *figure.FirstPerson) {
	if v.onion.mode != onionPath || v.clip == nil || who.Model.Kind != nil {
		v.onion.edgeFirst = edgeAngle{}
		return
	}
	v.traceFirst(who, firstAt)
	v.onion.edgeFirst = v.edgeNowFirst(firstAt)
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
	if v.onion.mode != onionPath {
		v.onion.edge = edgeAngle{}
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
		v.onion.edge = v.edgeNow(who)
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
