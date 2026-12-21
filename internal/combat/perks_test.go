package combat

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

func bonusOf(m map[string]float64) Bonus { return func(s string) float64 { return m[s] } }

func TestPerksChangeACopyOfTheSkill(t *testing.T) {
	f := fluidity.Tuned()
	sword := SwordAndShield
	slam := sword.Blow(1, 0, f)
	got := Perked(sword, slam, 1, 0, bonusOf(map[string]float64{StatSlamHarm: 0.3}), false)
	if want := int(math.Round(float64(slam.Harm) * 1.3)); got.Harm != want || slam.Harm == got.Harm {
		t.Errorf("slam harm %d, want %d (base %d)", got.Harm, want, slam.Harm)
	}
	fin := sword.Blow(0, StepFinisher, f)
	if got := Perked(sword, fin, 0, StepFinisher, bonusOf(map[string]float64{StatFinisherHarm: 0.15}), false); got.Harm <= fin.Harm {
		t.Errorf("finisher harm %d, base %d", got.Harm, fin.Harm)
	}
	if got := Perked(sword, sword.Blow(0, 0, f), 0, 0, bonusOf(map[string]float64{StatFinisherHarm: 0.15}), false); got.Harm != sword.Blow(0, 0, f).Harm {
		t.Error("Big Finish changed the first swing")
	}

	bow := Of(progress.Bow)
	arrow := Perked(bow, &bow.Basic, 0, 0, bonusOf(map[string]float64{StatArrowSpeed: 0.15, StatFarHarm: 0.3}), false)
	if arrow.Shot == bow.Basic.Shot || math.Abs(arrow.Shot.Speed-bow.Basic.Shot.Speed*1.15) > 1e-9 || arrow.Shot.Far != 0.3 || bow.Basic.Shot.Far != 0 {
		t.Errorf("arrow %+v, base %+v", *arrow.Shot, *bow.Basic.Shot)
	}
	rain := Perked(bow, &bow.Skills[0], 1, 0, bonusOf(map[string]float64{StatRainSize: 0.3}), false)
	if math.Abs(rain.Spot.Radius-bow.Skills[0].Spot.Radius*1.3) > 1e-9 || rain.Spot == bow.Skills[0].Spot {
		t.Errorf("rain radius %v", rain.Spot.Radius)
	}

	staff := Of(progress.FireStaff)
	bolt := Perked(staff, &staff.Basic, 0, 0, bonusOf(map[string]float64{StatBoltBurn: 0.1}), false)
	if bolt.Shot.Burn == staff.Basic.Shot.Burn || bolt.Shot.Burn.Ticks <= staff.Basic.Shot.Burn.Ticks {
		t.Errorf("Sizzle: %d ticks, base %d", bolt.Shot.Burn.Ticks, staff.Basic.Shot.Burn.Ticks)
	}
	ground := Perked(staff, &staff.Skills[0], 1, 0, bonusOf(map[string]float64{StatBurningTime: 0.3, StatBurningSize: 0.15}), false)
	if ground.Spot.Seconds <= staff.Skills[0].Spot.Seconds || ground.Spot.Radius <= staff.Skills[0].Spot.Radius {
		t.Errorf("burning ground %+v", *ground.Spot)
	}

	censer := Of(progress.EmberCenser)
	ring := Perked(censer, &censer.Skills[0], 1, 0, bonusOf(map[string]float64{StatRingHeal: 0.3}), false)
	if want := int(math.Round(float64(censer.Skills[0].Spot.Heal) * 1.3)); ring.Spot.Heal != want {
		t.Errorf("ring heal %d, want %d", ring.Spot.Heal, want)
	}
	if got := Perked(censer, &censer.Basic, 0, 0, bonusOf(map[string]float64{StatSlamHarm: 1}), false); got.Harm != censer.Basic.Harm {
		t.Error("another weapon's perk changed the Ember Wave")
	}
}

func TestWaitAndStepShares(t *testing.T) {
	b := bonusOf(map[string]float64{StatSlamWait: -0.3, StatRainWait: -0.15, StatRingWait: -0.15, StatSwingStep: 0.15})
	for _, c := range []struct {
		f    progress.Family
		n    int
		want float64
	}{{progress.SwordShield, 1, 0.7}, {progress.Bow, 1, 0.85}, {progress.FireStaff, 1, 1}, {progress.EmberCenser, 1, 0.85}, {progress.Bow, 0, 1}} {
		if got := WaitShare(c.f, c.n, b); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%v skill %d waits %v, want %v", c.f, c.n, got, c.want)
		}
	}
	if StepShare(progress.SwordShield, b) != 1.15 || StepShare(progress.Bow, b) != 1 {
		t.Error("Long Step")
	}
	var fi Fighter
	fi.Hold(SwordAndShield)
	fi.SetWaitShares(func(n int) float64 { return WaitShare(progress.SwordShield, n, b) })
	if s, _ := fi.UseSkill(1, true); s == nil {
		t.Fatal("no slam")
	}
	if left, _ := fi.Waiting(1); math.Abs(left-SwordAndShield.Skills[0].Wait*0.7) > 1e-9 {
		t.Errorf("the slam waits %v", left)
	}
}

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

func TestEveryPerkStatIsApplied(t *testing.T) {
	for f := progress.Family(0); f < progress.Families; f++ {
		if len(Stats[f]) != 4 {
			t.Errorf("%v has %d stats", f, len(Stats[f]))
		}
	}
}

// Levels (#367 part 1) make a copy's hits, a shot's burn and a spot's harm
// more by the harm factor, and its heals and wards more by the heal factor
// (#371, S3), and leave the original as it is.
func TestLevelledMakesEveryHarmMore(t *testing.T) {
	bolt := &Of(progress.FireStaff).Basic
	got := Levelled(bolt, 1.5, 1.2)
	if got.Harm != int(math.Round(float64(bolt.Harm)*1.5)) || got.Shot.Burn.Harm != bolt.Shot.Burn.Harm*3/2 {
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
