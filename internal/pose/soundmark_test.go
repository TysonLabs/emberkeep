package pose

import (
	"bytes"
	"strings"
	"testing"
)

const marked = `"events": [
    {"ms": 0, "sound": "hits.a"},
    {"ms": 332.5, "sound": "hits.b"}
  ],
  "keys"`

func shippedSlash(t *testing.T) string {
	t.Helper()
	a := *Slash
	return string(WriteClip(&a))
}

func TestAClipsSoundsAreReadAndWrittenBack(t *testing.T) {
	file := strings.Replace(shippedSlash(t), `"keys"`, marked, 1)
	a, err := ReadClip("slash.json", []byte(file))
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Sounds) != 2 || a.Sounds[1] != (SoundMark{At: 0.3325, Sound: "hits.b"}) {
		t.Fatalf("got %+v", a.Sounds)
	}
	if got := WriteClip(a); !bytes.Equal(got, []byte(file)) {
		t.Errorf("written back otherwise:\n%s", got)
	}
	// The editor's undo and the clips put in use keep them.
	s := a.State()
	a.Sounds = nil
	a.SetState(s)
	if len(a.Sounds) != 2 {
		t.Error("undo lost the sounds")
	}
	if err := a.EndAt(0.3); err == nil {
		t.Error("the clip was cut before its last sound")
	}
	useMovesFor(t, map[string]*Action{"slash": a}) // the built-in clips come back after
	if len(Slash.Sounds) != 2 {
		t.Error("the clip in use has no sounds")
	}
}

func TestAStanceAndAMoveHaveSoundsToo(t *testing.T) {
	loop := `{"$schema_version": 1, "action": "ready", "layer": "upper", "loop": true, "blend_ms": 100, "events": [{"ms": %, "sound": "hits.a"}], "keys": [{"ms": 0, "ease": "linear", "joints": {}}, {"ms": 500, "joints": {}}]}`
	a, err := ReadClip("ready.json", []byte(strings.Replace(loop, "%", "499", 1)))
	if err != nil || len(a.Sounds) != 1 {
		t.Fatalf("%v %+v", err, a)
	}
	if err := a.EndAt(0.499); err == nil {
		t.Error("the loop was cut at its sound")
	}
	if _, err := ReadClip("ready.json", []byte(strings.Replace(loop, "%", "500", 1))); err == nil {
		t.Error("a loop has a sound at its end")
	}
	once := strings.NewReplacer(`"loop": true, "blend_ms": 100, `, "", "ready", "wave", "%", "500").Replace(loop)
	if a, err := ReadClip("wave.json", []byte(once)); err != nil || len(a.Sounds) != 1 {
		t.Errorf("%v %+v", err, a)
	}
}

func TestAWrongSoundMarkIsRefused(t *testing.T) {
	for _, c := range []struct{ events, says string }{
		{`[]`, "leave it out"},
		{`[{"ms": -1, "sound": "hits.a"}]`, "not a time"},
		{`[{"ms": 99999, "sound": "hits.a"}]`, "the clip ends"},
		{`[{"ms": 20, "sound": "hits.a"}, {"ms": 10, "sound": "hits.a"}]`, "before the event before"},
		{`[{"ms": 20, "sound": "Hit"}]`, "family.thing"},
		{`[{"ms": 20}]`, `no "sound"`},
		{`[{"ms": 20, "sound": "hits.a", "gain": 1}]`, "unknown field"},
	} {
		file := strings.Replace(shippedSlash(t), `"keys"`, `"events": `+c.events+`, "keys"`, 1)
		if _, err := ReadClip("slash.json", []byte(file)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want %q", c.events, err, c.says)
		}
	}
}

func TestSoundsBetween(t *testing.T) {
	m := []SoundMark{{0, "a.a"}, {0.1, "a.b"}, {0.1, "a.c"}, {0.3, "a.d"}}
	for _, c := range []struct {
		from, to float64
		want     int
	}{{-1, 0, 1}, {0, 0.05, 0}, {0, 0.1, 2}, {0.1, 0.3, 1}, {-1, 9, 4}, {0.3, 9, 0}, {0.3, 0.1, 0}} {
		if got := SoundsBetween(m, c.from, c.to); len(got) != c.want {
			t.Errorf("from %v to %v: %v, want %d", c.from, c.to, got, c.want)
		}
	}
}

func TestAPersonsClipHasNoEffectsAtBones(t *testing.T) {
	for _, event := range []string{
		`{"ms": 20, "vfx": "arrow", "bone": "head"}`, `{"ms": 20, "cue": "glint", "bone": "head"}`, `{"ms": 20, "sound": "hits.a", "bone": "head"}`,
	} {
		_, err := ReadClip("slash.json", []byte(strings.Replace(shippedSlash(t), `"keys"`, `"events": [`+event+`], "keys"`, 1)))
		if err == nil || !strings.Contains(err.Error(), "slash.json") || !strings.Contains(err.Error(), "event 1: a person's clip has only sounds") {
			t.Errorf("%s: %v", event, err)
		}
	}
}
