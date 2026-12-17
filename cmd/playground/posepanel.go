package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The joints' panel, at the right of the window while posing: each joint
// with its value and a slider. A press on a row chooses the joint; a press
// or a drag on its slider sets it.

const (
	panelWide   = 320
	panelTop    = 52
	panelEdge   = 16 // from the right of the window
	panelRow    = 22
	panelPad    = 8
	panelName   = 116 // the width of a joint's name
	panelValue  = 64  // and of its value
	sliderTall  = 8
	panelHeader = 46
	copiedShow  = 1.5 // seconds the panel says the joints were copied
)

var (
	fpTagBack   = rl.NewColor(214, 226, 240, 255) // a first-person joint's source tag
	panelBack   = rl.NewColor(236, 236, 232, 230)
	panelChosen = rl.NewColor(255, 244, 220, 255)
)

type mousePressTarget int

const (
	mouseScene mousePressTarget = iota
	mouseTimeline
	mousePosePanel
)

// panelRect gives where the panel is in a window of a width, with a
// number of rows.
func panelRect(w, rows int) rl.Rectangle {
	return rl.NewRectangle(float32(w-panelEdge-panelWide), panelTop, panelWide, float32(panelHeader+rows*panelRow+panelPad))
}

// panelShown gives how many of a number of rows the panel shows in a
// window of a height: every row, or as many as fit above its bottom.
func panelShown(h, rows int) int {
	fit := (h - panelTop - panelHeader - panelPad - panelEdge) / panelRow
	return max(1, min(rows, fit))
}

// panel gives where the panel is now, with the rows posed that fit, and
// how many rows it shows.
func (v *viewer) panel() (rl.Rectangle, int) {
	shown := panelShown(rl.GetScreenHeight(), len(v.posed.rows()))
	return panelRect(rl.GetScreenWidth(), shown), shown
}

// rowRect gives where a joint's row is on the panel.
func rowRect(panel rl.Rectangle, i int) rl.Rectangle {
	return rl.NewRectangle(panel.X, panel.Y+panelHeader+float32(i*panelRow), panel.Width, panelRow)
}

// sliderRect gives where a row's slider is.
func sliderRect(row rl.Rectangle) rl.Rectangle {
	left := row.X + panelPad + panelName + panelValue
	return rl.NewRectangle(left, row.Y+(row.Height-sliderTall)/2, row.X+row.Width-panelPad-left, sliderTall)
}

// mouseTargetAt decides which overlapping control owns a new press. The pose
// panel, with a number of rows (0 when it is not shown), is drawn over the
// timeline in a short window, so it gets the press too.
func mouseTargetAt(w, h int, at rl.Vector2, panelRows int, timeline bool) mousePressTarget {
	if panelRows > 0 && rl.CheckCollisionPointRec(at, panelRect(w, panelRows)) {
		return mousePosePanel
	}
	if timeline {
		bar := barRect(w, h)
		grab := rl.NewRectangle(bar.X, bar.Y-barGrab, bar.Width, bar.Height+2*barGrab)
		if rl.CheckCollisionPointRec(at, grab) {
			return mouseTimeline
		}
	}
	return mouseScene
}

// rowAt gives the row under a place on the panel, or -1.
func rowAt(panel rl.Rectangle, x, y float32) int {
	if x < panel.X || x > panel.X+panel.Width || y < panel.Y+panelHeader {
		return -1
	}
	i := int((y - panel.Y - panelHeader) / panelRow)
	if i < 0 || i >= int((panel.Height-panelHeader-panelPad)/panelRow) {
		return -1
	}
	return i
}

// describe says what the window shows now: the character, the movement,
// and the time and part of the action.
func (v *viewer) describe() string {
	words := fmt.Sprintf("%s, %s", v.models[v.model].Name, v.motions[v.motion])
	if !v.timed() {
		return words
	}
	var into float64
	if c := v.beastClip(); c != nil {
		_, into = beastCycle(c, v.clock)
	} else {
		_, into = v.clip.cycle(v.clock)
	}
	words += fmt.Sprintf(" at %d ms", int(math.Round(into*1000)))
	if phase, hit := v.phase(); hit {
		words += " (hit)"
	} else if phase != "" {
		words += " (" + phase + ")"
	}
	return words
}

// togglePose holds the pose shown to set it by hand, or lets the movement
// go on again. A creature is posed in one of its clips, not in its gait.
func (v *viewer) togglePose() {
	if v.posed.on {
		v.posed.on = false
		v.paused = v.posed.paused
		return
	}
	if v.beast.Kind != nil {
		if v.beastClip() == nil {
			v.ed.say("a creature is posed in a clip: choose attack, or another of its clips", true)
			return
		}
		paused := v.paused
		v.posed.startBeast(v.beast.Kind, v.beast.Values(nil), v.describe())
		v.posed.paused = paused
		v.paused = true
		v.ed.posedAt = v.clock
		return
	}
	if v.clip == nil {
		return
	}
	paused := v.paused
	p, off := v.heldNow()
	v.posed.start(p, off, v.describe())
	v.posed.paused = paused
	v.paused = true
	v.ed.posedAt = v.clock
}

// poseKeys acts on the keys that set the pose.
func (v *viewer) poseKeys() {
	shift := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
	ctrl := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	cmd := rl.IsKeyDown(rl.KeyLeftSuper) || rl.IsKeyDown(rl.KeyRightSuper)
	pressed := func(k int32) bool { return rl.IsKeyPressed(k) || rl.IsKeyPressedRepeat(k) }
	if pressed(rl.KeyDown) {
		v.posed.choose(1)
	}
	if pressed(rl.KeyUp) {
		v.posed.choose(-1)
	}
	alt := rl.IsKeyDown(rl.KeyLeftAlt) || rl.IsKeyDown(rl.KeyRightAlt)
	if by := btoi(pressed(rl.KeyRight)) - btoi(pressed(rl.KeyLeft)); by != 0 && !alt { // alt moves a key
		v.posed.nudge(by, shift, ctrl)
	}
	if rl.IsKeyPressed(rl.KeyBackspace) {
		v.posed.putBack(shift)
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
		v.posed.typing, v.posed.text = true, ""
		rl.SetExitKey(0) // Escape stops the typing, not the window
	}
	if (cmd || ctrl) && rl.IsKeyPressed(rl.KeyC) {
		rl.SetClipboardText(poseTable(&v.posed.pose, v.posed.what))
		v.copied = copiedShow
	}
}

// typeKeys takes the keys while a number is typed: the characters typed,
// Backspace to take one back, Enter to set the joint, Escape to stop.
func (v *viewer) typeKeys() {
	for r := rl.GetCharPressed(); r > 0; r = rl.GetCharPressed() {
		v.posed.typeRune(rune(r))
	}
	if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
		v.posed.unType()
	}
	done := false
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
		v.posed.enter()
		done = true
	}
	if rl.IsKeyPressed(rl.KeyEscape) {
		v.posed.typing, v.posed.text = false, ""
		done = true
	}
	if done {
		rl.SetExitKey(rl.KeyEscape)
	}
}

// panelMouse lets the panel be pressed: a row chooses its joint, and a
// press or a drag on its slider sets it. The wheel over the panel moves
// the row chosen, and the rows shown with it when not all fit; it
// reports whether the panel took the wheel's turn, so the same turn does
// not zoom the camera.
func (v *viewer) panelMouse() (wheelUsed bool) {
	if !v.posed.on || v.posed.typing {
		if !rl.IsMouseButtonDown(rl.MouseButtonLeft) {
			v.panelHeld, v.posed.drag = false, false
		}
		return false
	}
	panel, shown := v.panel()
	at := rl.GetMousePosition()
	if !v.posed.drag {
		v.posed.joint, wheelUsed = tuneWheel(v.posed.joint, rl.GetMouseWheelMove(), rl.CheckCollisionPointRec(at, panel), len(v.posed.rows()))
	}
	v.posed.inView(shown)
	if !rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		v.panelHeld, v.posed.drag = false, false
		return wheelUsed
	}
	timeline := v.timed()
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) && mouseTargetAt(rl.GetScreenWidth(), rl.GetScreenHeight(), at, shown, timeline) == mousePosePanel && !v.scrubbing {
		v.panelHeld = true
		if i := rowAt(panel, at.X, at.Y); i >= 0 {
			v.posed.joint = v.posed.top + i
			grab := sliderRect(rowRect(panel, i))
			grab.Y, grab.Height = grab.Y-6, grab.Height+12
			v.posed.drag = rl.CheckCollisionPointRec(at, grab)
		}
	}
	if v.posed.drag {
		s := sliderRect(rowRect(panel, v.posed.joint-v.posed.top))
		v.posed.slide(v.posed.row(), at.X, s.X, s.Width)
	}
	return wheelUsed
}

// drawPanel draws the joints' panel while posing.
func (v *viewer) drawPanel() {
	if v.copied > 0 {
		v.copied -= rl.GetFrameTime()
	}
	if !v.posed.on {
		return
	}
	panel, shown := v.panel()
	v.posed.inView(shown)
	rows := v.posed.rows()
	rl.DrawRectangleRec(panel, panelBack)
	rl.DrawRectangleLinesEx(panel, 1, ink)
	title := "JOINTS, IN DEGREES"
	if v.posed.fp {
		title = "FIRST PERSON: JOINTS, PLACEMENT"
	}
	if v.posed.kind != nil {
		title = "JOINTS, IN DEGREES AND BLOCKS"
	}
	if v.copied > 0 {
		title = "COPIED AS A TABLE"
	}
	if shown < len(rows) && v.copied <= 0 {
		title += fmt.Sprintf("  %d-%d OF %d", v.posed.top+1, v.posed.top+shown, len(rows))
	}
	rl.DrawText(title, int32(panel.X+panelPad), int32(panel.Y+6), 16, ink)
	// What the pose was held from, cut to fit the panel.
	what := v.posed.what
	if sign := v.posed.row().sign(); sign != "" {
		what = sign // what + does to the joint chosen, and how far it goes
	}
	if from := v.fpFrom(v.posed.row()); from != "" {
		what = from // where a first-person joint left by the keys comes from (#220)
	}
	for r := []rune(what); len(r) > 1 && rl.MeasureText(what, 14) > int32(panel.Width-2*panelPad); {
		r = r[:len(r)-1]
		what = string(r) + "..."
	}
	rl.DrawText(what, int32(panel.X+panelPad), int32(panel.Y+26), 14, ink)
	for i := v.posed.top; i < len(rows) && i < v.posed.top+shown; i++ {
		j := rows[i]
		row := rowRect(panel, i-v.posed.top)
		if i == v.posed.joint {
			rl.DrawRectangleRec(row, panelChosen)
		}
		y := int32(row.Y + 4)
		rl.DrawText(j.name(), int32(row.X+panelPad), y, 16, ink)
		value := v.posed.shown(j)
		switch {
		case j.blocks():
			value += " bl"
		case j.isScale():
			value += " x"
		}
		if i == v.posed.joint && v.posed.typing {
			value = v.posed.text + "_"
		}
		c := ink
		if keyed, here := v.keySets(j); here && !keyed {
			c = barBack // the key here leaves it to the movement
		} else if keyed {
			rl.DrawCircle(int32(row.X+panelPad+panelName-8), y+8, 3, jointInk) // the key here sets it
		}
		if v.posed.changed(j) {
			c = hitInk // changed by hand
		}
		rl.DrawText(value, int32(row.X+panelPad+panelName), y, 16, c)
		s := sliderRect(row)
		if tag := v.fpTag(j); tag != "" {
			// The source of a first-person joint the keys leave (#220),
			// over the slider's right end.
			tw := rl.MeasureText(tag, 12)
			tx := int32(row.X+row.Width-panelPad) - tw
			rl.DrawRectangle(tx-3, y, tw+6, 15, fpTagBack)
			rl.DrawText(tag, tx, y+2, 12, ink)
			s.Width -= float32(tw + 10)
		}
		rl.DrawRectangleRec(s, barBack)
		if lo, hi := j.sliderBounds(); lo < 0 && hi > 0 { // where 0 is
			zero := s.X + s.Width*float32(-lo/(hi-lo))
			rl.DrawRectangleRec(rl.NewRectangle(zero, s.Y-2, 1, s.Height+4), ink)
		}
		knob := s.X + s.Width*max(0, min(1, v.posed.share(j)))
		rl.DrawRectangleRec(rl.NewRectangle(knob-3, s.Y-4, 6, s.Height+8), jointInk)
	}
}

// fpSource gives where a joint row of the first-person keys comes from at
// the moment posed, and whether it is a joint left by those keys: only
// while the first-person keys are posed (Tab).
func (v *viewer) fpSource(r row) (pose.Source, *pose.Action, bool) {
	if !v.posed.on || !v.posed.fp || r.j < 0 || r.k != nil {
		return pose.Source{}, nil, false
	}
	a, t, ok := v.editing()
	if !ok {
		return pose.Source{}, nil, false
	}
	s := a.FPSource(r.j, t)
	return s, a, !s.Own
}

// fpTag is the short mark of a first-person joint left by the keys: 3P
// and the third-person key it follows, or "under" for the stance and the
// movement.
func (v *viewer) fpTag(r row) string {
	s, _, left := v.fpSource(r)
	switch {
	case !left:
		return ""
	case s.Third:
		return fmt.Sprintf("3P key %d", s.Key+1)
	}
	return "under"
}

// fpFrom says, for the panel's line under its title, where a first-person
// joint left by the keys comes from.
func (v *viewer) fpFrom(r row) string {
	s, a, left := v.fpSource(r)
	switch {
	case !left:
		return ""
	case s.Third:
		key := fmt.Sprintf("key %d", s.Key+1)
		if n := a.Keys[s.Key].Name; n != "" {
			key += " (" + n + ")"
		}
		return fmt.Sprintf("from third-person %s: %.4g", key, s.Value)
	}
	return "from the stance or movement under the clip"
}
