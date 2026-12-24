package combat

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Every Twist and mastery of the first two weapons is built (#481).
func TestTheTwistsOfTheSwordAndTheBowAreBuilt(t *testing.T) {
	t.Parallel()
	for _, f := range []progress.Type{progress.SwordShield, progress.Bow} {
		for at := range progress.TwistMastery + 1 {
			for _, c := range Of(f).Choices(at) {
				if !c.Built {
					t.Errorf("%s: %s is not built", f.ID(), c.Name)
				}
			}
		}
	}
}

// The Whole Keep reaches as far and as wide as its own size, and it is
// still the slam.
func TestABlowOfItsOwnSize(t *testing.T) {
	t.Parallel()
	w := Of(progress.SwordShield).Twisted(progress.Twists{Mastery: 1})
	k := w.Pick(1)
	if k.Act != pose.Slam || w.Reach(k) != 8 || k.Shape().Wide != 5 || k.Shape().ReachWith(w.Length) != 8 {
		t.Fatalf("it reaches %v, as %+v", w.Reach(k), k.Shape())
	}
	at := func(x, z float64) bool { return Lands(k.Shape(), w.Reach(k), [3]float64{}, 0, [3]float64{x, 0, z}, 0) }
	if !at(7.9, 2.4) || at(8.1, 0) || at(4, 2.6) || at(-1, 0) {
		t.Error("its ground is not 8 blocks by 5")
	}
	if pose.Slam.Wide != 3 || w.Reach(&Of(progress.SwordShield).Skills[0]) != pose.Slam.Reach {
		t.Error("the slam itself changed")
	}
}

func TestSteelParts(t *testing.T) {
	t.Parallel()
	const (
		size  = `"size":{"length_blocks":8,"width_blocks":5}`
		after = `"after":{"harm":12,"length_blocks":3,"width_blocks":3,"delay_s":0.5}`
		edge  = `"edge":{"width_blocks":5,"depth_blocks":1,"height_blocks":1,"seconds":3}`
		turns = `"self":true,"clip":"spin","around":{"radius_blocks":3,"turns":3,"every_s":0.3}`
		guard = `"self":true,"clip":"block","guard":{"seconds":3,"share":0.3,"arc_deg":120,"shelter":{"most":2,"radius_blocks":3}}`
		back  = `"self":true,"clip":"bow-leap","move":{"blocks":6,"seconds":0.35,"back":true,"ready_s":6,"trap":{"pin_s":1.5,"radius_blocks":1,"seconds":8}}`
		trail = aShot + `,"trail":{"width_blocks":2,"seconds":4,"haste":{"share":1.3,"seconds":1}}}`
	)
	ok := func(fields string) *Skill {
		t.Helper()
		s, err := partSkill(t, fields)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := ok(`"harm":10,` + size + `,` + after + `,` + edge)
	if l := Levelled(s, 1.5, 1); l.After.Harm != 18 || s.After.Harm != 12 {
		t.Errorf("the second blow levelled: %d, was %d", l.After.Harm, s.After.Harm)
	}
	if s := ok(`"harm":10,` + turns); s.Turns() != 3 || s.TurnEvery() != 0.3 {
		t.Errorf("turns %d every %v", s.Turns(), s.TurnEvery())
	}
	if s := ok(`"harm":10`); s.Turns() != 1 {
		t.Error("a blow turns once")
	}
	ok(guard)
	ok(back)
	if s := ok(trail); math.Abs(s.Shot.Trail.Haste.Share-1.3) > 1e-9 {
		t.Errorf("a trail: %+v", s.Shot.Trail)
	}
	ok(aShot + `,"bounces":2}`)

	swap := func(s, old, new string) string {
		if !strings.Contains(s, old) {
			t.Fatalf("%s has no %s", s, old)
		}
		return strings.Replace(s, old, new, 1)
	}
	for name, c := range map[string]struct{ fields, want string }{
		"a size with no harm":      {size, "size"},
		"a size of a shot":         {aShot + `},` + size, "size"},
		"too long":                 {`"harm":5,` + swap(size, "8", "11"), "length_blocks"},
		"after a turn":             {`"harm":5,` + turns + `,` + after, "after"},
		"after with no harm":       {`"harm":5,` + swap(after, `"harm":12`, `"harm":0`), "harm 0"},
		"after at once":            {`"harm":5,` + swap(after, "0.5", "0"), "delay_s"},
		"an edge for ever":         {`"harm":5,` + swap(edge, `"seconds":3`, `"seconds":30`), "seconds"},
		"an edge that turns":       {`"harm":5,` + swap(edge, `}`, `,"shots":"turn"}`), "shots"},
		"an edge's sides":          {`"harm":5,` + swap(edge, `}`, `,"sides_blocks":20}`), "sides_blocks"},
		"one turn":                 {`"harm":5,` + swap(turns, `"turns":3`, `"turns":1`), "turns 1"},
		"turns at once":            {`"harm":5,` + swap(turns, `0.3`, `0`), "every_s"},
		"every with no turns":      {`"harm":5,` + swap(turns, `"turns":3,`, ``), "every_s"},
		"a shelter for nobody":     {swap(guard, `"most":2`, `"most":0`), "most 0"},
		"a shelter too far":        {swap(guard, `"radius_blocks":3`, `"radius_blocks":9`), "radius_blocks"},
		"a trap that holds long":   {swap(back, `"pin_s":1.5`, `"pin_s":15`), "pin_s"},
		"ready for ever":           {swap(back, `"ready_s":6`, `"ready_s":60`), "ready_s"},
		"bounces and returns":      {aShot + `,"bounces":1,"returns":true}`, "bounces"},
		"too many bounces":         {aShot + `,"bounces":9}`, "bounces 9"},
		"a trail of five":          {swap(trail, `"trail"`, `"count":5,"spread_deg":10,"trail"`), "count"},
		"a trail that is too fast": {swap(trail, `1.3`, `9`), "share"},
	} {
		if _, err := partSkill(t, c.fields); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want one with %q", name, err, c.want)
		}
	}
}
