package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
)

// Tuning the effects (issue #131): T opens a panel of every number of the
// effect settings, each with a slider, beside the hit preview. A change
// plays at once, can be taken back with the clip editor's undo, and Ctrl S
// saves it into the -data folder as effects/impact.json. The rows of
// emitters.json and marks.json are found in their types (tunefile.go).
// See "Tuning the effects" in docs/playground.md.

// setting is one value of the effect settings that can be tuned.
type setting struct {
	group, name string
	lo, hi      float64 // the slider's ends; a typed value may go past them where the file allows
	whole       bool    // a count, set in whole numbers
	colour      bool    // a colour, typed as #RRGGBB
	toggle      bool    // on or off: 1 or 0
	num         func(s *tunables) *float64
	count       func(s *tunables) *int
	text        func(s *tunables) *string
	// A row found in its file's type (tunefile.go): path is its place in
	// the file, as the reader names it, and at reaches its value.
	path string
	at   func(s *tunables, write bool, f func(reflect.Value)) bool
}

// value gives a setting's value as a number (0 for a colour).
func (t setting) value(s *tunables) float64 {
	switch {
	case t.at != nil:
		v := 0.0
		t.at(s, false, func(r reflect.Value) { v = number(r) })
		return v
	case t.num != nil:
		return *t.num(s)
	case t.count != nil:
		return float64(*t.count(s))
	}
	return 0
}

// set sets a setting to a number, rounded for a count; on when a toggle
// is set to a half or more.
func (t setting) set(s *tunables, v float64) {
	switch {
	case t.at != nil:
		t.at(s, true, func(r reflect.Value) {
			switch r.Kind() {
			case reflect.Float64:
				r.SetFloat(v)
			case reflect.Int:
				r.SetInt(int64(math.Round(v)))
			case reflect.Bool:
				r.SetBool(v >= 0.5)
			}
		})
	case t.num != nil:
		*t.num(s) = v
	case t.count != nil:
		*t.count(s) = int(math.Round(v))
	}
}

// colourOf gives a colour setting's value.
func (t setting) colourOf(s *tunables) string {
	if t.at != nil {
		c := ""
		t.at(s, false, func(r reflect.Value) { c = r.String() })
		return c
	}
	return *t.text(s)
}

// setColour sets a colour setting.
func (t setting) setColour(s *tunables, c string) {
	if t.at != nil {
		t.at(s, true, func(r reflect.Value) { r.SetString(c) })
		return
	}
	*t.text(s) = c
}

// same says whether a setting has the same value in two sets of settings.
func (t setting) same(a, b *tunables) bool {
	if t.colour {
		return t.colourOf(a) == t.colourOf(b)
	}
	return t.value(a) == t.value(b)
}

// shown gives a setting's value as the panel shows it.
func (t setting) shown(s *tunables) string {
	if t.colour {
		return t.colourOf(s)
	}
	v := t.value(s)
	switch {
	case t.toggle && v >= 0.5:
		return "on"
	case t.toggle:
		return "off"
	case t.whole:
		return fmt.Sprintf("%d", int(math.Round(v)))
	case math.Abs(v) >= 1000:
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.3g", v)
}

// step is how far Left and Right move a setting: a hundredth of its
// slider, a thousandth with Shift, a tenth with Control; a count by one.
func (t setting) step(fine, coarse bool) float64 {
	if t.whole {
		if coarse {
			return 10
		}
		return 1
	}
	span := (t.hi - t.lo) / 100
	switch {
	case fine:
		return span / 10
	case coarse:
		return span * 10
	}
	return span
}

// tuneRows lists the settings, in the order of the file.
func tuneRows(s *tunables) []setting {
	var rows []setting
	for k, name := range impact.KindNames {
		of := func(s *tunables) *impact.KindFile { return s.FX.Kinds.All()[k] }
		g := "hit: " + name
		rows = append(rows,
			setting{group: g, name: "hold ms", hi: 300, num: func(s *tunables) *float64 { return &of(s).HoldMS }},
			setting{group: g, name: "shake px", hi: 20, num: func(s *tunables) *float64 { return &of(s).ShakePX }},
			setting{group: g, name: "shake ms", hi: 600, num: func(s *tunables) *float64 { return &of(s).ShakeMS }},
			setting{group: g, name: "flash ms", hi: 600, num: func(s *tunables) *float64 { return &of(s).FlashMS }},
		)
	}
	f := func(group, name string, hi float64, p func(*tunables) *float64) {
		rows = append(rows, setting{group: group, name: name, hi: hi, num: p})
	}
	n := func(group, name string, lo, hi float64, p func(*tunables) *int) {
		rows = append(rows, setting{group: group, name: name, lo: lo, hi: hi, whole: true, count: p})
	}
	c := func(group, name string, p func(*tunables) *string) {
		rows = append(rows, setting{group: group, name: name, colour: true, text: p})
	}
	f("flash", "opacity", 1, func(s *tunables) *float64 { return &s.FX.Flash.Opacity })
	c("flash", "colour", func(s *tunables) *string { return &s.FX.Flash.Colour })
	c("ground shape", "colour", func(s *tunables) *string { return &s.FX.Shape.Colour })
	c("ground shape", "edge dark", func(s *tunables) *string { return &s.FX.Shape.EdgeDark })
	c("ground shape", "edge pale", func(s *tunables) *string { return &s.FX.Shape.EdgePale })
	f("ground shape", "aim fill", 1, func(s *tunables) *float64 { return &s.FX.Shape.AimFill })
	f("ground shape", "blow fill", 1, func(s *tunables) *float64 { return &s.FX.Shape.BlowFill })
	f("ground shape", "hit fill", 1, func(s *tunables) *float64 { return &s.FX.Shape.HitFill })
	f("ground shape", "hit glow ms", 600, func(s *tunables) *float64 { return &s.FX.Shape.HitGlowMS })
	f("ground shape", "hit fade ms", 600, func(s *tunables) *float64 { return &s.FX.Shape.HitFadeMS })
	f("ground shape", "release line", impact.Step/2, func(s *tunables) *float64 { return &s.FX.Shape.ReleaseLineBlocks })
	f("ground shape", "release hold ms", 600, func(s *tunables) *float64 { return &s.FX.Shape.ReleaseHoldMS })
	f("ground shape", "release fade ms", 600, func(s *tunables) *float64 { return &s.FX.Shape.ReleaseFadeMS })
	f("target", "flash ms", 400, func(s *tunables) *float64 { return &s.FX.Target.FlashMS })
	f("target", "rock ms", 1500, func(s *tunables) *float64 { return &s.FX.Target.RockMS })
	f("target", "rock degrees", 45, func(s *tunables) *float64 { return &s.FX.Target.RockDegrees })
	n("lights", "most high", 0, glow.Most, func(s *tunables) *int { return &s.FX.Lights.MostByQuality.High })
	n("lights", "most low", 0, glow.Most, func(s *tunables) *int { return &s.FX.Lights.MostByQuality.Low })
	n("lights", "most off", 0, glow.Most, func(s *tunables) *int { return &s.FX.Lights.MostByQuality.Off })
	for k, name := range impact.KindNames {
		of := func(s *tunables) *impact.LightFile { return s.FX.Lights.Kinds.All()[k] }
		g := "light: " + name
		c(g, "colour", func(s *tunables) *string { return &of(s).Colour })
		c(g, "edge colour", func(s *tunables) *string { return &of(s).EdgeColour })
		f(g, "radius blocks", 12, func(s *tunables) *float64 { return &of(s).RadiusBlocks })
		f(g, "lift blocks", 3, func(s *tunables) *float64 { return &of(s).LiftBlocks })
		f(g, "peak", 2, func(s *tunables) *float64 { return &of(s).Peak })
		f(g, "attack ms", 200, func(s *tunables) *float64 { return &of(s).AttackMS })
		f(g, "hold ms", 200, func(s *tunables) *float64 { return &of(s).HoldMS })
		f(g, "length ms", 600, func(s *tunables) *float64 { return &of(s).LengthMS })
	}
	// vfx.json: the numbers that are not per kind of hit.
	f("shake (vfx)", "side hz", 60, func(s *tunables) *float64 { return &s.VFX.Shake.SideHz })
	f("shake (vfx)", "up hz", 60, func(s *tunables) *float64 { return &s.VFX.Shake.UpHz })
	f("target (vfx)", "flash white", 1, func(s *tunables) *float64 { return &s.VFX.Target.FlashWhiteShare })
	f("target (vfx)", "rock wobble rad/s", 100, func(s *tunables) *float64 { return &s.VFX.Target.RockWobbleRadiansS })
	f("ground flash (vfx)", "lift blocks", 0.1, func(s *tunables) *float64 { return &s.VFX.GroundFlash.LiftBlocks })
	f("decals (vfx)", "lift blocks", 0.1, func(s *tunables) *float64 { return &s.VFX.Decals.LiftBlocks })
	f("build pop (vfx)", "start scale", 1, func(s *tunables) *float64 { return &s.VFX.BuildPop.StartScale })
	f("build pop (vfx)", "grow ms", 200, func(s *tunables) *float64 { return &s.VFX.BuildPop.GrowMS })
	for _, side := range []string{"right", "left"} {
		left := side == "left"
		for _, fl := range viewmodel.Fields {
			rows = append(rows, setting{group: "first person: " + side, name: fl.Name, lo: fl.Lo, hi: fl.Hi,
				num: func(s *tunables) *float64 { return fl.Of(s.View.Side(left)) }})
		}
	}
	for _, fl := range viewmodel.Fields {
		rows = append(rows, setting{group: "first person: build hand", name: fl.Name, lo: fl.Lo, hi: fl.Hi,
			num: func(s *tunables) *float64 { return fl.Of(&s.View.BuildHand) }})
	}
	for _, fl := range viewmodel.GripFields {
		rows = append(rows, setting{group: "first person: shield grip", name: fl.Name, lo: fl.Lo, hi: fl.Hi,
			num: func(s *tunables) *float64 { return fl.Of(&s.View.ShieldGrip) }})
	}
	for _, fl := range viewmodel.MotionFields {
		rows = append(rows, setting{group: "first person: motion", name: fl.Name, lo: fl.Lo, hi: fl.Hi,
			num: func(s *tunables) *float64 { return fl.Of(&s.View.Motion) }})
	}
	for _, f := range tuneFiles {
		rows = append(rows, fileRows(f, s)...)
	}
	return rows
}

// tuneGroup is -tune-group: the group of settings the panel opens on.
var tuneGroup string

// firstOfGroup gives the first row of the first group that starts with
// a text.
func firstOfGroup(rows []setting, prefix string) (int, bool) {
	for i, r := range rows {
		if strings.HasPrefix(r.group, prefix) {
			return i, true
		}
	}
	return 0, false
}

// groupStart gives the first row of the next group (by 1) or of this
// group, or the one before when the chosen row is its first (by -1).
func groupStart(rows []setting, row, by int) int {
	if len(rows) == 0 {
		return 0
	}
	row = max(0, min(row, len(rows)-1))
	if by > 0 {
		for i := row + 1; i < len(rows); i++ {
			if rows[i].group != rows[row].group {
				return i
			}
		}
		return row
	}
	if row > 0 && rows[row-1].group != rows[row].group {
		row--
	}
	for row > 0 && rows[row-1].group == rows[row].group {
		row--
	}
	return row
}

// tuning is the state of the tuning panel.
type tuning struct {
	on          bool
	row         int    // the setting chosen
	top         int    // the first row shown
	typing      bool   // a value is being typed
	text        string // what has been typed
	drag        bool   // a slider is being dragged
	dragChanged bool   // this press has made a valid change and recorded its undo
	dragFrom    tunables
	from        tunables
}

// toggleTune opens or closes the tuning panel. Opening it shows the hit
// preview, and stops posing: the two share the right of the window.
func (v *viewer) toggleTune() {
	if v.tune.on {
		v.tune.on = false
		return
	}
	if v.beast.Kind != nil {
		return
	}
	if v.posed.on {
		v.togglePose()
	}
	if !v.fx.on {
		fx := v.fx
		fx.on = true
		v.preview(fx)
	}
	v.tune = tuning{on: true, row: v.tune.row, from: tunedNow()}
}

// retune puts changed settings in use, once they pass the same checks as
// the file, and lays the movement out again: the hold of a hit changes
// its timing. A change that fails changes nothing and says why.
func (v *viewer) retune(done string, change func(s *tunables)) {
	was := tunedNow()
	s := cloneTunables(was)
	change(&s)
	checked, err := checkTunables(s)
	if err != nil {
		v.ed.say(err.Error(), true)
		return
	}
	if sameTunables(was, checked) {
		v.ed.say(done, false)
		return
	}
	v.ed.undo = append(v.ed.undo, snapshot{settings: &was})
	v.ed.redo = nil
	v.ed.tuned = true
	checked.use()
	v.relayout()
	v.ed.say(done, false)
}

// tunables are what the tuning panel tunes: the effect settings, and
// where the first-person arms are placed.
type tunables struct {
	FX    impact.Settings
	VFX   impact.VFX
	View  viewmodel.Settings
	Emit  impact.EmittersFile
	Marks impact.MarksFile
}

// tunedNow gives what is in use. Its maps and lists are those in use:
// copy it with cloneTunables before changing it.
func tunedNow() tunables {
	return tunables{FX: impact.Tuned(), VFX: impact.TunedVFX(), View: viewmodel.Tuned(),
		Emit: impact.TunedEmitters(), Marks: impact.TunedMarks()}
}

// cloneTunables copies settings, sharing nothing: emitters.json and
// marks.json hold maps and lists.
func cloneTunables(t tunables) tunables {
	t.Emit = cloneFile(t.Emit)
	t.Marks = cloneFile(t.Marks)
	return t
}

// checkTunables passes settings through the same checks as their files.
func checkTunables(t tunables) (tunables, error) {
	fx, err := impact.ReadSettings("impact.json", impact.WriteSettings(t.FX))
	if err != nil {
		return tunables{}, err
	}
	vfx, err := impact.ReadVFX("vfx.json", impact.WriteVFX(t.VFX))
	if err != nil {
		return tunables{}, err
	}
	view, err := viewmodel.Read("viewmodel.json", viewmodel.Write(t.View))
	if err != nil {
		return tunables{}, err
	}
	emit, err := impact.ReadEmitters("emitters.json", impact.WriteEmitters(t.Emit))
	if err != nil {
		return tunables{}, err
	}
	marks, err := impact.ReadMarks("marks.json", impact.WriteMarks(t.Marks))
	if err != nil {
		return tunables{}, err
	}
	return tunables{FX: fx, VFX: vfx, View: view, Emit: emit, Marks: marks}, nil
}

// sameTunables compares the files as their writers do. In particular, an
// omitted optional list and an empty one are the same settings even though
// their Go values are not deeply equal.
func sameTunables(a, b tunables) bool {
	return bytes.Equal(impact.WriteSettings(a.FX), impact.WriteSettings(b.FX)) &&
		bytes.Equal(impact.WriteVFX(a.VFX), impact.WriteVFX(b.VFX)) &&
		bytes.Equal(viewmodel.Write(a.View), viewmodel.Write(b.View)) &&
		bytes.Equal(impact.WriteEmitters(a.Emit), impact.WriteEmitters(b.Emit)) &&
		bytes.Equal(impact.WriteMarks(a.Marks), impact.WriteMarks(b.Marks))
}

// use puts checked settings in use.
func (t tunables) use() {
	impact.Use(t.FX)
	impact.UseVFX(t.VFX)
	viewmodel.Use(t.View)
	impact.UseEmitters(t.Emit)
	impact.UseMarks(t.Marks)
}

// tuneKeys acts on the keys while the tuning panel is open.
func (v *viewer) tuneKeys() {
	if v.tune.typing {
		for r := rl.GetCharPressed(); r > 0; r = rl.GetCharPressed() {
			if r >= ' ' && len(v.tune.text) < typedMost {
				v.tune.text += string(r)
			}
		}
		if (rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace)) && len(v.tune.text) > 0 {
			v.tune.text = v.tune.text[:len(v.tune.text)-1]
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
			v.typedSetting(v.tune.text)
			v.tune.typing, v.tune.text = false, ""
			rl.SetExitKey(rl.KeyEscape)
		}
		if rl.IsKeyPressed(rl.KeyEscape) {
			v.tune.typing, v.tune.text = false, ""
			rl.SetExitKey(rl.KeyEscape)
		}
		return
	}
	rows := tuneRows(ptr(tunedNow()))
	shift := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
	ctrl := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	pressed := func(k int32) bool { return rl.IsKeyPressed(k) || rl.IsKeyPressedRepeat(k) }
	if pressed(rl.KeyDown) {
		v.tune.row = turn(v.tune.row, 1, len(rows))
	}
	if pressed(rl.KeyUp) {
		v.tune.row = turn(v.tune.row, -1, len(rows))
	}
	if pressed(rl.KeyPageDown) {
		v.tune.row = groupStart(rows, v.tune.row, 1)
	}
	if pressed(rl.KeyPageUp) {
		v.tune.row = groupStart(rows, v.tune.row, -1)
	}
	v.tune.row = min(v.tune.row, len(rows)-1)
	r := rows[v.tune.row]
	if by := btoi(pressed(rl.KeyRight)) - btoi(pressed(rl.KeyLeft)); by != 0 && !r.colour {
		v.retune(r.group+" "+r.name, func(s *tunables) { r.set(s, r.value(s)+float64(by)*r.step(shift, ctrl)) })
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
		v.tune.typing, v.tune.text = true, ""
		rl.SetExitKey(0)
	}
	if rl.IsKeyPressed(rl.KeyBackspace) {
		from := v.tune.from
		if shift {
			v.retune("every setting put back", func(s *tunables) { *s = cloneTunables(from) })
		} else {
			v.retune(r.group+" "+r.name+" put back", func(s *tunables) {
				if r.colour {
					r.setColour(s, r.colourOf(&from))
				} else {
					r.set(s, r.value(&from))
				}
			})
		}
	}
}

// typedSetting sets the chosen setting to what was typed.
func (v *viewer) typedSetting(text string) {
	rows := tuneRows(ptr(tunedNow()))
	r := rows[min(v.tune.row, len(rows)-1)]
	if r.colour {
		text = typedColour(text)
		v.retune(r.group+" "+r.name, func(s *tunables) { r.setColour(s, text) })
		return
	}
	n, ok := typed(text)
	if !ok {
		v.ed.say(fmt.Sprintf("%q is not a number", text), true)
		return
	}
	v.retune(r.group+" "+r.name, func(s *tunables) { r.set(s, n) })
}

// shortGroup names a row's group in the list, where room is short: a
// group found in a file by the last part of its place, an emitter by
// what it throws ("debris 1" for "moves.slam.emitters[1] (debris)").
func shortGroup(r setting) string {
	g := r.group
	if r.path == "" {
		return strings.ToUpper(g[:1]) + g[1:]
	}
	_, place, ok := strings.Cut(g, ": ")
	if !ok {
		return g
	}
	place, kind, _ := strings.Cut(place, " (")
	place = place[strings.LastIndex(place, ".")+1:]
	name, n, list := strings.Cut(strings.TrimSuffix(place, "]"), "[")
	if kind = strings.TrimSuffix(kind, ")"); kind != "" {
		name = kind
	}
	if list {
		return name + " " + n
	}
	return name
}

// typedColour gives a typed colour as the files write it: #RRGGBB in
// capitals, with or without the # typed. A word (an emitter's "ground")
// is kept as it is, in small letters, for the file's reader to judge.
func typedColour(text string) string {
	text = strings.TrimSpace(text)
	hex := strings.TrimPrefix(text, "#")
	if len(hex) == 6 && strings.Trim(strings.ToUpper(hex), "0123456789ABCDEF") == "" || strings.HasPrefix(text, "#") {
		return "#" + strings.ToUpper(hex)
	}
	return strings.ToLower(text)
}

func ptr(s tunables) *tunables { return &s }

// The tuning panel, at the right of the window, above the time bar.
func tuneRect(w, h int) rl.Rectangle {
	const top = panelTop + 20 // under the line that says the hit is shown
	return rl.NewRectangle(float32(w-panelEdge-panelWide), top, panelWide, float32(h-barBelow-24-top))
}

// tuneShown is how many rows the panel has room for.
func tuneShown(panel rl.Rectangle) int {
	return max(1, int((panel.Height-panelHeader-panelPad)/panelRow))
}

// tuneWheel moves the chosen row with the wheel and reports whether the
// panel took the wheel turn, so the same turn does not zoom the camera.
func tuneWheel(row int, wheel float32, over bool, n int) (int, bool) {
	if !over || wheel == 0 {
		return row, false
	}
	steps := int(wheel)
	if steps == 0 { // precise trackpads commonly report a fraction of one wheel notch
		if wheel > 0 {
			steps = 1
		} else {
			steps = -1
		}
	}
	return max(0, min(n-1, row-steps)), true
}

// tuneMouse lets the panel be pressed and dragged, and the wheel choose a row.
func (v *viewer) tuneMouse() bool {
	if !v.tune.on {
		return false
	}
	panel := tuneRect(rl.GetScreenWidth(), rl.GetScreenHeight())
	at := rl.GetMousePosition()
	rows := tuneRows(ptr(tunedNow()))
	shown := tuneShown(panel)
	over := rl.CheckCollisionPointRec(at, panel)
	var wheelUsed bool
	v.tune.row, wheelUsed = tuneWheel(v.tune.row, rl.GetMouseWheelMove(), over, len(rows))
	// Keep the chosen row in view.
	if v.tune.row < v.tune.top {
		v.tune.top = v.tune.row
	}
	if v.tune.row >= v.tune.top+shown {
		v.tune.top = v.tune.row - shown + 1
	}
	v.tune.top = max(0, min(v.tune.top, len(rows)-shown))
	if !rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		v.tune.drag = false
		return wheelUsed
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) && over && !v.scrubbing {
		v.panelHeld = true
		i := int((at.Y-panel.Y-panelHeader)/panelRow) + v.tune.top
		if at.Y >= panel.Y+panelHeader && i >= 0 && i < len(rows) {
			v.tune.row = i
			row := rowRect(panel, i-v.tune.top)
			grab := sliderRect(row)
			grab.Y, grab.Height = grab.Y-6, grab.Height+12
			v.tune.drag = !rows[i].colour && rl.CheckCollisionPointRec(at, grab)
			if v.tune.drag {
				v.tune.dragChanged = false
				v.tune.dragFrom = cloneTunables(tunedNow())
			}
		}
	}
	if v.tune.drag {
		r := rows[v.tune.row]
		s := sliderRect(rowRect(panel, v.tune.row-v.tune.top))
		share := float64(max(0, min(1, (at.X-s.X)/s.Width)))
		want := r.lo + share*(r.hi-r.lo)
		v.dragSetting(r, want)
	}
	return wheelUsed
}

// dragSetting applies one position of a slider drag. The settings at the
// press are recorded only when the drag first reaches a valid new value.
func (v *viewer) dragSetting(r setting, want float64) {
	current := tunedNow()
	next := cloneTunables(current)
	r.set(&next, want)
	if r.value(&next) == r.value(&current) {
		return
	}
	checked, err := checkTunables(next)
	if err != nil {
		v.ed.say(err.Error(), true)
		return
	}
	if !v.tune.dragChanged {
		before := cloneTunables(v.tune.dragFrom)
		v.ed.undo = append(v.ed.undo, snapshot{settings: &before})
		v.ed.redo = nil
		v.tune.dragChanged = true
	}
	checked.use()
	v.ed.tuned = true
	v.relayout()
	v.ed.say(r.group+" "+r.name, false)
}

// drawTune draws the tuning panel.
func (v *viewer) drawTune() {
	if !v.tune.on {
		return
	}
	s := tunedNow()
	rows := tuneRows(&s)
	panel := tuneRect(rl.GetScreenWidth(), rl.GetScreenHeight())
	rl.DrawRectangleRec(panel, panelBack)
	rl.DrawRectangleLinesEx(panel, 1, ink)
	rl.DrawText("EFFECT SETTINGS", int32(panel.X+panelPad), int32(panel.Y+6), 16, ink)
	shown := tuneShown(panel)
	first := v.tune.top
	group := ""
	if v.tune.row < len(rows) {
		group = rows[v.tune.row].group // the chosen row's: a group may be short
	}
	rl.DrawText(fmt.Sprintf("%s   (%d to %d of %d)", group, first+1, min(len(rows), first+shown), len(rows)), int32(panel.X+panelPad), int32(panel.Y+26), 14, ink)
	for i := first; i < len(rows) && i < first+shown; i++ {
		r := rows[i]
		row := rowRect(panel, i-first)
		if i == v.tune.row {
			rl.DrawRectangleRec(row, panelChosen)
		}
		y := int32(row.Y + 4)
		value := r.shown(&s)
		if i == v.tune.row && v.tune.typing {
			value = v.tune.text + "_"
		}
		vx := int32(row.X + panelPad + panelName + panelValue - 8 - float32(rl.MeasureText(value, 14)))
		name := r.name
		if i == first || rows[i-1].group != r.group {
			if i != first {
				rl.DrawLineEx(rl.NewVector2(row.X+2, row.Y), rl.NewVector2(row.X+row.Width-2, row.Y), 1, ink)
			}
			// The group, cut short before the name is: the line at the
			// top gives the chosen row's group whole.
			g := shortGroup(r)
			for int32(row.X+panelPad)+rl.MeasureText(g+": "+name, 14) > vx-6 && len(g) > 3 {
				g = g[:len(g)-4] + ".."
			}
			name = g + ": " + name
		}
		for int32(row.X+panelPad)+rl.MeasureText(name, 14) > vx-6 && len(name) > 4 {
			name = name[:len(name)-3] + ".." // leave room for the value
		}
		rl.DrawText(name, int32(row.X+panelPad), y+1, 14, ink)
		c := ink
		if !r.same(&s, &v.tune.from) {
			c = hitInk // changed since the panel opened
		}
		rl.DrawText(value, vx, y+1, 14, c)
		sl := sliderRect(row)
		if r.colour {
			if col, err := impact.HexColour(r.colourOf(&s)); err == nil {
				rl.DrawRectangleRec(sl, col)
				rl.DrawRectangleLinesEx(sl, 1, ink)
			}
			continue
		}
		rl.DrawRectangleRec(sl, barBack)
		share := float32((r.value(&s) - r.lo) / (r.hi - r.lo))
		knob := sl.X + sl.Width*max(0, min(1, share))
		rl.DrawRectangleRec(rl.NewRectangle(knob-3, sl.Y-4, 6, sl.Height+8), jointInk)
	}
}

// saveSettings writes into the -data folder each settings file whose
// settings differ from the folder's (or, with no file, the program's).
func saveSettings() ([]string, error) {
	now := tunedNow()
	type file struct {
		name    string
		b       []byte
		builtIn func() ([]byte, error)
		clean   func(string, []byte) ([]byte, error)
	}
	files := []file{
		{"effects/impact.json", impact.WriteSettings(now.FX),
			func() ([]byte, error) { s, err := impact.BuiltInSettings(); return impact.WriteSettings(s), err },
			func(p string, b []byte) ([]byte, error) {
				s, err := impact.ReadSettings(p, b)
				return impact.WriteSettings(s), err
			}},
		{"effects/vfx.json", impact.WriteVFX(now.VFX),
			func() ([]byte, error) { s, err := impact.BuiltInVFX(); return impact.WriteVFX(s), err },
			func(p string, b []byte) ([]byte, error) {
				s, err := impact.ReadVFX(p, b)
				return impact.WriteVFX(s), err
			}},
		{"effects/emitters.json", impact.WriteEmitters(now.Emit),
			func() ([]byte, error) { s, err := impact.BuiltInEmitters(); return impact.WriteEmitters(s), err },
			func(p string, b []byte) ([]byte, error) {
				s, err := impact.ReadEmitters(p, b)
				return impact.WriteEmitters(s), err
			}},
		{"effects/marks.json", impact.WriteMarks(now.Marks),
			func() ([]byte, error) { s, err := impact.BuiltInMarks(); return impact.WriteMarks(s), err },
			func(p string, b []byte) ([]byte, error) {
				s, err := impact.ReadMarks(p, b)
				return impact.WriteMarks(s), err
			}},
		{"viewmodel/viewmodel.json", viewmodel.Write(now.View),
			func() ([]byte, error) { s, err := viewmodel.BuiltIn(); return viewmodel.Write(s), err },
			func(p string, b []byte) ([]byte, error) {
				s, err := viewmodel.Read(p, b)
				return viewmodel.Write(s), err
			}},
	}
	type write struct {
		path string
		b    []byte
	}
	var writes []write
	// Validate and compare every file before writing any of them. Comparing
	// their canonical forms means whitespace and object formatting are not
	// mistaken for a settings change.
	for _, f := range files {
		path := filepath.Join(devData.Path(), filepath.FromSlash(f.name))
		want, err := f.clean(path, f.b)
		if err != nil {
			return nil, err
		}
		was, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			was, err = f.builtIn()
		}
		if err != nil {
			return nil, err
		}
		// A file the game cannot read (a mistake made while editing it by
		// hand) is not the same settings: the good ones are written over it.
		if was, err = f.clean(path, was); err != nil {
			was = nil
		}
		if !bytes.Equal(was, want) {
			writes = append(writes, write{path, want})
		}
	}
	var saved []string
	for _, f := range writes {
		if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
			return saved, err
		}
		if err := writeFileWhole(f.path, f.b); err != nil {
			return saved, err
		}
		saved = append(saved, f.path)
	}
	return saved, nil
}
