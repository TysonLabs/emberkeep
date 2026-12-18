package main

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/creature"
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
// pose being set; the effect settings when settings is not nil; or a
// creature's clip and its joints being set when bclip is not nil.
type snapshot struct {
	act      *pose.Action
	clip     pose.ClipState
	posed    pose.Pose
	posedOff pose.Offsets
	posedFP  bool
	settings *tunables
	bkind    *creature.Kind
	bclip    *creature.Clip
	bstate   creature.ClipState
	bvals    []float64
}

// editor is what the clip editor keeps.
type editor struct {
	undo, redo []snapshot
	dirty      map[*pose.Action]bool             // changed since the last save
	beastDirty map[*creature.Clip]*creature.Kind // creatures' clips changed since the last save
	tuned      bool                              // the effect settings changed since the last save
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
	for c, k := range e.beastDirty {
		out = append(out, k.Folder+"/"+c.Name)
	}
	sort.Strings(out)
	if e.tuned {
		out = append(out, "effect settings")
	}
	return out
}

// changed reports whether anything is not saved.
func (e *editor) changed() bool { return len(e.dirty) > 0 || len(e.beastDirty) > 0 || e.tuned }

// editing gives the action being posed and how far into it the moment is,
// when the pose is held at a moment of an action.
func (v *viewer) editing() (a *pose.Action, t float64, ok bool) { return v.editingIn(false) }

// editingIn is editing; with rest set, a moment of the rest after an
// action is a time of the action too, past its end, so the action can be
// made longer (ctrl 3).
func (v *viewer) editingIn(rest bool) (a *pose.Action, t float64, ok bool) {
	if !v.posed.on || v.clip == nil || v.beast.Kind != nil || v.clip.edited() == nil {
		return nil, 0, false
	}
	_, into := v.clip.cycle(v.clock)
	if s := v.clip.m.Stance; v.clip.m.Act == nil {
		return s, math.Min(into, s.Length()), true
	}
	if into >= v.clip.phaseEnds()[2]-nearly && !rest {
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

// beneath is what a track's keys are laid over at the moment shown: the
// pose, and with the first-person keys the placement offsets.
type beneath struct {
	pose pose.Pose
	off  pose.Offsets
}

// track gives the keys of a clip being posed: its own, or its
// first-person block's (Tab).
func (v *viewer) track(a *pose.Action) pose.Track { return a.Track(v.posed.fp) }

// change makes a change to the clip of the action being posed, to the
// track posed. A change that is refused changes nothing and says why.
func (v *viewer) change(done string, do func(tr pose.Track, t float64, under beneath) error) {
	v.changeIn(false, done, do)
}

// changeIn is change; with rest set, a moment of the rest after an action
// may be changed too (editingIn).
func (v *viewer) changeIn(rest bool, done string, do func(tr pose.Track, t float64, under beneath) error) {
	a, t, ok := v.editingIn(rest)
	if !ok {
		v.ed.say("go to a moment of an action, and pose (P), to change its clip", true)
		return
	}
	before := snapshot{act: a, clip: a.State(), posed: v.posed.pose, posedOff: v.posed.off, posedFP: v.posed.fp}
	// An action's keys are laid over the stance and the movement; the
	// stance's own over the movement alone; a first-person block over its
	// clip's own keys and what is under them.
	under := beneath{v.anim.Under(), pose.NoOffsets}
	switch {
	case v.posed.fp:
		under.pose, under.off = v.anim.UnderFirstPerson(a)
	case a.Loop:
		under.pose = v.anim.UnderStance()
	}
	if err := do(v.track(a), t, under); err != nil {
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
	if v.beast.Kind != nil {
		v.showBeast()
		if v.posed.on && v.posed.kind != nil {
			v.reposeBeast()
		}
		return
	}
	if v.clip == nil {
		return
	}
	v.preview(v.fx)
	if v.posed.on {
		v.repose()
	}
}

// heldNow gives the pose to set at the moment shown: the movement's, or
// with the first-person keys the first-person pose and its placement
// offsets.
func (v *viewer) heldNow() (pose.Pose, pose.Offsets) {
	if v.posed.fp {
		return v.anim.FirstPerson()
	}
	return v.anim.Pose(), pose.NoOffsets
}

// toggleTrack poses the first-person keys, or the clip's own again. The
// first-person keys are posed with the first-person view in sight.
func (v *viewer) toggleTrack() {
	if v.posed.kind != nil {
		v.ed.say("a creature has no first-person keys", true)
		return
	}
	if v.posed.setByHand() {
		v.ed.say("the pose set by hand is not keyed: K keys it here, shift backspace drops it", true)
		return
	}
	v.posed.fp = !v.posed.fp
	if v.posed.fp && v.view == thirdView {
		v.view = bothView
	}
	v.repose()
	if v.posed.fp {
		v.ed.say("first-person keys: the arms and their placement, for first person only", false)
	} else {
		v.ed.say("the clip's own keys", false)
	}
}

// repose takes the pose to set from the moment shown, keeping the joint
// chosen and whether the movement was stopped before posing.
func (v *viewer) repose() {
	if v.posed.kind != nil {
		v.reposeBeast()
		return
	}
	paused := v.posed.paused
	p, off := v.heldNow()
	v.posed.start(p, off, v.describe())
	v.posed.paused = paused
	v.ed.posedAt = v.clock
}

// followClock takes the pose to set again when the time moved while
// posing. A pose set by hand and not keyed holds the time where it is:
// it is kept, not lost.
func (v *viewer) followClock() {
	if !v.posed.on || !v.timed() || math.Abs(v.clock-v.ed.posedAt) < nearly {
		return
	}
	if v.posed.setByHand() {
		v.clock = v.ed.posedAt
		v.showNow()
		v.ed.say("the pose set by hand is not keyed: K keys it here, shift backspace drops it", true)
		return
	}
	v.repose()
}

// keyPose keys the joints set by hand into the key at the moment shown,
// making the key when there is none. With nothing set by hand it makes a
// key of the pose as it is.
func (v *viewer) keyPose() {
	if v.posed.kind != nil {
		v.keyBeast()
		return
	}
	var set []row
	for _, r := range v.posed.rows() {
		if v.posed.changed(r) {
			set = append(set, r)
		}
	}
	shown, moved := v.posed.pose, v.posed.off
	v.change("keyed", func(tr pose.Track, t float64, under beneath) error {
		tr.Ensure()
		i := tr.KeyAt(t)
		if i < 0 {
			var err error
			if i, err = tr.AddKey(t, under.pose, under.off); err != nil {
				return err
			}
		} else if len(set) == 0 {
			return errors.New("a key is already here: set a joint first, then K")
		}
		for _, r := range set {
			var err error
			if r.j >= 0 {
				err = tr.KeyJoint(i, r.j, joints[r.j].value(&shown), under.pose)
			} else {
				err = tr.KeyPlace(i, r.side, r.ch, moved[r.side][r.ch])
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// keyHere gives the key at the moment shown, or says there is none.
func keyHere(a pose.Track, t float64) (int, error) {
	if i := a.KeyAt(t); i >= 0 {
		return i, nil
	}
	return -1, errors.New("no key here: ] and [ go to the keys")
}

// moveKey moves the key at the moment shown, and the time with it.
func (v *viewer) moveKey(by float64) {
	if v.posed.kind != nil {
		v.moveBeastKey(by)
		return
	}
	var to float64
	v.change("key moved", func(a pose.Track, t float64, _ beneath) error {
		i, err := keyHere(a, t)
		if err != nil {
			return err
		}
		to = a.Keys()[i].At + by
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
		now := cloneTunables(tunedNow())
		*to = append(*to, snapshot{settings: &now})
		s.settings.use()
		v.ed.tuned = true
		v.relayout()
		v.ed.say(word, false)
		return
	}
	if s.bclip != nil {
		*to = append(*to, snapshot{bkind: s.bkind, bclip: s.bclip, bstate: s.bclip.State(), bvals: slices.Clone(v.posed.vals)})
		// The state was read back before, so it reads back again.
		_ = s.bkind.Edit(s.bclip, func() error { s.bclip.SetState(s.bstate); return nil })
		v.markBeastDirty(s.bkind, s.bclip)
		v.relayout()
		if v.posed.on && v.posed.kind == s.bkind && len(s.bvals) == len(v.posed.vals) {
			copy(v.posed.vals, s.bvals) // joints set by hand before the change come back
		}
		v.ed.say(word, false)
		return
	}
	*to = append(*to, snapshot{act: s.act, clip: s.act.State(), posed: v.posed.pose, posedOff: v.posed.off, posedFP: v.posed.fp})
	s.act.SetState(s.clip)
	v.markDirty(s.act)
	if v.posed.on {
		v.posed.fp = s.posedFP
	}
	v.relayout()
	if v.posed.on {
		v.posed.pose, v.posed.off = s.posed, s.posedOff // a pose set by hand before the change comes back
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
		paths, err := saveSettings()
		saved = append(saved, paths...)
		if err != nil {
			v.ed.say("not saved: "+err.Error(), true)
			return
		}
		v.ed.tuned = false
	}
	dir := filepath.Join(devData.Path(), "animation")
	var acts []*pose.Action
	_, statErr := os.Stat(dir)
	if statErr != nil && !errors.Is(statErr, fs.ErrNotExist) {
		v.ed.say("not saved: "+statErr.Error(), true)
		return
	}
	// A folder with no clip files (none at all, or versions alone) plays
	// the built-in clips: saving one of them writes them all, as the
	// folder's clips are read whole. A version is written alone.
	clipless := true
	if statErr == nil {
		has, err := pose.HasClipFiles(os.DirFS(dir))
		if err != nil {
			v.ed.say("not saved: "+err.Error(), true)
			return
		}
		clipless = !has
	}
	whole := errors.Is(statErr, fs.ErrNotExist) && len(v.ed.beastDirty) > 0
	for a := range v.ed.dirty {
		if a.Version == "" {
			whole = whole || clipless
		} else {
			acts = append(acts, a)
		}
	}
	if (whole || len(acts) > 0 || len(v.ed.beastDirty) > 0) && errors.Is(statErr, fs.ErrNotExist) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			v.ed.say(err.Error(), true)
			return
		}
	}
	if whole {
		for _, a := range pose.AllClips() {
			acts = append(acts, a)
		}
	} else {
		for a := range v.ed.dirty {
			if a.Version == "" {
				acts = append(acts, a)
			}
		}
	}
	sort.Slice(acts, func(i, j int) bool { return acts[i].File() < acts[j].File() })
	beasts, err := v.beastFiles()
	if err != nil {
		v.ed.say("not saved: "+err.Error(), true)
		return
	}
	if len(acts) == 0 && len(beasts) == 0 && len(saved) == 0 {
		v.ed.say("nothing to save", false)
		return
	}
	files := map[string][]byte{}
	for _, a := range acts {
		name := a.File()
		b := pose.WriteClip(a)
		if err := a.ReadSaved(b); err != nil {
			v.ed.say("not saved: "+err.Error(), true)
			return
		}
		files[name] = b
	}
	for name, b := range beasts {
		files[name] = b
	}
	var clips []string
	for name, b := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			v.ed.say("not saved: "+err.Error(), true)
			return
		}
		if err := writeFileWhole(filepath.Join(dir, name), b); err != nil {
			v.ed.say("not saved: "+err.Error(), true)
			return
		}
		clips = append(clips, filepath.Join(dir, name))
	}
	sort.Strings(clips)
	v.ed.dirty, v.ed.beastDirty = nil, nil
	v.ed.say("saved "+strings.Join(append(saved, clips...), ", "), false)
}

// newMoveLength is how long a new movement's first clip plays, in
// seconds.
const newMoveLength = 1.0

// newMoveForOptions makes a new movement only after rejecting headless
// edits, which do not go with -new. The option check must precede the file
// creation so an invalid command changes nothing.
func newMoveForOptions(data, name string, edits []keyEdit, given []string) (string, error) {
	if err := checkEditOptions(edits, data, given); err != nil {
		return "", err
	}
	return newMoveFile(data, name)
}

// newMoveFile writes a new movement's first clip into the animation folder
// of a data folder, as <name>.json, and gives its path: a clip that plays
// once for a second and sets no joints, ready to key. A folder with no
// animation folder gets one with every clip in use too, built-in and new
// movements, as the folder is read whole. A file that is there already is not written over.
func newMoveFile(data, name string) (string, error) {
	if err := pose.CheckMoveName(name); err != nil {
		return "", err
	}
	dir := filepath.Join(data, "animation")
	files := map[string][]byte{}
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		for n, a := range pose.Clips() {
			files[n+".json"] = pose.WriteClip(a)
		}
		// The new movements in use too, such as Build Mode's swing (#280),
		// which the blending file names.
		for n, a := range pose.Moves {
			if _, ok := files[n+".json"]; !ok {
				files[n+".json"] = pose.WriteClip(a)
			}
		}
	} else if err != nil {
		return "", err
	}
	path := filepath.Join(dir, name+".json")
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("%s is there already: start the playground with -motion %s to edit it", path, name)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	files[name+".json"] = pose.WriteClip(pose.NewMove(name, newMoveLength))
	for n, b := range files {
		if _, err := pose.ReadClip(n, b); err != nil {
			return "", err
		}
		if err := writeFileWhole(filepath.Join(dir, n), b); err != nil {
			return "", err
		}
	}
	return path, nil
}

// beastFiles gives the files of the creatures' clips changed, by their
// paths in the animation folder: each clip changed, or every clip of a
// creature whose folder is not there yet, as the folder is read whole.
// Each is read back first, as the game will read it.
func (v *viewer) beastFiles() (map[string][]byte, error) {
	out := map[string][]byte{}
	kinds := map[*creature.Kind]bool{}
	for c, k := range v.ed.beastDirty {
		folder := filepath.Join(devData.Path(), "animation", k.Folder)
		if _, err := os.Stat(folder); errors.Is(err, fs.ErrNotExist) {
			kinds[k] = true
		} else if err != nil {
			return nil, err
		} else {
			out[filepath.Join(k.Folder, c.Name+".json")] = k.WriteClip(c)
		}
	}
	for k := range kinds {
		for _, c := range k.Clips {
			out[filepath.Join(k.Folder, c.Name+".json")] = k.WriteClip(c)
		}
	}
	for name, b := range out {
		k := creature.Named(filepath.Dir(name))
		if k == nil {
			return nil, fmt.Errorf("%s: no creature", name)
		}
		if _, err := k.ReadClip(name, b); err != nil {
			return nil, err
		}
	}
	return out, nil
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
	case !mod && rl.IsKeyPressed(rl.KeyTab):
		v.toggleTrack()
	case !mod && rl.IsKeyPressed(rl.KeyK):
		v.keyPose()
	case v.posed.kind != nil:
		v.beastEditKeys(mod, alt, step, pressed)
	case !mod && rl.IsKeyPressed(rl.KeyU):
		r := v.posed.row()
		v.change(r.name()+" left to what is under it", func(a pose.Track, t float64, _ beneath) error {
			i, err := keyHere(a, t)
			if err != nil {
				return err
			}
			if !keySetsRow(&a.Keys()[i], r) {
				return fmt.Errorf("this key does not set %s", r.name())
			}
			if r.j < 0 {
				return a.UnsetPlace(i, r.side, r.ch)
			}
			return a.UnsetJoint(i, r.j)
		})
	case !mod && rl.IsKeyPressed(rl.KeyDelete):
		v.change("key deleted", func(a pose.Track, t float64, _ beneath) error {
			i, err := keyHere(a, t)
			if err != nil {
				return err
			}
			return a.DeleteKey(i)
		})
	case !mod && rl.IsKeyPressed(rl.KeyI):
		v.change("easing changed", func(a pose.Track, t float64, _ beneath) error {
			i := a.KeyBefore(t)
			if i == len(a.Keys())-1 {
				i-- // at the end: the easing into it
			}
			if i < 0 {
				return errors.New("no key before this moment")
			}
			return a.SetEase(i, pose.NextKeyEase(a.Keys()[i].Ease))
		})
	case alt && pressed(rl.KeyRight):
		v.moveKey(step)
	case alt && pressed(rl.KeyLeft):
		v.moveKey(-step)
	case mod && rl.IsKeyPressed(rl.KeyH):
		v.change("the hit moved here", func(a pose.Track, t float64, _ beneath) error { return a.A.SetHit(t) })
	case mod && rl.IsKeyPressed(rl.KeyOne):
		v.change("the wind-up ends here", func(a pose.Track, t float64, _ beneath) error { return a.A.EndWindUp(t) })
	case mod && rl.IsKeyPressed(rl.KeyTwo):
		v.change("the strike ends here", func(a pose.Track, t float64, _ beneath) error { return a.A.EndStrike(t) })
	case mod && rl.IsKeyPressed(rl.KeyThree):
		// In the rest after the action too, to make it longer.
		v.changeIn(true, "the action ends here", func(a pose.Track, t float64, _ beneath) error { return a.A.EndAt(t) })
	case mod && rl.IsKeyPressed(rl.KeyFour):
		v.changeIn(true, "hold changed", func(a pose.Track, _ float64, _ beneath) error { return a.A.SetHold(!a.A.Hold) })
	case mod && rl.IsKeyPressed(rl.KeyF):
		v.change("layer changed", func(a pose.Track, _ float64, _ beneath) error { return a.A.SetFull(!a.A.Full) })
	}
}

// beastEditKeys acts on the clip editor's keys while a creature is posed:
// the same keys as for a person, on the creature's clip.
func (v *viewer) beastEditKeys(mod, alt bool, step float64, pressed func(int32) bool) {
	switch {
	case !mod && rl.IsKeyPressed(rl.KeyU):
		v.unsetBeastRow()
	case !mod && rl.IsKeyPressed(rl.KeyDelete):
		v.deleteBeastKey()
	case !mod && rl.IsKeyPressed(rl.KeyI):
		v.easeBeastKey()
	case alt && pressed(rl.KeyRight):
		v.moveBeastKey(step)
	case alt && pressed(rl.KeyLeft):
		v.moveBeastKey(-step)
	case mod && rl.IsKeyPressed(rl.KeyH):
		v.beastPhaseKey(0)
	case mod && rl.IsKeyPressed(rl.KeyOne):
		v.beastPhaseKey(1)
	case mod && rl.IsKeyPressed(rl.KeyTwo):
		v.beastPhaseKey(2)
	case mod && rl.IsKeyPressed(rl.KeyThree):
		v.beastPhaseKey(3)
	case mod && rl.IsKeyPressed(rl.KeyF):
		v.ed.say("a creature's clip has its layer in its file", true)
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
	if v.posed.kind != nil {
		return v.beastClipWords()
	}
	a, t, ok := v.editing()
	if !ok {
		return nil
	}
	ms := func(s float64) int { return int(math.Round(s * 1000)) }
	layer := "upper layer"
	if a.Full {
		layer = "full layer"
	}
	tr := v.track(a)
	keys := tr.Keys()
	var here string
	if i := tr.KeyAt(t); i >= 0 {
		k := keys[i]
		here = fmt.Sprintf("key %d of %d", i+1, len(keys))
		if k.Name != "" {
			here += ", " + k.Name
		}
		if i < len(keys)-1 {
			here += ", " + k.Ease.String()
		}
	} else if i := tr.KeyBefore(t); i >= 0 && i < len(keys)-1 {
		here = fmt.Sprintf("between keys %d and %d, %s", i+1, i+2, keys[i].Ease)
	} else if tr.FP && len(keys) == 0 {
		here = "no first-person keys yet: K makes them"
	}
	if tr.FP {
		here = "first-person keys (Tab): " + here
	}
	timing := fmt.Sprintf("wind-up %d, strike %d, recovery %d ms; hit at %d ms; %s", ms(a.WindUp), ms(a.Strike), ms(a.Recover), ms(a.Hit), layer)
	switch {
	case a.Loop:
		timing = fmt.Sprintf("loop %d ms; blend %d ms; %s", ms(a.Length()), ms(a.Blend), layer)
	case a.NoHit:
		timing = fmt.Sprintf("plays once, %d ms, no hit; %s", ms(a.Length()), layer)
	}
	if a.Hold {
		timing += "; holds its last pose (ctrl 4)"
	}
	return []string{fmt.Sprintf("%s at %d ms: %s", a.Name, ms(t), here), timing}
}

// keySets reports whether the key at the moment shown, of the track
// posed, sets a row, for the joints' panel.
func (v *viewer) keySets(r row) (keyed, here bool) {
	if r.k != nil {
		_, c, t, ok := v.beastEditing()
		if !ok {
			return false, false
		}
		i := c.KeyAt(t)
		if i < 0 {
			return false, false
		}
		_, keyed = c.Keys[i].Value(r.k, r.ch)
		return keyed, true
	}
	a, t, ok := v.editing()
	if !ok {
		return false, false
	}
	tr := v.track(a)
	i := tr.KeyAt(t)
	if i < 0 {
		return false, false
	}
	return keySetsRow(&tr.Keys()[i], r), true
}

// keySetsRow reports whether a key sets a row.
func keySetsRow(k *pose.Key, r row) bool {
	if r.j < 0 {
		_, set := k.Place(r.side, r.ch)
		return set
	}
	_, set := k.Value(r.j)
	return set
}

// drawEditNotes draws what is unsaved and the editor's last note, right
// aligned at right, from y down, under the readout.
func (v *viewer) drawEditNotes(right, y int32) {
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
