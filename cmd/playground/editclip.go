package main

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The clip editor (issue #131): while posing at a moment of an action, the
// pose can be keyed into the action's clip, keys added, moved, deleted and
// eased, and the hit and the ends of the phases moved to the moment shown.
// Each change plays at once, with the hit preview, and can be taken back.
// Ctrl S saves the clips changed into the -data folder, as files the game
// reads. See "Editing a clip" in docs/playground.md.

// editNoteTime is how long a note of the editor shows, in seconds.
const editNoteTime = 4.0

// keyStep and keyStepFine are how far Alt and an arrow move a key.
const (
	keyStep     = 0.010
	keyStepFine = 0.001
)

// snapshot is what a change changed, before it: an action's clip and the
// pose being set, or the effect settings when settings is not nil.
type snapshot struct {
	act      *pose.Action
	clip     pose.ClipState
	posed    pose.Pose
	settings *impact.Settings
}

// editor is what the clip editor keeps.
type editor struct {
	undo, redo []snapshot
	dirty      map[*pose.Action]bool // changed since the last save
	tuned      bool                  // the effect settings changed since the last save
	note       string
	noteFor    float64
	noteBad    bool
	posedAt    float64 // the time the pose being set was taken at
}

// say shows a note for a few seconds; bad marks a change that was refused.
func (e *editor) say(note string, bad bool) {
	e.note, e.noteFor, e.noteBad = note, editNoteTime, bad
}

// unsaved names the actions changed since the last save, in order.
func (e *editor) unsaved() []string {
	var out []string
	for a := range e.dirty {
		out = append(out, a.Name)
	}
	sort.Strings(out)
	if e.tuned {
		out = append(out, "effect settings")
	}
	return out
}

// changed reports whether anything is not saved.
func (e *editor) changed() bool { return len(e.dirty) > 0 || e.tuned }

// editing gives the action being posed and how far into it the moment is,
// when the pose is held at a moment of an action.
func (v *viewer) editing() (a *pose.Action, t float64, ok bool) {
	if !v.posed.on || v.clip == nil || v.beast.Kind != nil || v.clip.edited() == nil {
		return nil, 0, false
	}
	_, into := v.clip.cycle(v.clock)
	if s := v.clip.m.Stance; v.clip.m.Act == nil {
		return s, math.Min(into, s.Length()), true
	}
	if into >= v.clip.phaseEnds()[2]-nearly {
		return nil, 0, false // resting after the action
	}
	return v.clip.m.Act, v.clip.actionTime(into), true
}

// clockAt gives the clock's time, in this playing, of a time into the
// action: later by the hold after the hit, as the clip lays it out.
func (v *viewer) clockAt(t float64) float64 {
	start, _ := v.clip.cycle(v.clock)
	a := v.clip.m.Act
	if a == nil {
		return start + t // a stance: no hit, no hold
	}
	if hold := v.clip.fx.hold(a); hold > 0 && t > a.HitTime()+nearly {
		t += hold
	}
	return start + t
}

// change makes a change to the clip of the action being posed. A change
// that is refused changes nothing and says why.
func (v *viewer) change(done string, do func(a *pose.Action, t float64, under pose.Pose) error) {
	a, t, ok := v.editing()
	if !ok {
		v.ed.say("go to a moment of an action, and pose (P), to change its clip", true)
		return
	}
	before := snapshot{act: a, clip: a.State(), posed: v.posed.pose}
	// An action's keys are laid over the stance and the movement; the
	// stance's own over the movement alone.
	under := v.anim.Under()
	if a.Loop {
		under = v.anim.UnderStance()
	}
	if err := do(a, t, under); err != nil {
		a.SetState(before.clip)
		v.ed.say(err.Error(), true)
		return
	}
	v.ed.undo = append(v.ed.undo, before)
	v.ed.redo = nil
	v.markDirty(a)
	v.ed.say(done, false)
	v.relayout()
}

func (v *viewer) markDirty(a *pose.Action) {
	if v.ed.dirty == nil {
		v.ed.dirty = map[*pose.Action]bool{}
	}
	v.ed.dirty[a] = true
}

// relayout lays the movement out again after its clip changed, at the
// same time, and takes the pose to set from it again.
func (v *viewer) relayout() {
	if v.clip == nil {
		return
	}
	v.preview(v.fx)
	if v.posed.on {
		v.repose()
	}
}

// repose takes the pose to set from the moment shown, keeping the joint
// chosen and whether the movement was stopped before posing.
func (v *viewer) repose() {
	joint, paused := v.posed.joint, v.posed.paused
	v.posed.start(v.anim.Pose(), v.describe())
	v.posed.joint, v.posed.paused = joint, paused
	v.ed.posedAt = v.clock
}

// followClock takes the pose to set again when the time moved while
// posing. A pose set by hand and not keyed holds the time where it is:
// it is kept, not lost.
func (v *viewer) followClock() {
	if !v.posed.on || v.clip == nil || math.Abs(v.clock-v.ed.posedAt) < nearly {
		return
	}
	if v.posed.pose != v.posed.from {
		v.clock = v.ed.posedAt
		v.show(v.clip.at(v.clock))
		v.ed.say("the pose set by hand is not keyed: K keys it here, shift backspace drops it", true)
		return
	}
	v.repose()
}

// keyPose keys the joints set by hand into the key at the moment shown,
// making the key when there is none. With nothing set by hand it makes a
// key of the pose as it is.
func (v *viewer) keyPose() {
	var set []int
	for j := range joints {
		if *joints[j].field(&v.posed.pose) != *joints[j].field(&v.posed.from) {
			set = append(set, j)
		}
	}
	shown := v.posed.pose
	v.change("keyed", func(a *pose.Action, t float64, under pose.Pose) error {
		i := a.KeyAt(t)
		if i < 0 {
			var err error
			if i, err = a.AddKey(t, under); err != nil {
				return err
			}
		} else if len(set) == 0 {
			return errors.New("a key is already here: set a joint first, then K")
		}
		for _, j := range set {
			if err := a.KeyJoint(i, j, joints[j].value(&shown), under); err != nil {
				return err
			}
		}
		return nil
	})
}

// keyHere gives the key at the moment shown, or says there is none.
func keyHere(a *pose.Action, t float64) (int, error) {
	if i := a.KeyAt(t); i >= 0 {
		return i, nil
	}
	return -1, errors.New("no key here: ] and [ go to the keys")
}

// moveKey moves the key at the moment shown, and the time with it.
func (v *viewer) moveKey(by float64) {
	var to float64
	v.change("key moved", func(a *pose.Action, t float64, _ pose.Pose) error {
		i, err := keyHere(a, t)
		if err != nil {
			return err
		}
		to = a.Keys[i].At + by
		return a.MoveKey(i, to)
	})
	if _, _, ok := v.editing(); ok && !v.ed.noteBad {
		v.clock = v.clockAt(math.Round(to*1000) / 1000)
		v.show(v.clip.at(v.clock))
		v.repose()
	}
}

// undoOrRedo takes back the last change, or does again the last taken
// back, and shows it.
func (v *viewer) undoOrRedo(redo bool) {
	from, to := &v.ed.undo, &v.ed.redo
	word := "undone"
	if redo {
		from, to, word = to, from, "redone"
	}
	if len(*from) == 0 {
		v.ed.say("nothing to "+strings.TrimSuffix(word, "ne"), true)
		return
	}
	s := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	if s.settings != nil {
		now := cloneSettings(impact.Tuned())
		*to = append(*to, snapshot{settings: &now})
		impact.Use(*s.settings)
		v.ed.tuned = true
		v.relayout()
		v.ed.say(word, false)
		return
	}
	*to = append(*to, snapshot{act: s.act, clip: s.act.State(), posed: v.posed.pose})
	s.act.SetState(s.clip)
	v.markDirty(s.act)
	v.relayout()
	if v.posed.on {
		v.posed.pose = s.posed // a pose set by hand before the change comes back
	}
	v.ed.say(word, false)
}

// save writes the clips changed into the -data folder. A folder with no
// animation folder gets one with every clip, as the folder is read whole.
func (v *viewer) save() {
	if devData == nil {
		v.ed.say("start the playground with -data DIR to save", true)
		return
	}
	var saved []string
	if v.ed.tuned {
		path, err := saveSettings()
		if err != nil {
			v.ed.say("not saved: "+err.Error(), true)
			return
		}
		v.ed.tuned = false
		saved = append(saved, path)
	}
	dir := filepath.Join(devData.Path(), "animation")
	var acts []*pose.Action
	if len(v.ed.dirty) == 0 {
		// Only the settings, or nothing at all.
	} else if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			v.ed.say(err.Error(), true)
			return
		}
		for _, a := range pose.Clips() {
			acts = append(acts, a)
		}
	} else {
		for a := range v.ed.dirty {
			acts = append(acts, a)
		}
	}
	sort.Slice(acts, func(i, j int) bool { return acts[i].Name < acts[j].Name })
	if len(acts) == 0 && len(saved) == 0 {
		v.ed.say("nothing to save", false)
		return
	}
	files := map[string][]byte{}
	for _, a := range acts {
		name := a.Name + ".json"
		b := pose.WriteClip(a)
		if _, err := pose.ReadClip(name, b); err != nil {
			v.ed.say("not saved: "+err.Error(), true)
			return
		}
		files[name] = b
	}
	var clips []string
	for name, b := range files {
		if err := writeFileWhole(filepath.Join(dir, name), b); err != nil {
			v.ed.say("not saved: "+err.Error(), true)
			return
		}
		clips = append(clips, filepath.Join(dir, name))
	}
	sort.Strings(clips)
	v.ed.dirty = nil
	v.ed.say("saved "+strings.Join(append(saved, clips...), ", "), false)
}

// writeFileWhole writes a file so that a reader never sees half of it: to
// a file beside it first, then put in its place.
func writeFileWhole(path string, b []byte) error {
	// Rename replaces a symbolic link rather than the file it names. The
	// data reader follows clip links, so saving one must follow it too.
	if info, err := os.Lstat(path); err == nil && info.Mode()&fs.ModeSymlink != 0 {
		path, err = filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".saving-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// editKeys acts on the keys of the clip editor: those that change a clip
// while posing, and undo, redo and save at any time.
func (v *viewer) editKeys() {
	mod := modDown()
	shift := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
	alt := rl.IsKeyDown(rl.KeyLeftAlt) || rl.IsKeyDown(rl.KeyRightAlt)
	pressed := func(k int32) bool { return rl.IsKeyPressed(k) || rl.IsKeyPressedRepeat(k) }
	switch {
	case mod && rl.IsKeyPressed(rl.KeyS):
		v.save()
	case mod && (pressed(rl.KeyY) || (shift && pressed(rl.KeyZ))):
		v.undoOrRedo(true)
	case mod && pressed(rl.KeyZ):
		v.undoOrRedo(false)
	}
	if !v.posed.on {
		return
	}
	step := keyStep
	if shift {
		step = keyStepFine
	}
	switch {
	case !mod && rl.IsKeyPressed(rl.KeyK):
		v.keyPose()
	case !mod && rl.IsKeyPressed(rl.KeyU):
		j := v.posed.joint
		v.change(joints[j].name+" left to the movement", func(a *pose.Action, t float64, _ pose.Pose) error {
			i, err := keyHere(a, t)
			if err != nil {
				return err
			}
			if _, set := a.Keys[i].Value(j); !set {
				return fmt.Errorf("this key does not set %s", joints[j].name)
			}
			return a.UnsetJoint(i, j)
		})
	case !mod && rl.IsKeyPressed(rl.KeyDelete):
		v.change("key deleted", func(a *pose.Action, t float64, _ pose.Pose) error {
			i, err := keyHere(a, t)
			if err != nil {
				return err
			}
			return a.DeleteKey(i)
		})
	case !mod && rl.IsKeyPressed(rl.KeyI):
		v.change("easing changed", func(a *pose.Action, t float64, _ pose.Pose) error {
			i := a.KeyBefore(t)
			if i == len(a.Keys)-1 {
				i-- // at the end: the easing into it
			}
			if i < 0 {
				return errors.New("no key before this moment")
			}
			return a.SetEase(i, pose.NextEase(a.Keys[i].Ease))
		})
	case alt && pressed(rl.KeyRight):
		v.moveKey(step)
	case alt && pressed(rl.KeyLeft):
		v.moveKey(-step)
	case mod && rl.IsKeyPressed(rl.KeyH):
		v.change("the hit moved here", func(a *pose.Action, t float64, _ pose.Pose) error { return a.SetHit(t) })
	case mod && rl.IsKeyPressed(rl.KeyOne):
		v.change("the wind-up ends here", func(a *pose.Action, t float64, _ pose.Pose) error { return a.EndWindUp(t) })
	case mod && rl.IsKeyPressed(rl.KeyTwo):
		v.change("the strike ends here", func(a *pose.Action, t float64, _ pose.Pose) error { return a.EndStrike(t) })
	case mod && rl.IsKeyPressed(rl.KeyThree):
		v.change("the action ends here", func(a *pose.Action, t float64, _ pose.Pose) error { return a.EndAt(t) })
	case mod && rl.IsKeyPressed(rl.KeyF):
		v.change("layer changed", func(a *pose.Action, _ float64, _ pose.Pose) error { return a.SetFull(!a.Full) })
	}
}

// modDown reports whether Ctrl, or Cmd on a Mac, is held.
func modDown() bool {
	return rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl) ||
		rl.IsKeyDown(rl.KeyLeftSuper) || rl.IsKeyDown(rl.KeyRightSuper)
}

// clipWords describes the clip at the moment shown, for the readout while
// posing an action: the key here or the keys either side, and the timing.
func (v *viewer) clipWords() []string {
	a, t, ok := v.editing()
	if !ok {
		return nil
	}
	ms := func(s float64) int { return int(math.Round(s * 1000)) }
	layer := "upper layer"
	if a.Full {
		layer = "full layer"
	}
	var here string
	if i := a.KeyAt(t); i >= 0 {
		k := a.Keys[i]
		here = fmt.Sprintf("key %d of %d", i+1, len(a.Keys))
		if k.Name != "" {
			here += ", " + k.Name
		}
		if i < len(a.Keys)-1 {
			here += ", " + k.Ease.String()
		}
	} else if i := a.KeyBefore(t); i >= 0 && i < len(a.Keys)-1 {
		here = fmt.Sprintf("between keys %d and %d, %s", i+1, i+2, a.Keys[i].Ease)
	}
	timing := fmt.Sprintf("wind-up %d, strike %d, recovery %d ms; hit at %d ms; %s", ms(a.WindUp), ms(a.Strike), ms(a.Recover), ms(a.Hit), layer)
	if a.Loop {
		timing = fmt.Sprintf("loop %d ms; blend %d ms; %s", ms(a.Length()), ms(a.Blend), layer)
	}
	return []string{fmt.Sprintf("%s at %d ms: %s", a.Name, ms(t), here), timing}
}

// keySets reports whether the key at the moment shown sets a joint, for
// the joints' panel.
func (v *viewer) keySets(j int) (keyed, here bool) {
	a, t, ok := v.editing()
	if !ok {
		return false, false
	}
	i := a.KeyAt(t)
	if i < 0 {
		return false, false
	}
	_, set := a.Keys[i].Value(j)
	return set, true
}

// drawEditNotes draws what is unsaved and the editor's last note, right
// aligned at right, under the readout.
func (v *viewer) drawEditNotes(right int32) {
	y := int32(96)
	if names := v.ed.unsaved(); len(names) > 0 {
		l := "unsaved: " + strings.Join(names, ", ") + " (ctrl S saves)"
		rl.DrawText(l, right-rl.MeasureText(l, 18), y, 18, hitInk)
		y += 22
	}
	if v.ed.noteFor > 0 && v.ed.note != "" {
		c := ink
		if v.ed.noteBad {
			c = warn
		}
		for _, l := range strings.Split(strings.ReplaceAll(v.ed.note, "; ", "\n"), "\n") {
			rl.DrawText(l, right-rl.MeasureText(l, 18), y, 18, c)
			y += 22
		}
	}
}
