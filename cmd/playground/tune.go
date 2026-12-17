package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
)

// Tuning the effects (issue #131): T opens a panel of every number of the
// effect settings, each with a slider, beside the hit preview. A change
// plays at once, can be taken back with the clip editor's undo, and Ctrl S
// saves it into the -data folder as effects/impact.json. See "Tuning the
// effects" in docs/playground.md.

// setting is one value of the effect settings that can be tuned.
type setting struct {
	group, name string
	lo, hi      float64 // the slider's ends; a typed value may go past them where the file allows
	whole       bool    // a count, set in whole numbers
	colour      bool    // a colour, typed as #RRGGBB
	num         func(s *tunables) *float64
	count       func(s *tunables) *int
	text        func(s *tunables) *string
}

// value gives a setting's value as a number (0 for a colour).
func (t setting) value(s *tunables) float64 {
	switch {
	case t.num != nil:
		return *t.num(s)
	case t.count != nil:
		return float64(*t.count(s))
	}
	return 0
}

// set sets a setting to a number, rounded for a count.
func (t setting) set(s *tunables, v float64) {
	switch {
	case t.num != nil:
		*t.num(s) = v
	case t.count != nil:
		*t.count(s) = int(math.Round(v))
	}
}

// shown gives a setting's value as the panel shows it.
func (t setting) shown(s *tunables) string {
	if t.colour {
		return *t.text(s)
	}
	v := t.value(s)
	if t.whole {
		return fmt.Sprintf("%d", int(math.Round(v)))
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
			setting{group: g, name: "pieces", hi: 40, whole: true, count: func(s *tunables) *int { return &of(s).Pieces }},
			setting{group: g, name: "puffs", hi: 16, whole: true, count: func(s *tunables) *int { return &of(s).Puffs }},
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
	f("debris", "life ms", 2000, func(s *tunables) *float64 { return &s.FX.Debris.LifeMS })
	f("debris", "whole ms", 2000, func(s *tunables) *float64 { return &s.FX.Debris.WholeMS })
	f("debris", "gravity", 60, func(s *tunables) *float64 { return &s.FX.Debris.Gravity })
	f("debris", "out least", 12, func(s *tunables) *float64 { return &s.FX.Debris.OutBlocksS[0] })
	f("debris", "out most", 12, func(s *tunables) *float64 { return &s.FX.Debris.OutBlocksS[1] })
	f("debris", "up least", 12, func(s *tunables) *float64 { return &s.FX.Debris.UpBlocksS[0] })
	f("debris", "up most", 12, func(s *tunables) *float64 { return &s.FX.Debris.UpBlocksS[1] })
	f("debris", "spread rad", math.Pi, func(s *tunables) *float64 { return &s.FX.Debris.SpreadRadians })
	for i := range s.FX.Debris.SizesBlocks {
		f("debris", fmt.Sprintf("size %d", i+1), 1, func(s *tunables) *float64 {
			if i >= len(s.FX.Debris.SizesBlocks) {
				return new(float64) // the list was made shorter by undo or a read
			}
			return &s.FX.Debris.SizesBlocks[i]
		})
	}
	f("debris", "spin turns/s", 6, func(s *tunables) *float64 { return &s.FX.Debris.SpinTurnsS })
	f("debris", "bounce", 1, func(s *tunables) *float64 { return &s.FX.Debris.BounceShare })
	f("debris", "edge shade", 1, func(s *tunables) *float64 { return &s.FX.Debris.EdgeShade })
	n("debris", "most", 1, 256, func(s *tunables) *int { return &s.FX.Debris.Most })
	f("dust", "life ms", 2000, func(s *tunables) *float64 { return &s.FX.Dust.LifeMS })
	f("dust", "rise blocks", 2, func(s *tunables) *float64 { return &s.FX.Dust.RiseBlocks })
	f("dust", "size start", 3, func(s *tunables) *float64 { return &s.FX.Dust.SizeBlocks[0] })
	f("dust", "size end", 3, func(s *tunables) *float64 { return &s.FX.Dust.SizeBlocks[1] })
	f("dust", "spread blocks", 3, func(s *tunables) *float64 { return &s.FX.Dust.SpreadBlocks })
	n("dust", "most", 1, 128, func(s *tunables) *int { return &s.FX.Dust.Most })
	f("flash", "opacity", 1, func(s *tunables) *float64 { return &s.FX.Flash.Opacity })
	c("flash", "colour", func(s *tunables) *string { return &s.FX.Flash.Colour })
	n("cracks", "blocks", 0, 24, func(s *tunables) *int { return &s.FX.Cracks.Blocks })
	f("cracks", "stay ms", 60000, func(s *tunables) *float64 { return &s.FX.Cracks.StayMS })
	f("cracks", "fade ms", 5000, func(s *tunables) *float64 { return &s.FX.Cracks.FadeMS })
	n("cracks", "most", 1, 256, func(s *tunables) *int { return &s.FX.Cracks.Most })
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
	n("crack depth (vfx)", "heavy parts", 0, 8, func(s *tunables) *int { return &s.VFX.CrackDepth.HeavyParts })
	n("crack depth (vfx)", "middle extra parts", 0, 8, func(s *tunables) *int { return &s.VFX.CrackDepth.MiddleExtraParts })
	n("crack depth (vfx)", "deepest parts", 1, 8, func(s *tunables) *int { return &s.VFX.CrackDepth.DeepestParts })
	n("crack depth (vfx)", "stage 1 most parts", 0, 8, func(s *tunables) *int { return &s.VFX.CrackDepth.Stage1MostParts })
	n("crack depth (vfx)", "stage 2 most parts", 0, 8, func(s *tunables) *int { return &s.VFX.CrackDepth.Stage2MostParts })
	f("crack depth (vfx)", "lift blocks", 0.1, func(s *tunables) *float64 { return &s.VFX.CrackDepth.LiftBlocks })
	for _, q := range []struct {
		name string
		of   func(*tunables) *impact.QualityCaps
	}{
		{"low", func(s *tunables) *impact.QualityCaps { return &s.VFX.Quality.Low }},
		{"off", func(s *tunables) *impact.QualityCaps { return &s.VFX.Quality.Off }},
	} {
		of, g := q.of, "quality "+q.name+" (vfx)"
		n(g, "debris per hit", 0, 64, func(s *tunables) *int { return &of(s).DebrisPerHitMost })
		n(g, "debris at once", 0, 256, func(s *tunables) *int { return &of(s).DebrisMost })
		n(g, "dust at once", 0, 128, func(s *tunables) *int { return &of(s).DustMost })
	}
	for _, side := range []string{"right", "left"} {
		left := side == "left"
		for _, fl := range viewmodel.Fields {
			rows = append(rows, setting{group: "first person: " + side, name: fl.Name, lo: fl.Lo, hi: fl.Hi,
				num: func(s *tunables) *float64 { return fl.Of(s.View.Side(left)) }})
		}
	}
	for _, fl := range viewmodel.GripFields {
		rows = append(rows, setting{group: "first person: shield grip", name: fl.Name, lo: fl.Lo, hi: fl.Hi,
			num: func(s *tunables) *float64 { return fl.Of(&s.View.ShieldGrip) }})
	}
	for _, fl := range viewmodel.MotionFields {
		rows = append(rows, setting{group: "first person: motion", name: fl.Name, lo: fl.Lo, hi: fl.Hi,
			num: func(s *tunables) *float64 { return fl.Of(&s.View.Motion) }})
	}
	return rows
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
	FX   impact.Settings
	VFX  impact.VFX
	View viewmodel.Settings
}

// tunedNow gives what is in use.
func tunedNow() tunables {
	return tunables{FX: impact.Tuned(), VFX: impact.TunedVFX(), View: viewmodel.Tuned()}
}

// cloneTunables copies settings, sharing nothing.
func cloneTunables(t tunables) tunables {
	t.FX.Debris.SizesBlocks = append([]float64(nil), t.FX.Debris.SizesBlocks...)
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
	return tunables{FX: fx, VFX: vfx, View: view}, nil
}

// use puts checked settings in use.
func (t tunables) use() {
	impact.Use(t.FX)
	impact.UseVFX(t.VFX)
	viewmodel.Use(t.View)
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
					*r.text(s) = *r.text(&from)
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
		text = strings.ToUpper(strings.TrimSpace(text))
		if !strings.HasPrefix(text, "#") {
			text = "#" + text
		}
		v.retune(r.group+" "+r.name, func(s *tunables) { *r.text(s) = text })
		return
	}
	n, ok := typed(text)
	if !ok {
		v.ed.say(fmt.Sprintf("%q is not a number", text), true)
		return
	}
	v.retune(r.group+" "+r.name, func(s *tunables) { r.set(s, n) })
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
	if first < len(rows) {
		group = rows[first].group
	}
	rl.DrawText(fmt.Sprintf("%s   (%d to %d of %d)", group, first+1, min(len(rows), first+shown), len(rows)), int32(panel.X+panelPad), int32(panel.Y+26), 14, ink)
	for i := first; i < len(rows) && i < first+shown; i++ {
		r := rows[i]
		row := rowRect(panel, i-first)
		if i == v.tune.row {
			rl.DrawRectangleRec(row, panelChosen)
		}
		y := int32(row.Y + 4)
		name := r.name
		if i == first || rows[i-1].group != r.group {
			name = strings.ToUpper(r.group[:1]) + r.group[1:] + ": " + r.name
		}
		for rl.MeasureText(name, 14) > panelName+panelValue-12 && len(name) > 4 {
			name = name[:len(name)-2] + "…"
		}
		rl.DrawText(name, int32(row.X+panelPad), y+1, 14, ink)
		value := r.shown(&s)
		if i == v.tune.row && v.tune.typing {
			value = v.tune.text + "_"
		}
		c := ink
		if r.colour && *r.text(&s) != *r.text(&v.tune.from) || !r.colour && r.value(&s) != r.value(&v.tune.from) {
			c = hitInk // changed since the panel opened
		}
		vx := int32(row.X + panelPad + panelName + panelValue - 8 - float32(rl.MeasureText(value, 14)))
		rl.DrawText(value, vx, y+1, 14, c)
		sl := sliderRect(row)
		if r.colour {
			if col, err := impact.HexColour(*r.text(&s)); err == nil {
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
