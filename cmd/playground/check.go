package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/animcheck"
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Checks as JSON (#220): -check FILE writes, for each frame of the
// movement (1/60 s) or each -at moment, the numbers the window's readouts
// show at that moment: the time and the part, HIT, the edge against the
// path, the shield on screen and the fist, the planted feet, and the
// warnings. The window is not shown, and nothing is drawn: each number is
// worked out the way the window works it out. The same command writes the
// same file.

// checkFile is what -check writes.
type checkFile struct {
	Model    string       `json:"model"`
	Motion   string       `json:"motion"`
	View     string       `json:"view"`
	Holds    checkHolds   `json:"holds"`
	Limit    float64      `json:"edge_vs_path_limit_deg"`
	Warnings []string     `json:"warnings"`
	Frames   []checkFrame `json:"frames"`
}

type checkHolds struct {
	Main string `json:"main_hand"`
	Off  string `json:"off_hand"`
}

// checkFrame is one moment.
type checkFrame struct {
	MS    float64      `json:"ms"`
	Phase string       `json:"phase"`
	Hit   bool         `json:"hit"`
	Third *checkView   `json:"third_person,omitempty"`
	First *checkFirst  `json:"first_person,omitempty"`
	Feet  [2]checkFoot `json:"feet"`
	// FirstPersonFollows warns about body joints the first-person keys
	// leave to third-person keys at this moment (pose.FPBodyWarnings).
	FirstPersonFollows []string `json:"first_person_follows,omitempty"`
}

// checkView is the edge against the path in one view. Edge is null when
// the blade is still or there is no blade.
type checkView struct {
	Edge  *float64 `json:"edge_vs_path_deg"`
	Still bool     `json:"edge_still,omitempty"`
	Over  bool     `json:"edge_over_limit,omitempty"`
	Words string   `json:"edge_words,omitempty"`
}

// checkFirst is the first-person view's numbers.
type checkFirst struct {
	checkView
	Shield      string   `json:"shield"` // "on screen", "none", "behind the eye", "off screen"
	ShieldPct   *float64 `json:"shield_on_screen_pct"`
	ShieldTop   *float64 `json:"shield_height_from_top_pct"`
	FistHidden  *bool    `json:"fist_hidden"`
	FistShown   int      `json:"fist_points_shown"`
	FistTried   int      `json:"fist_points_tried"`
	FistWords   string   `json:"fist_words,omitempty"`
	ShieldWords []string `json:"shield_words,omitempty"`
}

// checkFoot is a foot, as -feet marks it.
type checkFoot struct {
	Side    string  `json:"side"`
	Planted bool    `json:"planted"`
	Slide   float64 `json:"slide_blocks"`
}

func (e edgeAngle) check() checkView {
	c := checkView{Still: e.still, Over: e.over(), Words: e.words()}
	if e.ok && !e.still {
		d := round3(e.deg)
		c.Edge = &d
	}
	return c
}

// round3 keeps three decimals: the file stays readable and the same on
// every computer.
func round3(v float64) float64 { return math.Round(v*1000) / 1000 }

// personNow gives the character as the window draws it at the moment
// shown, outside the pose set by hand.
func (v *viewer) personNow() *figure.Figure {
	m := &v.models[v.model]
	who := &figure.Figure{Model: m, Sun: v.sun}
	who.Pose = v.anim.Pose()
	who.Yaw = float32(v.anim.Facing())
	who.Main, who.Off = handsIn(&who.Pose, m, v.items, v.hold)
	return who
}

// firstBox gives the first-person view's box in a window of a size, for a
// view: the whole window, or its right half side by side.
func firstBox(view int, sw, sh float32) (x, y, w, h float32) {
	if view == bothView {
		b := fpBox(sw/2, 0, sw/2, sh)
		return b.X, b.Y, b.Width, b.Height
	}
	b := fpBox(0, 0, sw, sh)
	return b.X, b.Y, b.Width, b.Height
}

// writeCheck writes the checks of the movement shown to a file: at each
// -at moment, or at every frame from its start to its end.
func (v *viewer) writeCheck(path string, at []string, sw, sh float32) error {
	if v.beast.Kind != nil || v.clip == nil {
		return errors.New("-check is for a person's movement: a creature has no blade, shield or first-person view")
	}
	shots, err := v.snapShots(at)
	if err != nil {
		return err
	}
	if len(shots) == 0 {
		if shots, err = v.frameShots(defaultFPS); err != nil {
			return err
		}
	}
	m := &v.models[v.model]
	main, off := hands(m, v.items, v.hold)
	name := func(it *figure.Item) string {
		if it == nil {
			return ""
		}
		return it.Name
	}
	out := checkFile{
		Model: m.Name, Motion: v.motions[v.motion], View: []string{"third", "first", "both"}[v.view],
		Holds: checkHolds{Main: name(main), Off: name(off)}, Limit: animcheck.Current().EdgeLimit,
		Warnings: v.gearWarnings(), Frames: make([]checkFrame, 0, len(shots)),
	}
	if out.Warnings == nil {
		out.Warnings = []string{}
	}
	for i, s := range shots {
		v.jumpForShot(s, i)
		out.Frames = append(out.Frames, v.checkNow(sw, sh))
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: %d moments of %s, %s\n", path, len(out.Frames), out.Motion, out.Model)
	return nil
}

// checkNow works out the checks at the moment shown.
func (v *viewer) checkNow(sw, sh float32) checkFrame {
	_, into := v.clip.cycle(v.clock)
	phase, hit := v.phase()
	f := checkFrame{MS: round3(into * 1000), Phase: phase, Hit: hit}
	who := v.personNow()
	if v.view != firstView {
		c := v.edgeNow(who).check()
		f.Third = &c
	}
	if v.view != thirdView {
		f.First = v.checkFirst(who, sw, sh)
	}
	for side, ft := range v.anim.Feet() {
		f.Feet[side] = checkFoot{Side: []string{"right", "left"}[side], Planted: ft.Planted, Slide: round3(ft.Slide*1000) / 1000}
	}
	f.FirstPersonFollows = v.fpFollows()
	return f
}

// checkFirst works out the first-person view's numbers, as drawFirst does
// for its readout.
func (v *viewer) checkFirst(who *figure.Figure, sw, sh float32) *checkFirst {
	l, yaw, pitch := eyeLens(0, 0)
	_, _, w, h := firstBox(v.view, sw, sh)
	p, off := v.firstPose(who)
	fp := viewmodelOf(who, p, off, v.anim.Gait(), v.fx.reduced, yaw, pitch)
	firstAt := func(p pose.Pose, off pose.Offsets, g pose.Gait) *figure.FirstPerson {
		return viewmodelOf(who, p, off, g, v.fx.reduced, yaw, pitch)
	}
	c := &checkFirst{checkView: v.edgeNowFirst(firstAt).check()}
	s := measureShield(fp, l, float64(int32(w)), float64(int32(h)))
	switch {
	case !s.held:
		c.Shield = "none"
	case s.behind:
		c.Shield = "behind the eye"
	case s.off:
		c.Shield = "off screen"
	default:
		c.Shield = "on screen"
	}
	if s.held && !s.behind {
		a, t := round3(100*s.area), round3(100*s.top)
		c.ShieldPct, c.ShieldTop = &a, &t
	}
	if s.held {
		hidden := s.fist == 0
		c.FistHidden, c.FistShown, c.FistTried, c.FistWords = &hidden, s.fist, s.tried, fistWords(s.fist, s.tried)
	}
	saved := v.fp.shield
	v.fp.shield = s
	for _, l := range v.firstWords() {
		if strings.HasPrefix(l, "shield") || strings.HasPrefix(l, "no shield") || strings.Contains(l, "of its height") {
			c.ShieldWords = append(c.ShieldWords, l)
		}
	}
	v.fp.shield = saved
	return c
}

// fpFollows gives the warnings about body joints the clip's first-person
// keys leave to its third-person keys at the moment shown.
func (v *viewer) fpFollows() []string {
	if v.clip == nil {
		return nil
	}
	a := v.clip.edited()
	if a == nil || len(a.FP) == 0 {
		return nil
	}
	t, ok := v.clipTime()
	if !ok {
		return nil
	}
	return a.FPBodyWarnings(t)
}

// clipTime gives the time in the clip shown, in seconds from its start,
// that the moment shown plays, as editingIn gives it while posing, and
// whether one does: not in the rest after an action.
func (v *viewer) clipTime() (float64, bool) {
	if v.clip == nil || v.beast.Kind != nil || v.clip.edited() == nil {
		return 0, false
	}
	_, into := v.clip.cycle(v.clock)
	if s := v.clip.m.Stance; v.clip.m.Act == nil {
		return math.Min(into, s.Length()), true
	}
	if into >= v.clip.phaseEnds()[2]-nearly {
		return 0, false
	}
	return v.clip.actionTime(into), true
}
