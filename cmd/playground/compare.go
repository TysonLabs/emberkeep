package main

import (
	"errors"
	"fmt"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/datadir"
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The compare view (#220): two clips, or the same movement from two data
// folders, at the same moment. A is what the window shows anyway; B is
// -compare's movement (a version, such as slash_v2) and -compare-data's
// folder. Side by side, each has half the window; overlaid, B is laid at
// half strength over A, so where the two match the picture is solid and
// where they differ each shows faint. Shift C changes between the two.

// The ways to compare.
const (
	compareSide = iota
	compareOverlay
)

// compareModeNames are the compare modes as -compare-mode takes them.
var compareModeNames = []string{"side", "overlay"}

// comparing is what the compare view keeps.
type comparing struct {
	on     bool
	mode   int
	motion string // B's movement, or "" for A's
	// data is B's data folder (-compare-data), or nil for A's; dataPath is
	// where it was read from.
	data      *datadir.Set
	dataPath  string
	dataWorld dataWorld // B's clips, placement and blending, with data
	b         side      // B's own state, kept between frames
	bLast     float64
	aClip     *clip // A's clip B was laid out for: a new one lays B out again
}

// side is what the window keeps of one clip of a compare view: the fields
// of the viewer that belong to the movement shown.
type side struct {
	clip   *clip
	anim   pose.Animator
	mo     moment
	onion  onion
	fp     firstPerson
	canvas figure.Canvas
	landed float64
}

// sideOf takes the viewer's side state.
func sideOf(v *viewer) side {
	return side{clip: v.clip, anim: v.anim, mo: v.mo, onion: v.onion, fp: v.fp, canvas: v.side, landed: v.landed}
}

// put puts a side's state in the viewer.
func (s side) put(v *viewer) {
	v.clip, v.anim, v.mo, v.onion, v.fp, v.side, v.landed = s.clip, s.anim, s.mo, s.onion, s.fp, s.canvas, s.landed
}

// dataWorld is what a data folder puts in use that B's clip plays by: each
// clip's keys and timing, the first-person placement and the blending.
type dataWorld struct {
	clips map[*pose.Action]pose.ClipState
	view  viewmodel.Settings
	blend *pose.Blending
}

// worldNow takes what is in use.
func worldNow() dataWorld {
	w := dataWorld{clips: map[*pose.Action]pose.ClipState{}, view: viewmodel.Tuned(), blend: pose.BlendingInUse()}
	for _, a := range pose.AllClips() {
		w.clips[a] = a.State()
	}
	for _, a := range pose.Versions {
		w.clips[a] = a.State()
	}
	return w
}

// worldOf gives what a data folder puts in use: its clip for each clip in
// use (a new movement it does not have keeps its own), its placement and
// its blending.
func worldOf(set *datadir.Set) dataWorld {
	w := dataWorld{clips: map[*pose.Action]pose.ClipState{}, view: set.View, blend: set.Blending}
	for name, a := range pose.AllClips() {
		if c := set.Clips[name]; c != nil {
			w.clips[a] = c.State()
		}
	}
	for name, a := range pose.Versions {
		if c := set.Versions[name]; c != nil {
			w.clips[a] = c.State()
		}
	}
	return w
}

// use puts a data world in use.
func (w dataWorld) use() {
	for a, s := range w.clips {
		a.SetState(s)
	}
	viewmodel.Use(w.view)
	pose.UseBlending(w.blend)
}

// compareOptions are the compare options, as main reads them.
type compareOptions struct {
	motion, data, mode string
}

// startCompare sets the compare view up from its options, for the
// movement A shows. It says why the options do not go together.
func (v *viewer) startCompare(o compareOptions) error {
	if o.motion == "" && o.data == "" {
		if o.mode != "" {
			return errors.New("-compare-mode goes with -compare or -compare-data")
		}
		return nil
	}
	if v.models[v.model].Kind != nil {
		return errors.New("-compare shows a person's movements; a creature has no versions yet")
	}
	c := comparing{on: true}
	if o.mode != "" {
		c.mode = -1
		for i, n := range compareModeNames {
			if n == o.mode {
				c.mode = i
			}
		}
		if c.mode < 0 {
			return fmt.Errorf("-compare-mode %q: it is side or overlay", o.mode)
		}
	}
	if o.motion != "" {
		if _, ok := pose.Motions[o.motion]; !ok {
			return fmt.Errorf("-compare: there is no movement called %q", o.motion)
		}
		c.motion = o.motion
	}
	if o.data != "" {
		set, err := datadir.Read(o.data)
		if err != nil {
			return fmt.Errorf("-compare-data: %w", err)
		}
		c.data, c.dataPath, c.dataWorld = set, o.data, worldOf(set)
	}
	v.cmp = c
	v.restartB()
	return nil
}

// bMotion names the movement B plays.
func (v *viewer) bMotion() string {
	if v.cmp.motion != "" {
		return v.cmp.motion
	}
	return v.motions[v.motion]
}

// restartB lays B's movement out again, at A's time: when the compare view
// starts, and when A's movement, character or hit preview changes.
func (v *viewer) restartB() {
	if !v.cmp.on || v.clip == nil {
		return
	}
	m := pose.Motions[v.bMotion()]
	v.asB(func() {
		v.clip = newClipWith(m, v.models[v.model].Body, v.bladed(v.fx))
		v.show(v.clip.at(v.clock))
	})
	v.cmp.bLast, v.cmp.aClip = v.clock, v.clip
}

// asB runs do with B's state in the viewer: its movement, moment, paths
// and canvases, and with -compare-data its folder's clips in use. A's
// come back after. Posing is A's: B shows its own moment.
func (v *viewer) asB(do func()) {
	c := &v.cmp
	a := sideOf(v)
	var mine dataWorld
	if c.data != nil {
		mine = worldNow()
		c.dataWorld.use()
	}
	c.b.fp.overlay = v.fp.overlay
	posed := v.posed.on
	v.posed.on = false
	c.b.put(v)
	defer func() {
		c.b = sideOf(v)
		a.put(v)
		v.posed.on = posed
		if c.data != nil {
			mine.use()
		}
	}()
	do()
}

// followB moves B to A's time, and keeps HIT on the frame that crossed its
// hit, as A's does.
func (v *viewer) followB() {
	if !v.cmp.on || v.clip == nil {
		return
	}
	if v.cmp.b.clip == nil || v.cmp.aClip != v.clip {
		v.restartB() // A's movement, character, clip or hit preview changed
	}
	from, to := v.cmp.bLast, v.clock
	v.asB(func() {
		if to > from && v.clip.hitBetween(from, to) {
			v.landed = to
		}
		v.show(v.clip.at(to))
	})
	v.cmp.bLast = to
}

// phaseB names the part of B's playing at A's time, and whether to show
// HIT.
func (v *viewer) phaseB() (phase string, hit bool) {
	v.asB(func() { phase, hit = v.phase() })
	return phase, hit
}

// drawScenes draws the character and its world: as the view shows it,
// or the two of a compare view.
func (v *viewer) drawScenes(st *stage, carved *carvedGround, frame int) error {
	sw, sh := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	whole := rl.NewRectangle(0, 0, sw, sh)
	if !v.cmp.on || v.models[v.model].Kind != nil {
		return v.drawWorld(st, carved, frame, whole, false)
	}
	v.followB()
	a, b := compareRegions(whole, v.view, v.cmp.mode)
	if err := v.drawWorld(st, carved, frame, a, false); err != nil {
		return err
	}
	var err error
	v.asB(func() { err = v.drawWorld(st, carved, frame, b, v.cmp.mode == compareOverlay) })
	if err != nil {
		return err
	}
	v.drawCompareLabels(a, b)
	return nil
}

// compareRegions gives where A and B are drawn: the whole window for both
// when overlaid; side by side, the left half and the right, or with both
// views (first and third person) the top half and the bottom.
func compareRegions(whole rl.Rectangle, view, mode int) (a, b rl.Rectangle) {
	switch {
	case mode == compareOverlay:
		return whole, whole
	case view == bothView:
		h := whole.Height / 2
		return rl.NewRectangle(whole.X, whole.Y, whole.Width, h), rl.NewRectangle(whole.X, whole.Y+h, whole.Width, h)
	}
	w := whole.Width / 2
	return rl.NewRectangle(whole.X, whole.Y, w, whole.Height), rl.NewRectangle(whole.X+w, whole.Y, w, whole.Height)
}

// ghostTint is the tint a canvas is laid with: half strength for a ghost.
func ghostTint(ghost bool) rl.Color {
	if ghost {
		return rl.NewColor(255, 255, 255, 128)
	}
	return rl.White
}

// compareWords names A and B, and B's part and HIT at the moment shown.
func (v *viewer) compareWords() (a, b string) {
	a = "A: " + v.motions[v.motion]
	b = "B: " + v.bMotion()
	if devData != nil {
		a += " (" + devData.Path() + ")"
	}
	if v.cmp.data != nil {
		b += " (" + v.cmp.dataPath + ")"
	} else if devData != nil {
		b += " (" + devData.Path() + ")"
	}
	phase, hit := v.phaseB()
	b += "   " + phase
	if hit {
		b += " HIT"
	}
	if v.onion.mode == onionPath && v.view != firstView {
		v.asB(func() {
			if w := v.onion.edge.words(); w != "" {
				b += "   " + w
			}
		})
	}
	if v.cmp.mode == compareOverlay {
		a += ", solid where they match"
		b += ", faint where they differ"
	}
	return a, b
}

// drawCompareLabels names A and B over their parts of the window, above
// the time bar.
func (v *viewer) drawCompareLabels(ra, rb rl.Rectangle) {
	a, b := v.compareWords()
	bar := barRect(rl.GetScreenWidth(), rl.GetScreenHeight())
	label := func(text string, r rl.Rectangle, below int32) {
		y := int32(min(r.Y+r.Height, bar.Y-graphSide-70)) - 26 - below
		w := rl.MeasureText(text, 18)
		rl.DrawRectangle(int32(r.X)+6, y-3, w+12, 24, compareBack)
		rl.DrawText(text, int32(r.X)+12, y, 18, ink)
	}
	if v.cmp.mode == compareOverlay {
		label(a, ra, 26)
		label(b, rb, 0)
		return
	}
	label(a, ra, 0)
	label(b, rb, 0)
}

// compareBack is the band under the compare view's labels.
var compareBack = rl.NewColor(236, 236, 232, 220)

// toggleCompare changes between side by side and overlaid (Shift C).
func (v *viewer) toggleCompare() {
	if !v.cmp.on {
		v.ed.say("start with -compare NAME or -compare-data DIR to compare", true)
		return
	}
	v.cmp.mode = (v.cmp.mode + 1) % len(compareModeNames)
	v.restartB() // the canvases change size
	v.ed.say("compare: "+compareModeNames[v.cmp.mode], false)
}

// unloadCompare frees B's canvases.
func (v *viewer) unloadCompare() {
	v.cmp.b.fp.world.Unload()
	v.cmp.b.fp.arms.Unload()
	v.cmp.b.canvas.Unload()
}

// compareNote is said on the terminal when B's folder is read once.
func compareNote(o compareOptions) {
	if o.data != "" {
		fmt.Fprintln(os.Stderr, "playground: -compare-data "+o.data+" is read once, at the start")
	}
}

// checkCompareOptions says why the compare options do not go with the
// others: they need a movement, and they draw the window, so they go with
// -snap and -frames-out but not with a sheet (-out) or -check.
func checkCompareOptions(o compareOptions, motion string, given []string) error {
	if o.motion == "" && o.data == "" {
		if o.mode != "" {
			return errors.New("-compare-mode goes with -compare or -compare-data")
		}
		return nil
	}
	if motion == "" {
		return errors.New("-compare and -compare-data compare a movement: give -motion (or -move, -vfx) too")
	}
	for _, f := range given {
		switch f {
		case "out", "check", "lineup", "item", "list", "telegraphs":
			return fmt.Errorf("-compare draws the window: it does not go with -%s; use -snap or -frames-out for pictures", f)
		}
	}
	return nil
}
