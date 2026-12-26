package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"

	"github.com/TysonLabs/emberkeep/cmd/internal/animcheck"
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
)

// Checks as JSON (#220): -check FILE writes, for each frame of the
// movement (1/60 s) or each -at moment, the numbers the window's readouts
// show at that moment: the time and the part, HIT, the edge against the
// path, the planted feet, and the warnings. The window is not shown, and nothing is drawn: each number is
// worked out the way the window works it out. The same command writes the
// same file.

// checkFile is what -check writes.
type checkFile struct {
	Model    string       `json:"model"`
	Motion   string       `json:"motion"`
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
	Third checkView    `json:"third_person"`
	Feet  [2]checkFoot `json:"feet"`
}

// checkView is the edge against the path. Edge is null when
// the blade is still or there is no blade.
type checkView struct {
	Edge  *float64 `json:"edge_vs_path_deg"`
	Still bool     `json:"edge_still,omitempty"`
	Over  bool     `json:"edge_over_limit,omitempty"`
	Words string   `json:"edge_words,omitempty"`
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

// writeCheck writes the checks of the movement shown to a file: at each
// -at moment, or at every frame from its start to its end.
func (v *viewer) writeCheck(path string, at []string) error {
	if v.beast.Kind != nil || v.clip == nil {
		return errors.New("-check is for a person's movement: a creature has no blade or shield")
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
		Model: m.Name, Motion: v.motions[v.motion],
		Holds: checkHolds{Main: name(main), Off: name(off)}, Limit: animcheck.Current().EdgeLimit,
		Warnings: v.gearWarnings(), Frames: make([]checkFrame, 0, len(shots)),
	}
	if out.Warnings == nil {
		out.Warnings = []string{}
	}
	for _, s := range shots {
		v.jumpForShot(s)
		out.Frames = append(out.Frames, v.checkNow())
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
func (v *viewer) checkNow() checkFrame {
	_, into := v.clip.cycle(v.clock)
	phase, hit := v.phase()
	f := checkFrame{MS: round3(into * 1000), Phase: phase, Hit: hit, Third: v.edgeNow(v.personNow()).check()}
	for side, ft := range v.anim.Feet() {
		f.Feet[side] = checkFoot{Side: []string{"right", "left"}[side], Planted: ft.Planted, Slide: round3(ft.Slide*1000) / 1000}
	}
	return f
}
