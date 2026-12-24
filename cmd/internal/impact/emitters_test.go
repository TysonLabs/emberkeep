package impact

import (
	"bytes"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

func TestEmittersWriteBackTheSame(t *testing.T) {
	b, err := data.Effects.ReadFile("effects/emitters.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := ReadEmitters("emitters.json", b)
	if err != nil {
		t.Fatal(err)
	}
	if got := WriteEmitters(f); !bytes.Equal(got, b) {
		t.Errorf("written back differently:\n%s", got)
	}
}

// The caps of spec section 10; a hit may throw as many cubes as a skill at
// level 10 does (#479).
func TestTheQualityCapsAreTheSpecs(t *testing.T) {
	for _, c := range []struct {
		q    Quality
		want Caps
	}{
		{High, Caps{DebrisPerHit: 100, Debris: 300, Puffs: 64, Bits: 120}},
		{Low, Caps{DebrisPerHit: 34, Debris: 96, Puffs: 24, Bits: 40}},
		{EffectsOff, Caps{DebrisPerHit: 0, Debris: 0, Puffs: 8, Bits: 0}},
	} {
		if got := CapsOf(c.q); got != c.want {
			t.Errorf("%v: %+v, want %+v", c.q, got, c.want)
		}
	}
}

func TestWrongEmittersAreRefused(t *testing.T) {
	good, err := data.Effects.ReadFile("effects/emitters.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, from, to, says string }{
		{"a wrong version", `"$schema_version": 1`, `"$schema_version": 2`, "version"},
		{"an unknown field", `"cap_shrink_ms": 300`, `"cap_shrink": 300`, `unknown field "cap_shrink"`},
		{"an unknown move", `"brambleback_roll": {`, `"bramble_roll": {`, `moves has no "brambleback_roll"`},
		{"an unknown material", `"brick": {`, `"bricks": {`, `materials has no "brick"`},
		{"an unknown kind", `"kind": "splinter"`, `"kind": "stick"`, `kind is "stick"`},
		{"an unknown block", `"Planks",`, `"Plank",`, `no block has that name`},
		{"a block in two materials", `"Planks",`, `"Sand",`, `already sand's`},
		{"an unknown aim", `"aim": "sides"`, `"aim": "up"`, `aim is "up"`},
		{"an unknown extras column", `"extras": "slam"`, `"extras": "crush"`, `extras is "crush"`},
		{"Low above High", `"debris_on_screen": 96`, `"debris_on_screen": 400`, "quality.low.debris_on_screen is above"},
		{"Off above Low", `"puffs_on_screen": 8`, `"puffs_on_screen": 30`, "quality.off has a cap above"},
		{"a spark with no tail", `"tail_colour": "#F2C14E"`, `"tail_colour": ""`, "tail_colour"},
		{"a shrink longer than the life", `"shrink_ms": 500`, `"shrink_ms": 5000`, "shrink_ms is 5000"},
		{"a negative count", `"count": 18`, `"count": -1`, "count is -1"},
		{"a bad colour", `"colour": "#FFF4DC"`, `"colour": "cream"`, "colour: ground, or"},
		{"no time to shrink away", `"cap_shrink_ms": 300`, `"cap_shrink_ms": 0`, "cap_shrink_ms"},
		{"a telegraph share above 1", `"debris_share": 0.6`, `"debris_share": 1.6`, "in_telegraph.debris_share"},
	} {
		f := strings.Replace(string(good), c.from, c.to, 1)
		if f == string(good) {
			t.Fatalf("%s: the change did not apply", c.name)
		}
		if _, err := ReadEmitters("emitters.json", []byte(f)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error saying %q", c.name, err, c.says)
		}
	}
}
