package echo

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Every creature teaches one Echo, and the seedling too.
func TestEveryCreatureTeachesOne(t *testing.T) {
	b := Built()
	if len(b.Echoes) != 10 {
		t.Errorf("there are %d Echoes, not ten", len(b.Echoes))
	}
	for _, k := range append([]string{Seedling}, dungeon.Kinds...) {
		if b.From(k) == nil {
			t.Errorf("%s teaches nothing", k)
		}
	}
	if b.Of("sprout_hop") == nil || b.Of("sprout_hop").Creature != dungeon.Sproutling || b.Of("tea") != nil {
		t.Error("Of finds the wrong ones")
	}
}

// Every Echo ends on a pose held for half a second, where friends laugh, and
// keeps both feet out of the ground while it is upright.
func TestEveryEchoEndsHeldAndStaysAboveTheGround(t *testing.T) {
	clips, err := pose.BuiltInClips()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range Built().Echoes {
		c := clips[e.Clip]
		if n := len(c.Keys); c.Keys[n-1].At-c.Keys[n-2].At < 0.5 || !c.Hold {
			t.Errorf("%s: its last pose is held for %.2f s", e.ID, c.Keys[n-1].At-c.Keys[n-2].At)
		}
		for at := 0.0; at <= e.Seconds; at += 0.02 {
			p := c.Over(pose.Pose{Body: pose.Standard, Hips: pose.Standard.HipHeight()}, at)
			if s := p.Soles(); p.Tumble == 0 && math.Min(s[0], s[1]) < -1e-6 {
				t.Errorf("%s: a foot is %.2f blocks in the ground at %.2f s", e.ID, -math.Min(s[0], s[1]), at)
				break
			}
		}
	}
}

// A mistake in the file is refused, and says where it is: above all a
// number that would make an Echo more than a joke.
func TestAWrongFileIsRefused(t *testing.T) {
	clips, err := pose.BuiltInClips()
	if err != nil {
		t.Fatal(err)
	}
	b, err := data.Echoes.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	good := string(b)
	for _, c := range []struct{ name, was, is, says string }{
		{"harm", `"pop_ms": 1050,`, `"pop_ms": 1050, "harm": 1,`, "harm"},
		{"a creature that is none", `"sproutling"`, `"teapot"`, "echoes[0].creature"},
		{"a creature twice", `"cinderhound"`, `"sproutling"`, "echoes[1].creature"},
		{"an id twice", `"puppy_pounce"`, `"sprout_hop"`, "echoes[1].id"},
		{"no clip", `"echo-mud-pie"`, `"echo-pie"`, "echoes[2].clip"},
		{"a clip that hits", `"echo-mud-pie"`, `"slam"`, "echoes[2].clip"},
		{"a pop after the end", `"pop_ms": 1050`, `"pop_ms": 9000`, "echoes[0].pop_ms"},
		{"a long word", `"Boing!"`, `"Boing boing!"`, "echoes[0].word"},
		{"no reach", `"reach_blocks": 8`, `"reach_blocks": 0`, "reach_blocks"},
	} {
		file := strings.Replace(good, c.was, c.is, 1)
		if file == good {
			t.Fatalf("%s: nothing was changed", c.name)
		}
		if _, err := Read(File, []byte(file), clips); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error about %s", c.name, err, c.says)
		}
	}
}
