package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
)

// noteViewer shows a clip of a creature from a folder, with no window.
func noteViewer(t *testing.T, clip string) (*viewer, string) {
	t.Helper()
	dir := draftCreature(t, []string{"attack"}, []string{"special"}, []string{"idle"})
	k := openDraft(t, dir, "").kind
	v := &viewer{models: []figure.Model{{Name: k.Name, Kind: k}}, motions: beastMotions(k), cam: homeCamera, eyeAway: 7.25}
	v.motion = slices.Index(v.motions, clip)
	v.beast = creature.Animator{Kind: k}
	return v, dir
}

// A note says where in the clip it was made, in the playing it was made
// in, and its camera is one -cam takes.
func TestANoteSaysWhatTheWindowShowed(t *testing.T) {
	v, dir := noteViewer(t, "special")
	c := v.beastClip()
	v.clock = 2*beastPeriod(c) + 0.6
	v.cam.angle = 123.4
	n := v.noteNow(time.Now())
	if n.Model != "Draft Hound" || n.Motion != "special" || n.MS != 600 || n.Folder != dir {
		t.Errorf("the note says %+v", n)
	}
	if n.Key != "between key 2 and key 3" {
		t.Errorf("the note is at %q", n.Key)
	}
	cam, err := parseCam(n.Cam)
	if err != nil || cam.cam.angle != 123.4 || cam.cam.dist != 7.25 {
		t.Errorf("-cam %s gives %+v, %v", n.Cam, cam, err)
	}
	v.clock = 0.4
	if n = v.noteNow(time.Now()); n.Key != "key 2" {
		t.Errorf("on a key, the note is at %q", n.Key)
	}
}

// The moment of a note can be pictured again, for any clip.
func TestAnyClipCanBePicturedAtATime(t *testing.T) {
	for _, clip := range []string{"attack", "special", "idle"} {
		v, _ := noteViewer(t, clip)
		shots, err := v.snapShots([]string{"250"})
		if err != nil || len(shots) != 1 || shots[0].t != 0.25 {
			t.Errorf("%s at 250 ms: %v, %v", clip, shots, err)
		}
		for _, bad := range []string{"soon", "-1", "90000", "NaN"} {
			if _, err := v.snapShots([]string{bad}); err == nil {
				t.Errorf("%s took -at %s", clip, bad)
			}
		}
	}
}

func TestNotesAreAddedToTheFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new", "notes")
	for _, text := range []string{" club too low\t", `the "roar" is late`} {
		n := reviewNote{ID: "a", Picture: "a.png", Text: text}
		if _, err := n.save(dir, func(string) bool { return true }); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := (reviewNote{}).save(dir, func(string) bool { return false }); err == nil {
		t.Error("a note whose picture was not saved was kept")
	}
	b, err := os.ReadFile(filepath.Join(dir, notesFile))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var n reviewNote
		if err := json.Unmarshal([]byte(l), &n); err != nil {
			t.Fatal(err)
		}
		got = append(got, n.Text)
	}
	if !slices.Equal(got, []string{"club too low", `the "roar" is late`}) {
		t.Errorf("the file has %q", got)
	}
}

func TestANoteWrapsInItsBox(t *testing.T) {
	letters := func(s string) float32 { return float32(len([]rune(s))) }
	for text, want := range map[string][]string{
		"":                 {""},
		"hold the wind-up": {"hold the", "wind-up"},
		"abcdefghijklmno":  {"abcdefghij", "klmno"},
	} {
		if got := wrapNote(text, 10, letters); !slices.Equal(got, want) {
			t.Errorf("%q wraps as %q, want %q", text, got, want)
		}
	}
}
