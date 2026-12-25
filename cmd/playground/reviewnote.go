package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/journal"
)

// F9 (or /) keeps a review note: the window's picture, what it shows and
// what the person looking at it types. Whoever makes the clip reads the
// notes from a file and mends it while the window stays open, so a note
// has all that is needed to see the same moment again. See "Notes while
// you watch" in docs/playground.md.

// notesFile holds the notes, one JSON line each, in the -notes folder.
const notesFile = "notes.jsonl"

const (
	reviewNoteMost = 400 // the letters of a note
	noteBoxWide    = 640
	noteTextSize   = 20
)

// reviewNote is one line of the notes file.
type reviewNote struct {
	ID      string    `json:"id"`
	At      time.Time `json:"at"`
	Text    string    `json:"text"`
	Model   string    `json:"model"`
	Folder  string    `json:"creature_dir,omitempty"` // of -creature-dir, when it shows that creature
	Data    string    `json:"data,omitempty"`         // of -data
	Motion  string    `json:"motion"`
	MS      int       `json:"ms"` // into this playing of the movement
	Phase   string    `json:"phase,omitempty"`
	Key     string    `json:"key,omitempty"` // a creature's clip: the key here, or the two it is between
	Posing  bool      `json:"posing,omitempty"`
	View    string    `json:"view"`
	Cam     string    `json:"cam"`     // as -cam takes it: yaw,pitch,dist
	Picture string    `json:"picture"` // the file beside this one
}

// reviewing is the note being made.
type reviewing struct {
	dir    string // the -notes folder
	due    bool   // the key was pressed: taken once this frame is drawn
	open   bool   // the box is open
	paused bool   // the movement was stopped before the key was pressed
	note   reviewNote
	shot   *rl.Image
}

// askNote stops the movement, so that the picture and the note are of the
// frame the person saw.
func (v *viewer) askNote() {
	v.review.due, v.review.paused = true, v.paused
	v.paused, v.nudge = true, 0
}

// takeNote keeps the frame just drawn and opens the box.
func (v *viewer) takeNote(at time.Time) error {
	r := &v.review
	r.due = false
	img := rl.LoadImageFromScreen()
	if img == nil || img.Width == 0 {
		v.paused = r.paused
		return errors.New("could not read the window's picture")
	}
	r.shot, r.note, r.open = img, v.noteNow(at), true
	for rl.GetCharPressed() > 0 { // the key that opened it is not its first letter
	}
	rl.SetExitKey(0) // Escape leaves the note, not the window
	return nil
}

// noteNow gives a note of what the window shows, with no words yet.
func (v *viewer) noteNow(at time.Time) reviewNote {
	id := journal.MarkID(at)
	n := reviewNote{
		ID: id, At: at, Model: v.models[v.model].Name, Motion: v.motions[v.motion],
		Posing: v.posed.on, View: viewNames[v.view], Picture: "note-" + id + ".png",
		Cam: fmt.Sprintf("%.1f,%.1f,%.2f", v.cam.angle, math.Atan(v.cam.rise)*180/math.Pi, v.eyeAway),
	}
	if devData != nil {
		n.Data = absolute(devData.Path())
	}
	into := v.clock
	if k := v.beast.Kind; k != nil {
		n.View = viewNames[thirdView]
		if isExternal(k) {
			n.Folder = absolute(outside.dir)
			if outside.data != "" {
				n.Data = absolute(outside.data)
			}
		}
		if spinning {
			n.Motion = turntable
		} else if c := v.beastClip(); c != nil {
			_, into = beastCycle(c, v.clock)
			i := c.KeyBefore(into)
			if at := c.KeyAt(into); at >= 0 {
				n.Key = keyWords(at, c.Keys[at].Name)
			} else if i >= 0 && i+1 < len(c.Keys) {
				n.Key = "between " + keyWords(i, c.Keys[i].Name) + " and " + keyWords(i+1, c.Keys[i+1].Name)
			}
		}
	} else if v.clip != nil {
		_, into = v.clip.cycle(v.clock)
	}
	if !spinning && v.timed() {
		phase, hit := v.phase()
		if n.Phase = phase; hit {
			n.Phase = strings.TrimSpace(phase + " HIT")
		}
	}
	n.MS = int(math.Round(into * 1000))
	return n
}

func keyWords(i int, name string) string {
	if name == "" {
		return fmt.Sprintf("key %d", i+1)
	}
	return fmt.Sprintf("key %d (%s)", i+1, name)
}

func absolute(path string) string {
	if full, err := filepath.Abs(path); err == nil {
		return full
	}
	return path
}

// noteKeys takes every key while the box is open: Enter keeps the note,
// Escape leaves it.
func (v *viewer) noteKeys() {
	for c := rl.GetCharPressed(); c > 0; c = rl.GetCharPressed() {
		v.review.note.typeRune(rune(c))
	}
	if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
		v.review.note.unType()
	}
	switch {
	case rl.IsKeyPressed(rl.KeyEnter), rl.IsKeyPressed(rl.KeyKpEnter):
		v.keepNote()
	case rl.IsKeyPressed(rl.KeyEscape):
		v.closeNote()
	}
}

func (n *reviewNote) typeRune(c rune) {
	if c >= ' ' && len([]rune(n.Text)) < reviewNoteMost {
		n.Text += string(c)
	}
}

func (n *reviewNote) unType() {
	if t := []rune(n.Text); len(t) > 0 {
		n.Text = string(t[:len(t)-1])
	}
}

// keepNote saves the note and closes the box. When it cannot be saved the
// box stays, so that what was typed is not lost. A note with no words is
// kept too: its picture may say enough.
func (v *viewer) keepNote() {
	r := &v.review
	path, err := r.note.save(r.dir, func(p string) bool { return rl.ExportImage(*r.shot, p) })
	if err != nil {
		v.ed.say(err.Error(), true)
		return
	}
	fmt.Printf("note at %s %d ms: %s\n", r.note.Motion, r.note.MS, r.note.Text)
	v.closeNote()
	v.ed.say("kept the note in "+path, false)
}

// save writes the picture, then the line that names it.
func (n reviewNote) save(dir string, picture func(string) bool) (string, error) {
	n.Text = strings.TrimSpace(n.Text)
	line, err := json.Marshal(n)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("could not make the folder for notes: %v", err)
	}
	if p := filepath.Join(dir, n.Picture); !picture(p) {
		return "", fmt.Errorf("could not save the picture to %s", p)
	}
	path := filepath.Join(dir, notesFile)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return "", fmt.Errorf("could not keep the note: %v", err)
	}
	_, err = f.Write(append(line, '\n'))
	if err := errors.Join(err, f.Close()); err != nil {
		return "", fmt.Errorf("could not keep the note: %v", err)
	}
	return path, nil
}

// closeNote closes the box, and the movement goes on if it was going.
func (v *viewer) closeNote() {
	r := &v.review
	if !r.open {
		return
	}
	if r.shot != nil {
		rl.UnloadImage(r.shot)
	}
	v.paused = r.paused
	r.open, r.shot, r.note = false, nil, reviewNote{}
	rl.SetExitKey(rl.KeyEscape)
}

// endNote keeps what was typed when the window is closed over the box.
func (v *viewer) endNote() {
	if v.review.open && strings.TrimSpace(v.review.note.Text) != "" {
		v.keepNote()
		if v.review.open {
			fmt.Fprintln(os.Stderr, "playground: the note was not kept:", v.review.note.Text)
		}
	}
	v.closeNote()
}

// drawNote draws the box over the foot of the window.
func (v *viewer) drawNote() {
	if !v.review.open {
		return
	}
	n := &v.review.note
	sw, sh := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	wide := min(noteBoxWide, sw-24)
	lines := wrapNote(n.Text+"_", wide-24, func(s string) float32 { return float32(rl.MeasureText(s, noteTextSize)) })
	tall := float32(68 + len(lines)*24)
	box := rl.NewRectangle((sw-wide)/2, sh-tall-barBelow-24, wide, tall)
	rl.DrawRectangleRec(box, rl.NewColor(250, 248, 240, 245))
	rl.DrawRectangleLinesEx(box, 2, ink)
	x, y := int32(box.X)+12, int32(box.Y)+10
	rl.DrawText(fmt.Sprintf("What should change?   %s, %d ms", n.Motion, n.MS), x, y, 16, ink)
	for i, l := range lines {
		rl.DrawText(l, x, y+24+int32(i*24), noteTextSize, ink)
	}
	rl.DrawText("enter  keep the note      escape  leave it", x, y+30+int32(len(lines)*24), 16, ink)
}

// wrapNote splits a text into lines no wider than wide, at its spaces, and
// inside a word that is wider than a whole line.
func wrapNote(text string, wide float32, measure func(string) float32) []string {
	var out []string
	line, space := []rune{}, -1
	for _, c := range text {
		line = append(line, c)
		if c == ' ' {
			space = len(line)
		}
		if measure(string(line)) <= wide || len(line) == 1 || c == ' ' {
			continue
		}
		cut := space
		if cut <= 0 {
			cut = len(line) - 1
		}
		out = append(out, strings.TrimRight(string(line[:cut]), " "))
		line, space = append([]rune{}, line[cut:]...), -1
	}
	return append(out, string(line))
}
