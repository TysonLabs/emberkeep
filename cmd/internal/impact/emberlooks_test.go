package impact

import (
	"math"
	"slices"
	"testing"
)

// The shipped looks of the Fire Staff and the Ember Censer (#479,
// docs/storyboards/effects.md): what each skill must show, whatever
// design tunes.

// emberSkills are the two weapons' effects that land on a circle, with
// the circle's radius and whether they mend or ward.
var emberSkills = []struct {
	name   string
	radius float64
	mends  bool
}{
	{"burning_ground", 2.5, false}, {"fire_ring", 3.5, false}, {"arcane_nova", 4.5, false}, {"sanctuary_pulse", 6, true}, {"flame_line", 1, false}, {"fireball_burst", 3, false}, {"meteor", 4, false},
	{"ring_of_embers", 3, true}, {"warm_glow", 2, true}, {"ember_shield", 3, true}, {"drowsy_smoke", 3.5, false}, {"rekindle", 4, true},
}

// Only what mends or wards rises in sky pluses, and only what harms burns
// in tongues of flame: the shape says it to a player who cannot tell the
// colours apart.
func TestTheShapeSaysWhetherASkillHelpsOrHarms(t *testing.T) {
	f := BuiltInOrFail(t)
	for _, s := range emberSkills {
		plus, tongue := false, false
		for _, e := range f.Abilities[s.name].Emitters {
			plus = plus || (e.Sprite == SpriteEmber && slices.Contains(e.Colour, "#58C4FF"))
			tongue = tongue || (e.Kind == kindFlame && (e.Sprite == "" || e.Sprite == SpriteFlame))
		}
		if plus != s.mends {
			t.Errorf("%s: sky pluses %v, want %v", s.name, plus, s.mends)
		}
		if s.mends && tongue {
			t.Errorf("%s helps, and burns in tongues of flame", s.name)
		}
	}
}

// Every skill lands and leaves something in every setting that shows
// effects, and as a friend's, even at Low with Reduced motion.
func TestEveryEmberSkillLandsAndLeavesInEverySetting(t *testing.T) {
	if err := UseBuiltIn(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { SetQuality(High); SetReducedMotion(false) })
	for _, s := range emberSkills {
		for _, q := range []Quality{High, Low} {
			for _, calm := range []bool{false, true} {
				for _, friend := range []bool{false, true} {
					SetQuality(q)
					SetReducedMotion(calm)
					var e Effects
					k := AbilityKey{s.name, 1}
					a := Anchor{Radius: s.radius, Life: 1, Friend: friend, Timed: s.name == "fire_ring", HitAt: 0.4, Since: 0.4}
					e.Track(k, a)
					if len(e.Motes()) == 0 {
						t.Errorf("%s shows nothing at its hit: %v, calm %v, friend %v", s.name, q, calm, friend)
					}
					var last Effects // only what it leaves
					last.Track(k, a)
					last.Sweep()
					last.motes = nil
					last.Sweep()
					if len(last.Motes()) == 0 && !slices.ContainsFunc(TunedAbilities().Abilities[s.name].Emitters, burnsOn) {
						t.Errorf("%s leaves nothing: %v, calm %v, friend %v", s.name, q, calm, friend)
					}
				}
			}
		}
	}
}

// burnsOn says an emitter goes on after the hit, as long as its circle.
func burnsOn(e AbilityEmitterFile) bool { return e.Beat == BeatLeave && e.When == whenLoop }

// A wave or a hoop never passes the circle it is of: it says how far the
// skill reaches. The ring in the picture is at 6 of its 8 pixels, a pixel
// and a half wide.
func TestNoRingPassesItsCircle(t *testing.T) {
	f := BuiltInOrFail(t)
	const middle, outer = 6.0 / 8, 7.4 / 8
	for _, s := range emberSkills {
		for i, e := range f.Abilities[s.name].Emitters {
			if e.Kind != kindRingWave {
				continue
			}
			most := slices.Max(e.SizeBlocks)
			if most*middle > s.radius*1.01 || most*outer > s.radius*1.25 {
				t.Errorf("%s.emitters[%d]: its ring reaches %.2f, its circle %.2f", s.name, i+1, most*middle, s.radius)
			}
			if e.Flash || math.IsNaN(most) {
				t.Errorf("%s.emitters[%d]: a ring is not the flash", s.name, i+1)
			}
		}
	}
}
