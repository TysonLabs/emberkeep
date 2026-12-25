package creature

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestACreaturesClipHasSounds(t *testing.T) {
	k := Cinderhound
	c := k.AttackClip
	file := strings.Replace(string(k.WriteClip(c)), `"keys"`, "\"events\": [\n    {\"ms\": 100, \"sound\": \"creatures.a\"}\n  ],\n  \"keys\"", 1)
	got, err := k.ReadClip(c.Name+".json", []byte(file))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Sounds) != 1 || got.Sounds[0].At != 0.1 {
		t.Fatalf("got %+v", got.Sounds)
	}
	if b := k.WriteClip(got); !bytes.Equal(b, []byte(file)) {
		t.Errorf("written back otherwise:\n%s", b)
	}
	s := got.State()
	got.Sounds = nil
	if got.SetState(s); len(got.Sounds) != 1 {
		t.Error("undo lost the sounds")
	}
	if _, err := k.ReadClip(c.Name+".json", []byte(strings.Replace(file, `"ms": 100`, `"ms": 100000`, 1))); err == nil {
		t.Error("a sound after the clip's end was read")
	}
}

func TestSoundsStretchWithTheClip(t *testing.T) {
	c := &Clip{WindUp: 0.8, Hit: 0.8, ms: [3]float64{800, 1400, 400}}
	for _, v := range []struct{ at, want float64 }{{0, 0}, {0.4, 0.8}, {0.8, 1.6}, {1.7, 2.6}, {2.6, 3.6}} {
		if got := c.SoundTime(v.at, 1.6, 3.6); math.Abs(got-v.want) > 1e-9 {
			t.Errorf("%v comes at %v, want %v", v.at, got, v.want)
		}
	}
	// A clip that hits after its wind-up stretches about its hit, as the
	// game stretches the body: a mark on the hit stays on it (#567).
	c = &Clip{WindUp: 0.65, Hit: 0.76, ms: [3]float64{650, 500, 500}}
	for _, v := range []struct{ at, want float64 }{{0.38, 0.6}, {0.76, 1.2}, {1.65, 3}} {
		if got := c.SoundTime(v.at, 1.2, 3); math.Abs(got-v.want) > 1e-9 {
			t.Errorf("with a later hit, %v comes at %v, want %v", v.at, got, v.want)
		}
	}
}
