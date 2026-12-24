package combat

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// allPicks gives every set of picks there is: each place none, 1 or 2, and
// each mastery or none.
func allPicks() (out []progress.Twists) {
	for n := range 81 {
		var tw progress.Twists
		for at, k := 0, n; at < progress.Perks; at, k = at+1, k/3 {
			tw.Picks[at] = uint8(k % 3)
		}
		for m := range uint8(2) {
			tw.Mastery = m
			out = append(out, tw)
		}
	}
	return out
}

// Every weapon of the game has two Twists at each place, of one skill the
// keeper has by then, and a mastery; and each built one changes its skill
// and nothing else.
func TestEveryWeaponHasItsTwists(t *testing.T) {
	tu := progress.Built()
	for f := progress.Type(0); f < progress.Types; f++ {
		w := Of(f)
		if err := w.checkTwistLevels(tu); err != nil {
			t.Error(err)
		}
		for at := range progress.TwistMastery + 1 {
			want := 2
			if at == progress.TwistMastery {
				want = 1
			}
			if got := w.Choices(at); len(got) != want {
				t.Fatalf("%s offers %d at place %d, want %d", f.ID(), len(got), at, want)
			}
			for i, tw := range w.Choices(at) {
				p := Pick{at, i + 1}
				var picks progress.Twists
				if at == progress.TwistMastery {
					picks.Mastery = uint8(i + 1)
				} else {
					picks.Picks[at] = uint8(i + 1)
				}
				o := w.Twisted(picks)
				if !tw.Built {
					if o != w || w.Offers(p) {
						t.Errorf("%s: %s is not built and changes the weapon", f.ID(), tw.ID)
					}
					continue
				}
				if o == w || !w.Offers(p) || o.Names(picks) != tw.Name {
					t.Errorf("%s: %s is built and changes nothing", f.ID(), tw.ID)
					continue
				}
				for n := 1; n <= len(w.Skills); n++ {
					got, base := o.Pick(n), w.Pick(n)
					if got.ID != base.ID || got.Level != base.Level || got.Name != base.Name {
						t.Errorf("%s: %s made %s of %s", f.ID(), tw.ID, got.ID, base.ID)
					}
					if (n == tw.Skill) != (got.Twist == p) || (n == tw.Skill) != (got.Note != base.Note) || base.Twist.Choice != 0 {
						t.Errorf("%s: %s: skill %d is %+v, %q", f.ID(), tw.ID, n, got.Twist, got.Note)
					}
				}
			}
		}
	}
}

// Every set of picks makes a weapon that can fight, and the same one each
// time: the game's fighter knows its weapon by its pointer.
func TestEverySetOfPicksMakesOneWeapon(t *testing.T) {
	for f := progress.Type(0); f < progress.Types; f++ {
		w := Of(f)
		for _, tw := range allPicks() {
			o := w.Twisted(tw)
			if o != w.Twisted(tw) {
				t.Fatalf("%s: %+v made two weapons", f.ID(), tw)
			}
			if len(o.Skills) != len(w.Skills) || o.Basic.Name != w.Basic.Name || o.Kind != f {
				t.Fatalf("%s: %+v: %+v", f.ID(), tw, o)
			}
			for n := range o.Skills {
				if s := o.Skills[n]; s.Act == nil || s.ID != w.Skills[n].ID {
					t.Fatalf("%s: %+v: skill %d is %+v", f.ID(), tw, n+1, s)
				}
			}
		}
	}
	if w := Of(progress.Bow); w.Twisted(progress.Twists{Mastery: 6}) != w || (*Weapon)(nil).Twisted(progress.Twists{}) != nil {
		t.Error("a mastery there is not made a weapon")
	}
}

// The numbers of a few, through the reader: angles are still radians, what
// null takes away is gone, and the file's own skill is as it was.
func TestTwistsChangeTheirSkills(t *testing.T) {
	bow, staff := Of(progress.Bow), Of(progress.FireStaff)
	five := bow.Twisted(progress.Twists{Picks: [progress.Perks]uint8{0, 0, 2}}).Pick(3)
	if five.Shot.Count != 5 || math.Abs(five.Shot.Spread-14*math.Pi/180) > 1e-9 || five.Harm != 8 || five.Shot.Range != bow.Pick(3).Shot.Range {
		t.Errorf("Fan of Five: %+v, %+v", five, five.Shot)
	}
	if three := bow.Pick(3); three.Shot.Count != 3 || three.Harm != 8 {
		t.Errorf("Triple Shot itself changed: %+v", three.Shot)
	}
	hoop := staff.Twisted(progress.Twists{Picks: [progress.Perks]uint8{0, 1}}).Pick(2)
	if hoop.Around != 0 || hoop.Burn != nil || hoop.Knock != 0 || hoop.Spot == nil || hoop.Spot.Follow == nil || hoop.Spot.Push != 2 {
		t.Errorf("Hoop: %+v", hoop)
	}
}

// A mastery of a skill with a Twist keeps both, and its own change over a
// Twist that needs another takes the place of the first.
func TestAMasteryGoesOverATwist(t *testing.T) {
	bow := Of(progress.Bow)
	rain := func(pick uint8) *Skill {
		return bow.Twisted(progress.Twists{Picks: [progress.Perks]uint8{pick}, Mastery: 1}).Pick(1)
	}
	if s := rain(0); s.Spot.Radius != 4 || s.Spot.End.Harm != 12 || s.Spot.Follow != nil || s.Harm != 6 {
		t.Errorf("Encore! alone: %+v", s.Spot)
	}
	if s := rain(1); s.Spot.Radius != 4 || s.Spot.End.Harm != 12 || s.Spot.Follow == nil {
		t.Errorf("Encore! over Following Cloud: %+v", s.Spot)
	}
	if s := rain(2); s.Spot.Radius != 4 || s.Spot.End.Harm != 36 || s.Harm != 0 {
		t.Errorf("Encore! over Downpour: %+v", s.Spot)
	}
	if got := rain(1).Twist; got != (Pick{progress.TwistMastery, 1}) {
		t.Errorf("it shows as %+v, want the mastery", got)
	}
}

// A keeper is asked for the places that are open, have none picked, and
// have something built to pick.
func TestDueLeavesOutWhatIsNotBuilt(t *testing.T) {
	tu, w := progress.Built(), Of(progress.Bow)
	c := progress.New()
	if got := w.Due(tu, c); len(got) != 0 {
		t.Errorf("a new keeper is due %v", got)
	}
	c.Weapons[progress.Bow].Level = progress.MaxLevel
	want := []int{}
	for at := range progress.TwistMastery + 1 {
		if w.Offers(Pick{at, 1}) || w.Offers(Pick{at, 2}) {
			want = append(want, at)
		}
	}
	if got := w.Due(tu, c); len(got) != len(want) || len(want) == 0 {
		t.Errorf("due %v, want %v", got, want)
	}
	c.Weapons[progress.Bow].Twists.Picks[want[0]] = 1
	if got := w.Due(tu, c); len(got) != len(want)-1 || got[0] == want[0] {
		t.Errorf("after a pick: due %v", got)
	}
}

// A mistake in a Twist stops the file, and the message says where.
func TestABadTwistIsRefused(t *testing.T) {
	b, err := data.Weapons.ReadFile(WeaponsFile)
	if err != nil {
		t.Fatal(err)
	}
	type obj = map[string]any
	const bow = "weapons[2].twists"
	for name, c := range map[string]struct {
		edit func(bow obj, pair []any, first obj)
		want string
	}{
		"three pairs":      {func(b obj, _ []any, _ obj) { b["twists"] = b["twists"].([]any)[:3] }, bow + ": has 3 pairs"},
		"no masteries":     {func(b obj, _ []any, _ obj) { delete(b, "masteries") }, "masteries: has 0"},
		"one choice":       {func(b obj, p []any, _ obj) { b["twists"].([]any)[2] = p[:1] }, "has 1 values, want 2"},
		"a bad id":         {func(_ obj, _ []any, f obj) { f["id"] = "Boom!" }, bow + "[3][1]: id"},
		"an id twice":      {func(_ obj, _ []any, f obj) { f["id"] = "downpour" }, "used twice"},
		"no such skill":    {func(_ obj, _ []any, f obj) { f["skill"] = "sneeze" }, `skill "sneeze" is not one`},
		"another's skill":  {func(_ obj, _ []any, f obj) { f["skill"] = "snare_arrow" }, "change different skills"},
		"a skill twice":    {func(b obj, p []any, f obj) { retwist(b, p, "rain_of_arrows") }, "rain_of_arrows has Twists already"},
		"a long line":      {func(_ obj, _ []any, f obj) { f["line"] = strings.Repeat("la ", 30) }, "one short sentence"},
		"changes nothing":  {func(_ obj, _ []any, f obj) { f["change"] = obj{"harm": 8} }, "it changes nothing"},
		"an empty change":  {func(_ obj, _ []any, f obj) { f["change"] = obj{} }, "it is an object"},
		"a change of name": {func(_ obj, _ []any, f obj) { f["change"] = obj{"name": "Quad Shot"} }, "name stays the skill's own"},
		"a misspelling":    {func(_ obj, _ []any, f obj) { f["change"] = obj{"shot": obj{"cuont": 4}} }, `unknown field "cuont"`},
		"out of range":     {func(_ obj, _ []any, f obj) { f["change"] = obj{"shot": obj{"count": 9}} }, bow + "[3][1].change.shot: count 9"},
		"half a spot":      {func(_ obj, _ []any, f obj) { f["change"] = obj{"shot": nil, "spot": obj{"at_self": true}} }, "every_seconds"},
		"with on a twist":  {func(_ obj, _ []any, f obj) { f["with"] = obj{"downpour": obj{"harm": 1}} }, "only a mastery"},
		"with a stranger": {func(b obj, _ []any, _ obj) {
			b["masteries"].([]any)[0].(obj)["with"] = obj{"boomerangs": obj{"harm": 1}}
		}, `"boomerangs" is not a Twist of rain_of_arrows`},
		"a bad mix": {func(b obj, _ []any, _ obj) {
			b["masteries"].([]any)[0].(obj)["with"] = obj{"downpour": obj{"spot": obj{"heal": 5}}}
		}, "masteries[1] with downpour.change"},
	} {
		var f obj
		if err := json.Unmarshal(b, &f); err != nil {
			t.Fatal(err)
		}
		w := f["weapons"].([]any)[1].(obj)
		pair := w["twists"].([]any)[2].([]any)
		c.edit(w, pair, pair[0].(obj))
		bad, err := json.Marshal(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ReadWeapons("weapons.json", bad); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", name, err, c.want)
		}
	}
	tu := *progress.Built()
	tu.TwistLevels[2] = 4 // Shield Bang's own level; not a tuning progress.Read takes
	if err := CheckLevels(families, &tu); err == nil || !strings.Contains(err.Error(), "shield_bang comes at level 4") {
		t.Errorf("a Twist as early as its skill: %v", err)
	}
}

// retwist gives a pair to another skill, with a change both of its forms
// take.
func retwist(_ map[string]any, pair []any, skill string) {
	for i, p := range pair {
		p := p.(map[string]any)
		p["skill"], p["change"] = skill, map[string]any{"harm": 7 + i}
	}
}

// A weapon with no Twists in its file is itself, whatever is picked.
func TestAWeaponWithoutTwists(t *testing.T) {
	w := &Weapon{Kind: progress.Bow}
	if w.Twisted(progress.Twists{Picks: [progress.Perks]uint8{1, 1, 1, 1}, Mastery: 1}) != w || w.Offers(Pick{0, 1}) || len(w.Choices(9)) != 0 {
		t.Error("a weapon with no Twists has some")
	}
}
