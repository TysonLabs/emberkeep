package main

import (
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// What the window draws over the stage to work on a movement: where the
// time is (in ms, the part of the action, and HIT on the hit's frame), a
// bar to drag through the time, and the character's skeleton. See issue
// #131 and "Working on a movement" in docs/playground.md.

// presetAngles are where keys 1 to 4 put the camera, in degrees round the
// character: in front, three-quarter, on its right, behind.
var presetAngles = [...]float64{0, 45, 90, 180}

var (
	boneInk  = rl.NewColor(255, 244, 220, 255) // a bone of the skeleton
	jointInk = rl.NewColor(217, 164, 65, 255)  // a joint
	hitInk   = rl.NewColor(214, 64, 40, 255)   // HIT, and the hit on the bar
	// edgeOverDark is edgeOver on the window's light ground, for the
	// readout of an edge past the limit: dark yellow, not orange or red.
	edgeOverDark = rl.NewColor(140, 110, 0, 255)
	// warnLight is a warning over the first-person view's dark ground.
	warnLight = rl.NewColor(255, 150, 140, 255)
	barBack   = rl.NewColor(205, 208, 212, 255)
	fpKeyInk  = rl.NewColor(52, 138, 160, 255) // a first-person key
	// The parts of an action on the bar: wind-up, strike, recovery, rest.
	partInk = [...]rl.Color{
		rl.NewColor(108, 142, 191, 255),
		rl.NewColor(217, 164, 65, 255),
		rl.NewColor(120, 160, 110, 255),
		rl.NewColor(170, 174, 180, 255),
	}
)

// The time bar, along the bottom of the window.
const (
	barMargin  = 12
	barTall    = 14
	barBelow   = 34  // from the bottom of the window to the top of the bar
	barGrab    = 8   // how far above and below the bar a press still takes it
	spanSteady = 4.0 // seconds the bar shows of a movement that does not start again
)

// barRect gives where the time bar is in a window of a size.
func barRect(w, h int) rl.Rectangle {
	return rl.NewRectangle(barMargin, float32(h-barBelow), float32(w-2*barMargin), barTall)
}

// span gives the stretch of time the bar shows: the playing the time is
// in, or the four seconds it is in, for a movement that does not start
// again.
func (v *viewer) span() (start, length float64) {
	if c := v.beastClip(); c != nil {
		start, _ = beastCycle(c, v.clock)
		return start, beastPeriod(c)
	}
	if v.clip.period > 0 {
		start, _ = v.clip.cycle(v.clock)
		return start, v.clip.length()
	}
	return math.Floor(v.clock/spanSteady+nearly) * spanSteady, spanSteady
}

// barTime gives the time at a place along the bar: from the start of the
// span to just before its end, so a press at the right end stays in the
// same playing.
func barTime(start, length float64, x, barX, barW float32) float64 {
	share := float64((x - barX) / barW)
	share = max(0, min(share, 1))
	return start + min(share*length, length-tick)
}

// scrub lets the time bar be pressed and dragged: the movement stops at
// the time under the pointer.
func (v *viewer) scrub() {
	if !v.timed() {
		v.scrubbing = false
		return
	}
	r := barRect(rl.GetScreenWidth(), rl.GetScreenHeight())
	at := rl.GetMousePosition()
	panel := 0
	if v.posed.on && !v.posed.typing {
		panel = panelShown(rl.GetScreenHeight(), len(v.posed.rows()))
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) && mouseTargetAt(rl.GetScreenWidth(), rl.GetScreenHeight(), at, panel, true) == mouseTimeline {
		v.scrubbing = true
	}
	if !rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		v.scrubbing = false
	}
	if v.scrubbing {
		start, length := v.span()
		v.jump(barTime(start, length, at.X, r.X, r.Width))
	}
}

// drawBar draws the time bar: the parts of the action in colour, a mark
// at each place the keys jump to, the hit in red, and where the time is.
func (v *viewer) drawBar() {
	if !v.timed() {
		return
	}
	r := barRect(rl.GetScreenWidth(), rl.GetScreenHeight())
	start, length := v.span()
	x := func(t float64) float32 { return r.X + r.Width*float32((t-start)/length) }
	rl.DrawRectangleRec(r, barBack)
	if c := v.beastClip(); c != nil {
		if !c.Loop {
			v.drawParts([]float64{c.WindUp, c.OpenEnd(), c.Length(), length}, start, x, r)
		}
		for _, m := range beastMarks(c) {
			rl.DrawRectangleRec(rl.NewRectangle(x(start+m)-1, r.Y-3, 2, r.Height+6), ink)
		}
		if c.Area != nil {
			rl.DrawRectangleRec(rl.NewRectangle(x(start+c.Hit)-2, r.Y-5, 4, r.Height+10), hitInk)
		}
		var keys []float64
		for _, k := range c.Keys {
			keys = append(keys, k.At)
		}
		_, _, now, editing := v.beastEditing()
		drawDiamonds(keys, now, editing, jointInk, r.Y-14, func(t float64) float32 { return x(start + t) })
	} else if a := v.clip.m.Act; a != nil {
		phaseEnds := v.clip.phaseEnds()
		v.drawParts([]float64{phaseEnds[0], phaseEnds[1], phaseEnds[2], length}, start, x, r)
		for _, m := range v.clip.marks() {
			rl.DrawRectangleRec(rl.NewRectangle(x(start+m)-1, r.Y-3, 2, r.Height+6), ink)
		}
		for _, h := range v.clip.hitTimes() {
			rl.DrawRectangleRec(rl.NewRectangle(x(start+h)-2, r.Y-5, 4, r.Height+10), hitInk)
		}
		v.drawKeyDiamonds(a, x, r)
	} else if st := v.clip.m.Stance; st != nil {
		for _, m := range v.clip.marks() {
			rl.DrawRectangleRec(rl.NewRectangle(x(start+m)-1, r.Y-3, 2, r.Height+6), ink)
		}
		v.drawKeyDiamonds(st, x, r)
	}
	now := x(v.clock)
	rl.DrawTriangle(rl.NewVector2(now, r.Y-2), rl.NewVector2(now-6, r.Y-10), rl.NewVector2(now+6, r.Y-10), ink)
	rl.DrawRectangleRec(rl.NewRectangle(now-1, r.Y-2, 2, r.Height+4), ink)
	ms := func(t float64) string { return fmt.Sprintf("%d ms", int(math.Round(t*1000))) }
	rl.DrawText(ms(0), int32(r.X), int32(r.Y+r.Height+3), 14, ink)
	end := ms(length)
	rl.DrawText(end, int32(r.X+r.Width)-rl.MeasureText(end, 14), int32(r.Y+r.Height+3), 14, ink)
}

// drawKeyDiamonds draws the keys of a clip as diamonds above the bar,
// later by the hold after the hit as the time line lays them out; the one
// at the time shown is larger.
func (v *viewer) drawKeyDiamonds(a *pose.Action, x func(float64) float32, r rl.Rectangle) {
	start, _ := v.span()
	_, now, editing := v.editing()
	hold := 0.0
	if !a.Loop {
		hold = v.clip.fx.hold(a)
	}
	// The clip's own keys, and under them its first-person keys: those of
	// the keys posed (Tab) are the larger.
	for row, keys := range [][]pose.Key{a.Keys, a.FP} {
		fp := row == 1
		c, y := jointInk, r.Y-14
		if fp {
			c, y = fpKeyInk, r.Y-28
		}
		var times []float64
		for _, k := range keys {
			times = append(times, k.At)
		}
		later := func(at float64) float32 {
			if hold > 0 && at > a.HitTime()+nearly {
				at += hold
			}
			return x(start + at)
		}
		drawDiamonds(times, now, editing && v.posed.fp == fp, c, y, later)
	}
}

// drawDiamonds draws keys at times as diamonds at a height, placed by x:
// larger while their clip is posed, and the one at the time posed larger
// still.
func drawDiamonds(keys []float64, now float64, posed bool, c rl.Color, y float32, x func(float64) float32) {
	for _, at := range keys {
		size := float32(4)
		if posed {
			size = 5
			if math.Abs(at-now) < 0.0005 {
				size = 8
			}
		}
		rl.DrawPoly(rl.NewVector2(x(at), y), 4, size, 0, c)
	}
}

// drawParts draws the parts of an action along the bar, each to its end:
// the wind-up, the strike, the recovery and the rest.
func (v *viewer) drawParts(ends []float64, start float64, x func(float64) float32, r rl.Rectangle) {
	from := 0.0
	for i, end := range ends {
		x0, x1 := x(start+from), x(start+end)
		rl.DrawRectangleRec(rl.NewRectangle(x0, r.Y, x1-x0, r.Height), partInk[i])
		from = end
	}
}

// readout draws, at the top right, where the time is: in ms from the start
// of the playing, the part of the action, and HIT on the frame the hit
// lands.
func (v *viewer) readout() {
	if v.posed.on {
		const size = 28
		right := int32(rl.GetScreenWidth()) - 16 - int32(panelWide) - 16
		rl.DrawText("POSING", right-rl.MeasureText("POSING", size), 12, size, jointInk)
		words := v.clipWords()
		for i, l := range words {
			col := ink
			if strings.HasPrefix(l, "warning") {
				col = warn // the telegraph rule's warning
			}
			rl.DrawText(l, right-rl.MeasureText(l, 18), int32(46+i*22), 18, col)
		}
		v.drawEditNotes(right, max(96, int32(46+len(words)*22+6)))
		return
	}
	notesRight := int32(rl.GetScreenWidth()) - 16
	if v.tune.on {
		notesRight -= panelWide + 16 // beside the settings' panel
	}
	v.drawEditNotes(notesRight, 96)
	if !v.timed() {
		return
	}
	var into float64
	if c := v.beastClip(); c != nil {
		_, into = beastCycle(c, v.clock)
	} else {
		_, into = v.clip.cycle(v.clock)
	}
	words := fmt.Sprintf("%d ms", int(math.Round(into*1000)))
	phase, hit := v.phase()
	if phase != "" {
		words += "   " + phase
	}
	const size = 28
	right := int32(rl.GetScreenWidth()) - 16
	if hit {
		w := rl.MeasureText("HIT", size)
		rl.DrawText("HIT", right-w, 12, size, hitInk)
		right -= w + 18
	}
	rl.DrawText(words, right-rl.MeasureText(words, size), 12, size, ink)
	if c := v.beastClip(); c != nil {
		// The telegraph rule, beside the time, while the clip plays.
		const small = 18
		var lines []string
		if rule := telegraphRule(c); rule != "" {
			lines = append(lines, rule)
		}
		if v.telegraph {
			lines = append(lines, "the hit as the game's ground telegraph (E)")
		}
		for i, l := range lines {
			col := ink
			if strings.HasPrefix(l, "warning") {
				col = warn
			}
			rl.DrawText(l, int32(rl.GetScreenWidth())-16-rl.MeasureText(l, small), int32(44+i*22), small, col)
		}
	} else if v.fx.on {
		fx := v.fx.describe()
		const small = 18
		rl.DrawText(fx, int32(rl.GetScreenWidth())-16-rl.MeasureText(fx, small), 44, small, ink)
	} else if v.fx.reduced && v.view != thirdView {
		const small, l = 18, "reduced motion, in first person"
		rl.DrawText(l, int32(rl.GetScreenWidth())-16-rl.MeasureText(l, small), 44, small, ink)
	}
}

// drawSkeleton draws the character's bones and joints over it, through
// whatever is in front, and the bones' names when names is set. The bone
// named mark, the one being set by hand, is marked in red.
func drawSkeleton(who *figure.Figure, lens rl.Camera3D, names bool, mark string) {
	joints := who.Joints()
	at := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
	rl.BeginMode3D(lens)
	rl.DrawRenderBatchActive()
	rl.DisableDepthTest()
	for _, j := range joints {
		if !j.Root {
			rl.DrawLine3D(at(j.Parent), at(j.At), boneInk)
		}
	}
	for _, j := range joints {
		c, r := jointInk, float32(0.045)
		if j.Name == mark {
			c, r = hitInk, 0.08 // the joint being set by hand
		}
		rl.DrawSphere(at(j.At), r, c)
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthTest()
	rl.EndMode3D()
	if !names {
		return
	}
	for _, j := range joints {
		p := rl.GetWorldToScreen(at(j.At), lens)
		rl.DrawText(j.Name, int32(p.X)+7, int32(p.Y)-7, 14, ink)
	}
}

// Foot marks (-feet, J): a ring on the ground under each ankle, green
// while the foot is planted and grey while it is free or steps, and how
// far it slid in the last frame, in 1/1000 of a block.
var (
	plantedInk = rl.NewColor(70, 160, 90, 255)
	freeInk    = rl.NewColor(150, 150, 150, 255)
)

// footMark is what drawFeet shows for one foot: where on the ground, its
// ink and its words.
type footMark struct {
	at    [3]float64
	ink   rl.Color
	words string
}

// footMarks gives the marks of the feet of a figure: right, then left.
func footMarks(who *figure.Figure, feet [2]pose.Foot) [2]footMark {
	var out [2]footMark
	place := rig.Shift(float64(who.X), float64(who.Y), float64(who.Z)).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: float64(who.Yaw)}))
	for side, f := range feet {
		at := place.Apply([3]float64{f.At[0], 0, f.At[2]})
		ink, state := freeInk, "free"
		if f.Planted {
			ink, state = plantedInk, "planted"
		}
		out[side] = footMark{at: at, ink: ink, words: fmt.Sprintf("%s %s, slid %.1f", [2]string{"R", "L"}[side], state, f.Slide*1000)}
	}
	return out
}

// drawFeet draws the foot marks over the character.
func drawFeet(who *figure.Figure, feet [2]pose.Foot, lens rl.Camera3D) {
	marks := footMarks(who, feet)
	at := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1])+0.01, float32(p[2])) }
	rl.BeginMode3D(lens)
	rl.DrawRenderBatchActive()
	rl.DisableDepthTest()
	for _, m := range marks {
		rl.DrawCircle3D(at(m.at), 0.12, rl.NewVector3(1, 0, 0), 90, m.ink)
		rl.DrawCircle3D(at(m.at), 0.07, rl.NewVector3(1, 0, 0), 90, m.ink)
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthTest()
	rl.EndMode3D()
	for _, m := range marks {
		p := rl.GetWorldToScreen(at(m.at), lens)
		rl.DrawText(m.words, int32(p.X)-rl.MeasureText(m.words, 16)/2, int32(p.Y)+10, 16, m.ink)
	}
	// The total, under the readout, so a picture shows it without the marks.
	l := fmt.Sprintf("feet slid %.1f and %.1f thousandths of a block this frame", feet[0].Slide*1000, feet[1].Slide*1000)
	rl.DrawText(l, barMargin, int32(rl.GetScreenHeight()-barBelow-24), 16, ink)
}
