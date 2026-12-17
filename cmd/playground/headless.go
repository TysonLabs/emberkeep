package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Headless authoring (#220): the clip editor's changes from the command
// line, with no window. Each change names a clip and a time in ms into
// it, as CLIP@MS, or fp:CLIP@MS for its first-person keys:
//
//	-set-key slash@332 WristBend=-30,ElbowR=10   set joints in the key there (K)
//	-add-key slash@360            a key that holds the pose as it is (K)
//	-move-key slash@332=340       move the key to another time
//	-delete-key slash@332         delete the key (Delete)
//	-ease slash@332=curve         the easing from the key to the next (I)
//	-curve slash@332=0.1,0.9,0.2,1  the key's curve handles
//
// They run through the window's own editor, in the order given, so a
// change is checked and refused as the window refuses it, with the same
// words. One refused change prints why and saves nothing. When all are
// good the changed clips are saved into the -data folder, as Ctrl S
// saves them.

// keyEdit is one change asked for on the command line.
type keyEdit struct {
	op   string // the option: set-key, add-key, move-key, delete-key, ease, curve
	clip string
	fp   bool
	ms   float64
	arg  string // what comes after "=" (or, for set-key, after the space)
	text string // as given, for messages
}

// keyEdits are the changes asked for, in order.
type keyEdits struct {
	list *[]keyEdit
	op   string
}

func (k keyEdits) String() string { return "" }

func (k keyEdits) Set(s string) error {
	e, err := readKeyEdit(k.op, s)
	if err != nil {
		return err
	}
	*k.list = append(*k.list, e)
	return nil
}

// editOps are the headless options, with their help.
var editOps = []struct{ name, usage string }{
	{"set-key", "CLIP@MS JOINT=V[,JOINT=V]: set joints in the key at MS ms of a clip, as K does, making the key when there is none; fp:CLIP@MS for its first-person keys. Needs -data, and saves into it"},
	{"add-key", "CLIP@MS: add a key that holds the pose as it is, as K does with nothing set. Needs -data"},
	{"move-key", "CLIP@MS=TO: move the key at MS to TO ms. Needs -data"},
	{"delete-key", "CLIP@MS: delete the key at MS. Needs -data"},
	{"ease", "CLIP@MS=EASE: the easing from the key at MS to the next: in-out, linear, in, out, hold or curve. Needs -data"},
	{"curve", "CLIP@MS=X1,Y1,X2,Y2: the curve handles of the key at MS (x 0 to 1, y -1 to 2). Needs -data"},
}

// addEditFlags adds the headless options to a flag set, all into one list
// in the order given.
func addEditFlags(fs *flag.FlagSet, list *[]keyEdit) {
	for _, o := range editOps {
		fs.Var(keyEdits{list: list, op: o.name}, o.name, o.usage)
	}
}

// readKeyEdit reads one change: [fp:]CLIP@MS, then =ARG, or for set-key
// a space and the joints (they may come as the next words too).
func readKeyEdit(op, s string) (keyEdit, error) {
	e := keyEdit{op: op, text: "-" + op + " " + s}
	target, rest := s, ""
	if op == "set-key" {
		target, rest, _ = strings.Cut(strings.TrimSpace(s), " ")
		rest = strings.TrimSpace(rest)
	} else if t, a, ok := strings.Cut(s, "="); ok {
		target, rest = t, a
	}
	e.clip, e.arg = target, rest
	e.clip, e.fp = strings.CutPrefix(e.clip, "fp:")
	clip, ms, ok := strings.Cut(e.clip, "@")
	v, err := strconv.ParseFloat(ms, 64)
	if !ok || clip == "" || err != nil || math.IsInf(v, 0) || math.IsNaN(v) || v < 0 {
		return e, fmt.Errorf("%s: say the clip and the time in ms into it, for example slash@332, or fp:slash@332 for its first-person keys", e.text)
	}
	e.clip, e.ms = clip, v
	switch op {
	case "move-key", "ease", "curve":
		if e.arg == "" {
			return e, fmt.Errorf("%s: say what to change it to after =, for example %s", e.text, map[string]string{"move-key": "slash@332=340", "ease": "slash@332=curve", "curve": "slash@332=0.1,0.9,0.2,1"}[op])
		}
	case "add-key", "delete-key":
		if e.arg != "" {
			return e, fmt.Errorf("%s: it takes only the clip and the time", e.text)
		}
	}
	return e, nil
}

// parseWithJoints reads the options, taking the words after -set-key's
// value that set joints (JOINT=V) as part of it: -set-key slash@332
// WristBend=-30 works as -set-key "slash@332 WristBend=-30".
func parseWithJoints(fs *flag.FlagSet, args []string, edits *[]keyEdit) error {
	for {
		if err := fs.Parse(args); err != nil {
			return err
		}
		args = fs.Args()
		if len(args) == 0 {
			return nil
		}
		n := len(*edits)
		if n == 0 || (*edits)[n-1].op != "set-key" || strings.HasPrefix(args[0], "-") || !strings.Contains(args[0], "=") {
			return fmt.Errorf("%q: options start with -, and only -set-key takes joints after its clip", args[0])
		}
		last := &(*edits)[n-1]
		for len(args) > 0 && !strings.HasPrefix(args[0], "-") && strings.Contains(args[0], "=") {
			last.arg = strings.TrimPrefix(last.arg+","+args[0], ",")
			last.text += " " + args[0]
			args = args[1:]
		}
	}
}

// checkEditOptions says why headless changes cannot run: they save into
// a -data folder, and make no sheet.
func checkEditOptions(edits []keyEdit, data string, given []string) error {
	if len(edits) == 0 {
		return nil
	}
	if data == "" {
		return errors.New(edits[0].text + ": changes are saved into a data folder: give -data DIR")
	}
	for _, f := range given {
		switch f {
		case "out", "lineup", "item", "list", "telegraphs", "compare", "compare-data", "new":
			return fmt.Errorf("%s: changing a clip from the command line does not go with -%s", edits[0].text, f)
		}
	}
	return nil
}

// runEdits makes the changes, in order, through the window's editor on a
// character's body, and saves them into the -data folder. A refused
// change says why and nothing is saved. It gives what each change did.
func runEdits(edits []keyEdit, model string) ([]string, error) {
	v := &viewer{models: figure.Shapes(), hold: ownItems, cam: homeCamera}
	for _, m := range v.models {
		v.names = append(v.names, m.Name)
	}
	which, err := pick(model, v.names)
	if err != nil {
		return nil, err
	}
	if v.models[which].Kind != nil {
		return nil, errors.New("headless changes are to a person's clips: choose a character with -model")
	}
	v.model = which
	v.motions = pose.MotionNames()
	// A refused change leaves every clip as it was, in the program too.
	was := map[*pose.Action]pose.ClipState{}
	for _, a := range pose.AllClips() {
		was[a] = a.State()
	}
	for _, a := range pose.Versions {
		was[a] = a.State()
	}
	var said []string
	for _, e := range edits {
		done, err := v.runEdit(e)
		if err != nil {
			for a, st := range was {
				a.SetState(st)
			}
			return nil, fmt.Errorf("%s: %w; nothing was saved", e.text, err)
		}
		said = append(said, e.text+": "+done)
	}
	v.save()
	if v.ed.noteBad {
		return nil, errors.New(v.ed.note)
	}
	return append(said, v.ed.note), nil
}

// runEdit makes one change, posing the clip at its time as the window
// does, and gives the editor's note.
func (v *viewer) runEdit(e keyEdit) (string, error) {
	v.motion = slices.Index(v.motions, e.clip)
	m, ok := pose.Motions[e.clip]
	if v.motion < 0 || !ok || (m.Act == nil && m.Stance == nil) {
		return "", fmt.Errorf("there is no clip called %q", e.clip)
	}
	v.posed = posing{}
	v.paused = true
	v.start()
	t := e.ms / 1000
	shownAt := t
	// At an action's end the viewer calls the following rest "not a
	// moment of the action", and a looping stance's end is also its next
	// start. Stop just inside the clip so its last key remains editable.
	if t > 0 && math.Abs(t-clipLength(m)) < 0.0005 {
		shownAt = t - 2*nearly
	}
	v.jump(v.clockAt(shownAt))
	v.togglePose()
	if e.fp {
		v.toggleTrack()
		if v.ed.noteBad {
			return "", errors.New(v.ed.note)
		}
	}
	a, at, ok := v.editing()
	if !ok || math.Abs(at-t) > 0.0005 {
		return "", fmt.Errorf("%v ms is not a time of the clip: it runs from 0 to %v ms", e.ms, math.Round(clipLength(m)*1000))
	}
	v.ed.note, v.ed.noteBad = "", false
	switch e.op {
	case "set-key":
		if err := v.setTyped(e.arg); err != nil {
			return "", err
		}
		v.keyPose()
	case "add-key":
		if i := v.track(a).KeyAt(at); i >= 0 {
			return "", fmt.Errorf("a key is already at %v ms: -set-key changes it", e.ms)
		}
		v.keyPose()
	case "move-key":
		to, ok := typed(e.arg)
		if !ok {
			return "", fmt.Errorf("move it to %q: say a time in ms", e.arg)
		}
		if _, err := keyHere(v.track(a), at); err != nil {
			return "", err
		}
		v.moveKey(to/1000 - at)
	case "delete-key":
		v.change("key deleted", func(tr pose.Track, t float64, _ beneath) error {
			i, err := keyHere(tr, t)
			if err != nil {
				return err
			}
			return tr.DeleteKey(i)
		})
	case "ease":
		ease, ok := pose.KeyEaseNamed(e.arg)
		if !ok {
			return "", fmt.Errorf("the easing %q: it is in-out, linear, in, out, hold or curve", e.arg)
		}
		v.change("easing changed to "+e.arg, func(tr pose.Track, t float64, _ beneath) error {
			i, err := keyHere(tr, t)
			if err != nil {
				return err
			}
			return tr.SetEase(i, ease)
		})
	case "curve":
		h, err := readHandles(e.arg)
		if err != nil {
			return "", err
		}
		v.change("curve handles set", func(tr pose.Track, t float64, _ beneath) error {
			i, err := keyHere(tr, t)
			if err != nil {
				return err
			}
			return tr.SetHandles(i, h)
		})
	}
	if v.ed.noteBad {
		return "", errors.New(v.ed.note)
	}
	return v.ed.note, nil
}

// clipLength gives how long a movement's clip runs, in seconds.
func clipLength(m pose.Motion) float64 {
	if m.Act != nil {
		return m.Act.Length()
	}
	return m.Stance.Length()
}

// setTyped sets joints as typing them in the panel does: JOINT=V, split by
// commas, each value read as the panel reads it. A row of the panel is
// named as it shows (a placement row such as "R forward" may be written
// R_forward). A value past the row's limits is refused, not cut.
func (v *viewer) setTyped(list string) error {
	if strings.TrimSpace(list) == "" {
		return errors.New("say the joints to set, for example WristBend=-30")
	}
	rows := v.posed.rows()
	for _, item := range strings.Split(list, ",") {
		name, value, ok := strings.Cut(strings.TrimSpace(item), "=")
		name = strings.ReplaceAll(name, "_", " ")
		i := slices.IndexFunc(rows, func(r row) bool { return r.name() == name })
		if !ok || i < 0 {
			var names []string
			for _, r := range rows {
				names = append(names, strings.ReplaceAll(r.name(), " ", "_"))
			}
			return fmt.Errorf("%q: set a joint as NAME=VALUE; the joints here are %s", item, strings.Join(names, ", "))
		}
		val, ok := typed(value)
		if !ok {
			return fmt.Errorf("%s=%s: %q is not a number", name, value, value)
		}
		r := rows[i]
		if lo, hi := r.bounds(); val < lo-1e-9 || val > hi+1e-9 {
			return fmt.Errorf("%s %v is past its limits: it goes from %v to %v", name, val, lo, hi)
		}
		v.posed.set(r, val)
	}
	return nil
}

// readHandles reads a curve's four handles, x1,y1,x2,y2.
func readHandles(s string) ([4]float64, error) {
	var h [4]float64
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		return h, fmt.Errorf("the curve %q: give four numbers, x1,y1,x2,y2", s)
	}
	for i, p := range parts {
		v, ok := typed(p)
		if !ok {
			return h, fmt.Errorf("the curve %q: %q is not a number", s, p)
		}
		h[i] = v
	}
	return h, pose.CheckHandles(h)
}
