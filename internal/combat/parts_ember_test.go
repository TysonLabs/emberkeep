package combat

import (
	"math"
	"strings"
	"testing"
)

// A file that breaks a rule of the parts of #482 is refused, with words that
// say what, and the same part written well is read.
func TestBadEmberPartsAreRefused(t *testing.T) {
	const (
		ball  = aShot + `,"burst":{"radius_blocks":3}`
		strip = `"clip":"staff-bolt","spot":{"strip":{"length_blocks":10,"width_blocks":2},"heal":0,"seconds":1,"every_seconds":0.5`
	)
	healing := strings.Replace(aSpot, `"heal":0`, `"heal":4`, 1)
	harming := `"harm":4,` + aSpot
	for name, c := range map[string]struct{ fields, want string }{
		"a split":             {ball + `,"split":{"count":3,"harm":3,"reach_blocks":7}}`, ""},
		"a roll":              {ball + `,"rolls":{"blocks":8,"blocks_s":8,"from_blocks":1,"to_blocks":3}}`, ""},
		"small spots after":   {harming + `,"after":{"count":5,"harm":8,"out_blocks":5,"radius_blocks":1.5,"delay_s":0.6,"every_seconds":0.25}}`, ""},
		"a glow":              {healing + `,"glow":{"heal":4,"seconds":2,"every_seconds":0.5,"reach_blocks":8}}`, ""},
		"an ember":            {healing + `,"leaves":{"heal":14,"seconds":20,"reach_blocks":1.2}}`, ""},
		"a far end":           {strip + `,"end":{"harm":20,"radius_blocks":3,"at_far_end":true}}`, ""},
		"a split, no burst":   {aShot + `,"split":{"count":3,"harm":3,"reach_blocks":7}}`, "a ball that bursts"},
		"a split and a roll":  {ball + `,"split":{"count":3,"harm":3,"reach_blocks":7},"rolls":{"blocks":8,"blocks_s":8,"from_blocks":1,"to_blocks":3}}`, "one of them"},
		"a hundred splits":    {ball + `,"split":{"count":100,"harm":3,"reach_blocks":7}}`, "count"},
		"a roll that shrinks": {ball + `,"rolls":{"blocks":8,"blocks_s":8,"from_blocks":3,"to_blocks":1}}`, "to_blocks"},
		"stars after a heal":  {healing + `,"after":{"count":5,"harm":8,"out_blocks":5,"radius_blocks":1.5,"delay_s":0.6,"every_seconds":0.25}}`, "never both"},
		"a glow that harms":   {harming + `,"glow":{"heal":4,"seconds":2,"every_seconds":0.5}}`, "never both"},
		"an ember that harms": {harming + `,"leaves":{"heal":14,"seconds":20,"reach_blocks":1.2}}`, "never both"},
		"a glow of nothing":   {healing + `,"glow":{"heal":0,"seconds":2,"every_seconds":0.5}}`, "heal"},
		"an ember for ever":   {healing + `,"leaves":{"heal":14,"seconds":600,"reach_blocks":1.2}}`, "seconds"},
		"a circle's far end":  {harming + `,"end":{"harm":20,"radius_blocks":3,"at_far_end":true}}`, "at_far_end"},
		"a pop too strong":    {strings.Replace(aSpot, `"seconds":4`, `"seconds":0.5`, 1) + `,"ward":{"absorb":20,"seconds":6,"pop":{"knock_blocks":40,"radius_blocks":3}}}`, "knock_blocks"},
		"mends more than all": {strings.Replace(aSpot, `"seconds":4`, `"seconds":0.5`, 1) + `,"ward":{"absorb":20,"seconds":6,"mends_share":2}}`, "mends_share"},
	} {
		_, err := partSkill(t, c.fields)
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

// Star Family's stars land all round their middle, each as far out, one
// after the other.
func TestSmallSpotsGoAllRound(t *testing.T) {
	a := &SmallSpots{Count: 5, Out: 5, Delay: 0.6, Every: 0.25}
	var x, z float64
	for i := range a.Count {
		at, in := a.Place(i, [3]float64{10, 2, 10}, 0.4)
		if d := math.Hypot(at[0]-10, at[2]-10); math.Abs(d-5) > 1e-9 || at[1] != 2 || math.Abs(in-0.6-0.25*float64(i)) > 1e-9 {
			t.Errorf("star %d is %.2f out and lands after %.2f s", i, d, in)
		}
		x, z = x+at[0]-10, z+at[2]-10
	}
	if math.Hypot(x, z) > 1e-6 {
		t.Error("they do not go all round")
	}
}
