package main

import (
	"fmt"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
)

// The first-person view (issue #131): the movement as the player sees it
// through the character's own eyes, with the game's eye height and field
// of view, the arms and what they hold drawn by the game's own viewmodel
// (figure.FirstPerson), and the HUD's safe areas over it. V changes the
// view; O shows the safe areas. See "The first-person view" in
// docs/playground.md.

// The views V goes through.
const (
	thirdView = iota
	firstView
	bothView
	viewCount
)

var viewNames = []string{"third person", "first person", "side by side"}

// viewNamed gives a view by its name on the command line.
func viewNamed(name string) (int, error) {
	for i, n := range []string{"third", "first", "both"} {
		if strings.EqualFold(strings.TrimSpace(name), n) {
			return i, nil
		}
	}
	return 0, fmt.Errorf("-view %q: third, first or both", name)
}

// eyeFieldOfView is the game's field of view, up and down, in degrees
// (cmd/emberkeep/scene.go).
const eyeFieldOfView = 70

// designW and designH are the reference size the HUD's safe areas are
// given at: the game's UI at a scale of 1 (docs/ui.md).
const designW, designH = ui.RefWidth, ui.RefHeight

// fightSlots is how many slots the game's fighting bar has with the sword
// and shield: the swing, its skills and the dodge (cmd/emberkeep/fightbar.go).
var fightSlots = 1 + len(combat.SwordAndShield.Skills) + 1

// safeArea is a part of the screen that must stay clear of the viewmodel,
// in design pixels at 1280x720.
type safeArea struct {
	name string
	r    ui.Rect
	ink  rl.Color
}

// safeAreas are the areas of the melee spec's first-person rules (#124):
// the safe centre and the centre third, and the game's own fighting bar
// and the travel prompt above it, laid out by the game's code.
func safeAreas() []safeArea {
	bar := ui.FightBand(fightSlots, designW, designH)
	// The prompt's width depends on its words in the game's font: about
	// that of "Tab Guide" (the Tab key cap, a gap, and the word).
	prompt := ui.PromptAbove(bar.Y, 44+8+48+2*ui.BarPad, designW)
	return []safeArea{
		{"safe centre", ui.Rect{X: 448, Y: 150, W: 384, H: 330}, rl.NewColor(230, 80, 60, 255)},
		{"centre third", ui.Rect{X: 427, Y: 0, W: 426, H: designH}, rl.NewColor(240, 190, 60, 255)},
		{"fighting bar", bar, rl.NewColor(90, 170, 240, 255)},
		{"Guide prompt", prompt, rl.NewColor(160, 120, 230, 255)},
	}
}

// fpBox gives the largest 16:9 box in an area, in the middle of it: the
// first-person view is laid out as the game's at 1280x720.
func fpBox(x, y, w, h float32) rl.Rectangle {
	bw, bh := w, w*designH/designW
	if bh > h {
		bw, bh = h*designW/designH, h
	}
	return rl.NewRectangle(x+(w-bw)/2, y+(h-bh)/2, bw, bh)
}

// firstPerson is what the first-person view keeps from frame to frame.
type firstPerson struct {
	world, arms figure.Canvas
	overlay     bool        // O: the safe areas shown
	counted     [4]int      // viewmodel pixels in each safe area, at 1280x720
	countedAt   int         // the frame they were counted on
	shield      shieldShare // how much of the shield is on screen
}

// shieldShare is how much of the shield's box is on screen: all of it, as
// a share of its area, and of its height from the top.
type shieldShare struct {
	held        bool
	area, top   float64
	off, behind bool
	fist, tried int // fist points the enemy sees past the shield's outward face, of those tried (figure.FistSight)
}

// eyeLens gives the game's first-person camera at the character's eye,
// looking ahead along +X, turned as a shake turns it, and the yaw and
// pitch it ends up looking along.
func eyeLens(side, up float32) (l rl.Camera3D, yaw, pitch float64) {
	eye := [3]float32{0, physics.EyeHeight, 0}
	at := shook(eye, [3]float32{1, physics.EyeHeight, 0}, side, up)
	d := [3]float64{float64(at[0] - eye[0]), float64(at[1] - eye[1]), float64(at[2] - eye[2])}
	yaw = math.Atan2(d[2], d[0])
	pitch = math.Atan2(d[1], math.Hypot(d[0], d[2]))
	l = lens(eye, at)
	l.Fovy = eyeFieldOfView
	return l, yaw, pitch
}

// viewmodelOf gives the arms of a character as the first-person view draws
// them, in a pose and moved by the clips' first-person keys.
//
// A body in Build Mode (empty-handed in the relaxed rest, #270) shows the
// game's Build Mode first person (#280): the empty right hand alone,
// placed by the viewmodel file's build_hand.
func viewmodelOf(who *figure.Figure, p pose.Pose, off pose.Offsets, g pose.Gait, reduced bool, yaw, pitch float64) *figure.FirstPerson {
	view := viewmodel.Tuned()
	build := who.Pose.EmptyHanded()
	if build {
		view = view.ForBuild()
	}
	return &figure.FirstPerson{
		Model: who.Model, Pose: p, Sun: who.Sun, Main: who.Main, Off: who.Off,
		Eye: [3]float64{0, physics.EyeHeight, 0}, Yaw: yaw, Pitch: pitch,
		View: view.Placed(off, g, reduced), Build: build,
	}
}

// buildHand gives the pose and placement offsets of Build Mode's empty
// hand in first person, as the game works them out (#280): an animator of
// its own that stands still, so the stride does not swing the hand, in
// Build Mode's swing since seconds, or at rest with act nil.
func buildHand(body pose.Body, act *pose.Action, since float64, reduced bool) (pose.Pose, pose.Offsets) {
	a := pose.Animator{Body: body}
	still := pose.Input{Ground: true}
	for range 60 {
		a.Advance(still, tick)
	}
	if act != nil && act.Name == pose.BuildSwing && act.NoHit && a.Start(act) {
		for since > nearly {
			dt := math.Min(tick, since)
			a.Advance(still, dt)
			since -= dt
		}
	}
	if reduced {
		return a.FirstPersonTravel(viewmodel.Tuned().Motion.ReducedTravel)
	}
	return a.FirstPerson()
}

// firstPose gives the pose and placement offsets the first-person view
// shows: the movement's, with the first-person blocks of its clips; while
// posing the first-person keys (Tab), the pose and placement held; while
// posing the clip's own keys, the pose held, with the placement as the
// file has it.
func (v *viewer) firstPose(who *figure.Figure) (pose.Pose, pose.Offsets) {
	switch {
	case v.posed.on && v.posed.fp:
		return v.posed.pose, v.posed.off
	case v.posed.on:
		return who.Pose, pose.NoOffsets
	case who.Pose.EmptyHanded():
		act, _, _, since := v.anim.Acting()
		return buildHand(v.anim.Body, act, since, v.fx.reduced)
	case v.fx.reduced:
		return v.anim.FirstPersonTravel(viewmodel.Tuned().Motion.ReducedTravel)
	}
	return v.anim.FirstPerson()
}

// firstPersonScene keeps the stage and effects but removes the body and
// its shadow. It keeps the light value so the first-person ground is lit
// the same way as the third-person stage.
func firstPersonScene(s shown) shown {
	s.cast = func() { figure.CastShadow(nil) }
	s.draw = func() {}
	s.halos = nil
	return s
}

// drawFirst draws the first-person view into a box of the window: the
// stage as the eye sees it, with no body and no body's shadow, as the
// game draws it, then the arms over it with their own depth, so they are
// never cut by the world.
//
// A ghost (the second clip of an overlaid compare view, #220) lays only
// the arms, at half strength, over the view drawn before it.
func (v *viewer) drawFirst(st *stage, s shown, who *figure.Figure, side, up float32, box rl.Rectangle, frame int, ghost bool) {
	l, yaw, pitch := eyeLens(side, up)
	w, h := int32(box.Width), int32(box.Height)
	world := firstPersonScene(s)
	st.light(world)
	v.fp.world.Begin(w, h)
	rl.ClearBackground(sky)
	st.sceneThrough(world, l)
	v.fp.world.End()

	p, off := v.firstPose(who)
	// Posing holds the arms still: no bob and no sway.
	g := pose.Gait{}
	if !v.posed.on {
		g = v.anim.Gait()
	}
	fp := viewmodelOf(who, p, off, g, v.fx.reduced, yaw, pitch)
	v.fp.arms.Begin(w, h)
	rl.ClearBackground(rl.Blank)
	rl.BeginMode3D(l)
	fp.Draw()
	v.drawFirstOnion(who, func(p pose.Pose, off pose.Offsets, g pose.Gait) *figure.FirstPerson {
		return viewmodelOf(who, p, off, g, v.fx.reduced, yaw, pitch)
	})
	rl.EndMode3D()
	v.fp.arms.End()

	v.fp.shield = measureShield(fp, l, float64(w), float64(h))
	if ghost {
		v.fp.arms.LayTint(box, ghostTint(true))
		return
	}
	v.fp.world.Lay(box)
	v.fp.arms.Lay(box)
	if v.fp.overlay {
		if frame-v.fp.countedAt >= countEvery || frame < v.fp.countedAt {
			v.fp.counted = countArms(&v.fp.arms)
			v.fp.countedAt = frame
		}
		drawSafeAreas(box)
	}
	drawCross(box)
	v.drawFirstWords(box)
}

// countEvery is how many frames go by between counts of the viewmodel's
// pixels in the safe areas: reading the picture back is slow.
const countEvery = 10

// countArms counts the viewmodel's pixels in each safe area, at 1280x720.
func countArms(c *figure.Canvas) [4]int {
	var out [4]int
	img := rl.LoadImageFromTexture(c.Texture())
	if img == nil || img.Width == 0 {
		return out
	}
	defer rl.UnloadImage(img)
	px := rl.LoadImageColors(img)
	defer rl.UnloadImageColors(px)
	w, h := int(img.Width), int(img.Height)
	areas := safeAreas()
	sx, sy := float64(w)/designW, float64(h)/designH
	for i, a := range areas {
		x0, x1 := int(float64(a.r.X)*sx), int(float64(a.r.X+a.r.W)*sx)
		y0, y1 := int(float64(a.r.Y)*sy), int(float64(a.r.Y+a.r.H)*sy)
		n := 0
		for y := max(0, y0); y < min(h, y1); y++ {
			row := (h - 1 - y) * w // the picture is upside down
			for x := max(0, x0); x < min(w, x1); x++ {
				if px[row+x].A > 0 {
					n++
				}
			}
		}
		out[i] = int(math.Round(float64(n) / (sx * sy)))
	}
	return out
}

// measureShield works out how much of the shield's box is in the view.
func measureShield(fp *figure.FirstPerson, l rl.Camera3D, w, h float64) shieldShare {
	corners, ok := fp.ItemCorners(figure.OffHand)
	if !ok {
		return shieldShare{}
	}
	s := shareOnScreen(corners, l, w, h)
	seen, tried, _ := fp.FistSight()
	s.fist, s.tried = len(seen), tried
	return s
}

// shareOnScreen gives how much of a box, by its corners, is on a screen of
// w by h seen through a camera: the share of its outline's area, and the
// share of its height that is on screen from the top down.
func shareOnScreen(corners [8][3]float64, l rl.Camera3D, w, h float64) shieldShare {
	fwd := rl.Vector3Normalize(rl.Vector3Subtract(l.Target, l.Position))
	lo, hi := [2]float64{math.Inf(1), math.Inf(1)}, [2]float64{math.Inf(-1), math.Inf(-1)}
	for _, c := range corners {
		p := rl.NewVector3(float32(c[0]), float32(c[1]), float32(c[2]))
		if rl.Vector3DotProduct(rl.Vector3Subtract(p, l.Position), fwd) <= 0 {
			return shieldShare{held: true, behind: true}
		}
		s := rl.GetWorldToScreenEx(p, l, int32(w), int32(h))
		lo = [2]float64{math.Min(lo[0], float64(s.X)), math.Min(lo[1], float64(s.Y))}
		hi = [2]float64{math.Max(hi[0], float64(s.X)), math.Max(hi[1], float64(s.Y))}
	}
	bw, bh := hi[0]-lo[0], hi[1]-lo[1]
	if !(bw > 0 && bh > 0) {
		return shieldShare{held: true, off: true}
	}
	vw := math.Max(0, math.Min(hi[0], w)-math.Max(lo[0], 0))
	vh := math.Max(0, math.Min(hi[1], h)-math.Max(lo[1], 0))
	s := shieldShare{held: true, area: vw * vh / (bw * bh)}
	if lo[1] < h && hi[1] > 0 && vw > 0 {
		s.top = vh / bh
	}
	s.off = s.area == 0
	return s
}

// drawSafeAreas outlines the safe areas over the view.
func drawSafeAreas(box rl.Rectangle) {
	k := box.Width / designW
	for _, a := range safeAreas() {
		r := rl.NewRectangle(box.X+a.r.X*k, box.Y+a.r.Y*k, a.r.W*k, min(a.r.H, designH-a.r.Y)*k)
		fill := a.ink
		fill.A = 28
		rl.DrawRectangleRec(r, fill)
		rl.DrawRectangleLinesEx(r, 2, a.ink)
		rl.DrawText(a.name, int32(r.X+4), int32(r.Y+4), 14, a.ink)
	}
}

// drawCross draws the game's crosshair at the middle of the view.
func drawCross(box rl.Rectangle) {
	cx, cy := int32(box.X+box.Width/2), int32(box.Y+box.Height/2)
	rl.DrawRectangle(cx-8, cy-1, 16, 2, rl.White)
	rl.DrawRectangle(cx-1, cy-8, 2, 16, rl.White)
}

// firstWords are the lines on the first-person view: the shield on
// screen and, with the safe areas shown, the viewmodel's pixels in each.
func (v *viewer) firstWords() []string {
	var out []string
	switch s := v.fp.shield; {
	case !s.held:
		out = append(out, "no shield in the left hand")
	case s.behind:
		out = append(out, "shield: behind the eye")
	default:
		out = append(out, fmt.Sprintf("shield on screen: %.0f%% of it", 100*s.area), fmt.Sprintf("%.0f%% of its height from the top", 100*s.top))
	}
	if s := v.fp.shield; s.held {
		out = append(out, fistWords(s.fist, s.tried))
	}
	if w := v.onion.edgeFirst.words(); w != "" && v.onion.mode == onionPath {
		out = append(out, w)
	}
	if v.fp.overlay {
		// Short lines, two areas to a line, so they keep left of the
		// centre third.
		out = append(out, "viewmodel pixels at 1280x720:")
		areas := safeAreas()
		for i := 0; i < len(areas); i += 2 {
			var parts []string
			for k := i; k < min(i+2, len(areas)); k++ {
				parts = append(parts, fmt.Sprintf("%s %d", areas[k].name, v.fp.counted[k]))
			}
			out = append(out, strings.Join(parts, ", "))
		}
	}
	return out
}

// fistWords says whether the left fist shows through the shield's outward
// face, seen from the enemy's side, for design's rule (#131, as #275
// restates it): in first person the fist never pokes through the shield's
// outward face. Seeing the hand on the shield's back, from the eye, is
// natural.
func fistWords(seen, tried int) string {
	if seen == 0 {
		return "fist hidden from the enemy"
	}
	return fmt.Sprintf("FIST SHOWS TO THE ENEMY: %d of %d points", seen, tried)
}

// drawFirstWords writes the lines at the top left of the first-person
// view, clear of the shield and the sword, which sit low at the sides
// (#131: at the bottom left they covered the shield).
func (v *viewer) drawFirstWords(box rl.Rectangle) {
	y := int32(box.Y) + 8
	for _, l := range v.firstWords() {
		c := rl.White
		switch {
		case strings.Contains(l, "(over "):
			c = edgeOver
		case strings.HasPrefix(l, "warning"):
			c = warnLight
		}
		rl.DrawText(l, int32(box.X)+9, y+1, 18, rl.Black)
		rl.DrawText(l, int32(box.X)+8, y, 18, c)
		y += 22
	}
}
