package combat

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

func TestWeaponDamageStrengthensTheNewHarm(t *testing.T) {
	base := Skill{Harm: 8, Burn: &Burn{Harm: 2, Ticks: 3, Every: 0.5}, Spot: &Spot{FirstHarm: 40}}
	got := Stronger(&base, 50)
	if got.Harm != 12 || got.Burn.Harm != 3 || got.Spot.FirstHarm != 60 {
		t.Fatalf("stronger hit %d, burn %d and first harm %d, want 12, 3 and 60", got.Harm, got.Burn.Harm, got.Spot.FirstHarm)
	}
	if got.Burn == base.Burn || got.Spot == base.Spot || base.Burn.Harm != 2 || base.Spot.FirstHarm != 40 {
		t.Errorf("Stronger changed the base damage: base burn/spot %+v/%+v, stronger %+v/%+v", base.Burn, base.Spot, got.Burn, got.Spot)
	}
}

// Levels (#367 part 1) make a copy's hits, a shot's burn and a spot's harm
// more by the harm factor, and its heals and wards more by the heal factor
// (#371, S3), and leave the original as it is.
func TestLevelledMakesEveryHarmMore(t *testing.T) {
	bolt := &Of(progress.FireStaff).Basic
	got := Levelled(bolt, 1.5, 1.2)
	if got.Harm != int(math.Round(float64(bolt.Harm)*1.5)) || got.Shot.Burn.Harm != int(math.Round(float64(bolt.Shot.Burn.Harm)*1.5)) {
		t.Errorf("bolt %d burn %d, from %d and %d", got.Harm, got.Shot.Burn.Harm, bolt.Harm, bolt.Shot.Burn.Harm)
	}
	if got.Shot == bolt.Shot || got.Shot.Burn == bolt.Shot.Burn || bolt.Harm != Of(progress.FireStaff).Basic.Harm {
		t.Error("the skill itself was changed")
	}
	ground := &Of(progress.FireStaff).Skills[0]
	if got := Levelled(ground, 1.5, 1.2); got.Harm != int(math.Round(float64(ground.Harm)*1.5)) {
		t.Errorf("Burning Ground %d, from %d", got.Harm, ground.Harm)
	}
	// S2's own burn and first harm (#371): Fire Ring and Meteor.
	base := Skill{Harm: 8, Burn: &Burn{Harm: 2, Ticks: 3, Every: 0.5}, Spot: &Spot{FirstHarm: 40}}
	if got := Levelled(&base, 1.5, 1.2); got.Burn.Harm != 3 || got.Spot.FirstHarm != 60 || base.Burn.Harm != 2 || base.Spot.FirstHarm != 40 {
		t.Errorf("burn %d first harm %d, base %d and %d", got.Burn.Harm, got.Spot.FirstHarm, base.Burn.Harm, base.Spot.FirstHarm)
	}
	tiny := &Skill{Harm: 1}
	if got := Levelled(tiny, 1.2, 1.2); got.Harm != 1 {
		t.Errorf("a harm of 1 became %d", got.Harm)
	}
	if Levelled(bolt, 1, 1) != bolt {
		t.Error("x1 made a copy")
	}
}

// The weapon level scales heals and wards (#371, S3; the decision on
// #367): Ring of Embers, Warm Glow and Ember Shield give more by the heal
// factor, never by the harm factor, and the file's skills stay as they
// are.
func TestLevelledMakesHealsAndWardsMore(t *testing.T) {
	censer := Of(progress.EmberCenser)
	ring, glow := &censer.Skills[0], &censer.Skills[1]
	for _, s := range []*Skill{ring, glow} {
		got := Levelled(s, 1.5, 1.54)
		if want := int(math.Round(float64(s.Spot.Heal) * 1.54)); got.Spot.Heal != want || got.Harm != 0 {
			t.Errorf("%s heals %d harms %d, want %d and 0", s.Name, got.Spot.Heal, got.Harm, want)
		}
		if got.Spot == s.Spot {
			t.Errorf("%s: the file's spot was changed", s.Name)
		}
	}
	if ring.Spot.Heal != 4 || glow.Spot.Heal != 5 {
		t.Errorf("the file's heals are %d and %d", ring.Spot.Heal, glow.Spot.Heal)
	}
	if got := Levelled(ring, 2, 1); got.Spot.Heal != ring.Spot.Heal {
		t.Errorf("the harm factor healed %d, want %d", got.Spot.Heal, ring.Spot.Heal)
	}
	shield := censer.Pick(3)
	if shield == nil || shield.ID != "ember_shield" || shield.Spot.Ward == nil {
		t.Fatalf("the censer's third skill is %+v", shield)
	}
	got := Levelled(shield, 1.5, 1.54)
	if got.Spot.Ward.Absorb != 39 || shield.Spot.Ward.Absorb != 25 || got.Spot.Ward == shield.Spot.Ward {
		t.Errorf("the ward takes %d (file %d), want 39 and 25, on a copy", got.Spot.Ward.Absorb, shield.Spot.Ward.Absorb)
	}
}
