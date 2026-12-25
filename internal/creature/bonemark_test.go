package creature

import (
	"bytes"
	"strings"
	"testing"
)

// withEvents gives the file of the Cinderhound's attack with events, a
// line for each.
func withEvents(lines ...string) []byte {
	k := Cinderhound
	return []byte(strings.Replace(string(k.WriteClip(k.AttackClip)), `"keys"`,
		"\"events\": [\n    "+strings.Join(lines, ",\n    ")+"\n  ],\n  \"keys\"", 1))
}

func TestAClipHasEffectsAndCuesAtItsBones(t *testing.T) {
	k := Cinderhound
	file := withEvents(
		`{"ms": 0, "cue": "glint", "bone": "head"}`,
		`{"ms": 100, "sound": "creatures.a"}`,
		`{"ms": 100, "vfx": "barf_lob", "bone": "jaw"}`,
		`{"ms": 332.5, "sound": "creatures.b"}`,
		`{"ms": 400, "cue": "flare", "bone": "jaw"}`)
	c, err := k.ReadClip("lunge.json", file)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Sounds) != 2 || c.Sounds[1].At != 0.3325 {
		t.Errorf("the sounds are %+v", c.Sounds)
	}
	want := []BoneMark{{At: 0, Cue: "glint", Bone: "head"}, {At: 0.1, VFX: "barf_lob", Bone: "jaw"}, {At: 0.4, Cue: "flare", Bone: "jaw"}}
	if len(c.Marks) != 3 || c.Marks[0] != want[0] || c.Marks[1] != want[1] || c.Marks[2] != want[2] {
		t.Errorf("the marks are %+v", c.Marks)
	}
	if b := k.WriteClip(c); !bytes.Equal(b, file) {
		t.Errorf("written back otherwise:\n%s", b)
	}
	// Undo keeps them, and shares nothing with the clip.
	s := c.State()
	c.Marks[0].Bone = "jaw"
	c.Sounds = nil
	c.SetState(s)
	if b := k.WriteClip(c); !bytes.Equal(b, file) {
		t.Errorf("after undo:\n%s", b)
	}
}

func TestABadEventSaysWhatIsWrong(t *testing.T) {
	const good = `{"ms": 10, "sound": "creatures.a"}`
	for _, c := range []struct {
		event string
		want  []string
	}{
		{`{"ms": 100, "vfx": "arrow", "bone": "wing"}`, []string{"lunge.json", "event 2", `"wing"`, "the bones are", "jaw"}},
		{`{"ms": 100, "cue": "boom", "bone": "jaw"}`, []string{"lunge.json", "event 2", `"boom"`, "glint, flare"}},
		{`{"ms": 100}`, []string{"event 2", `no "sound", "vfx" or "cue"`}},
		{`{"ms": 100, "bone": "jaw"}`, []string{"event 2", `no "sound", "vfx" or "cue"`}},
		{`{"ms": 100, "sound": "creatures.a", "vfx": "arrow", "bone": "jaw"}`, []string{"event 2", "sound and vfx"}},
		{`{"ms": 100, "vfx": "arrow", "cue": "glint", "bone": "jaw"}`, []string{"event 2", "vfx and cue"}},
		{`{"ms": 100, "vfx": "arrow"}`, []string{"event 2", `no "bone"`, "jaw"}},
		{`{"ms": 100, "sound": "creatures.a", "bone": "jaw"}`, []string{"event 2", "a sound has no bone"}},
		{`{"ms": 100, "sound": "Bad Name"}`, []string{"event 2: "}},
		{`{"ms": 5, "vfx": "arrow", "bone": "jaw"}`, []string{"event 2", "before the event before it"}},
		{`{"ms": 100000, "vfx": "arrow", "bone": "jaw"}`, []string{"event 2", "the clip ends at"}},
	} {
		_, err := Cinderhound.ReadClip("lunge.json", withEvents(good, c.event))
		if err == nil {
			t.Errorf("%s was read", c.event)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %q does not say %q", c.event, err, w)
			}
		}
	}
}
