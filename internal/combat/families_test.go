package combat

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

func TestEveryFamilyHasAWeapon(t *testing.T) {
	for f := progress.Family(0); f < progress.Families; f++ {
		w := Of(f)
		if w.Kind != f || w.Family == "" || w.Pick(0) == nil || w.Pick(1) == nil || w.Pick(2) != nil {
			t.Errorf("%s: %+v", f.ID(), w)
		}
	}
	if Of(progress.Families) != SwordAndShield {
		t.Error("a family that is not one has another weapon than the sword")
	}
	bow := Of(progress.Bow)
	if s := bow.Basic.Shot; s == nil || s.Speed != 30 || math.Abs(s.Assist-12*math.Pi/180) > 1e-12 {
		t.Errorf("the arrow: %+v", s)
	}
	// The arrow is drawn (#341): held 0.6 to 0.8 s for a full draw. A tap
	// shoots at 20 to 35% power, and a full draw has a bonus (#366).
	if d := bow.Basic.Draw; d == nil || d.Full < 0.6 || d.Full > 0.8 || d.TapPower < 0.2 || d.TapPower > 0.35 || d.FullBonus <= 1 || bow.Basic.Act != pose.BowShot {
		t.Errorf("the arrow's draw: %+v, clip %v", d, bow.Basic.Act.Name)
	}
	// The Fire Staff (#342): Fire Bolt points the staff; Burning Ground
	// raises it over a cast bar of 0.6 to 0.8 s, and lands at its end.
	staff := Of(progress.FireStaff)
	if staff.Basic.Act != pose.StaffBolt || staff.Basic.Cast {
		t.Errorf("fire bolt plays %s, cast %v", staff.Basic.Act.Name, staff.Basic.Cast)
	}
	if bg := staff.Skills[0]; bg.Act != pose.StaffCast || !bg.Cast || bg.Act.HitTime() < 0.6 || bg.Act.HitTime() > 0.8 {
		t.Errorf("burning ground plays %s, cast %v, lands at %v s", bg.Act.Name, bg.Cast, bg.Act.HitTime())
	}
	if bow.Skills[0].Act != pose.Volley || bow.Skills[0].Draw != nil {
		t.Errorf("rain of arrows plays %s", bow.Skills[0].Act.Name)
	}
	if s := bow.Skills[0].Spot; s == nil || s.Radius < 1.5 || s.Ticks() != 4 {
		t.Errorf("rain of arrows: %+v", s)
	}
	ring := Of(progress.EmberCenser).Skills[0]
	if ring.Spot == nil || ring.Spot.Heal == 0 || ring.Harm != 0 {
		t.Errorf("ring of embers heals and harms nothing: %+v", ring)
	}
	// Ember Wave (#343): a wave of embers that travels 12 to 14 blocks and
	// goes on through every enemy in its path, shorter than the Bow's
	// arrow and the Fire Staff's bolt, swung, with no melee shape.
	wave := Of(progress.EmberCenser).Basic
	if sh := wave.Shot; sh == nil || !sh.Pierce || sh.Range < 12 || sh.Range > 14 || sh.Width < 2 || wave.Harm != 9 {
		t.Errorf("ember wave: %+v, shot %+v", wave, sh)
	} else if sh.Range == bow.Basic.Shot.Range || sh.Range == Of(progress.FireStaff).Basic.Shot.Range {
		t.Errorf("ember wave reaches %v blocks, as far as another starter's shot", sh.Range)
	}
	if wave.Act != pose.CenserSwing || wave.Act.Reach != 0 || ring.Act != pose.Blessing {
		t.Errorf("the censer plays %s and %s", wave.Act.Name, ring.Act.Name)
	}
	if bow.Basic.Shot.Pierce || Of(progress.FireStaff).Basic.Shot.Pierce {
		t.Error("an arrow or a fire bolt goes on through what it hits")
	}
}

func TestBadWeaponsAreRefused(t *testing.T) {
	b, err := data.Weapons.ReadFile(WeaponsFile)
	if err != nil {
		t.Fatal(err)
	}
	good := string(b)
	for name, c := range map[string]struct{ from, to, want string }{
		"slow arrow":   {`"speed_blocks_s": 30, "range_blocks": 24`, `"speed_blocks_s": 0, "range_blocks": 24`, "speed_blocks_s"},
		"thin arrow":   {`"range_blocks": 24, "width_blocks": 1.0`, `"range_blocks": 24, "width_blocks": 0.5`, "rule 4"},
		"small circle": {`"radius_blocks": 2.5, "seconds": 2`, `"radius_blocks": 1, "seconds": 2`, "rule 4"},
		"heal and harm": {`"harm": 0,
        "wait_s": 12`, `"harm": 3,
        "wait_s": 12`, "rule 9"},
		"unknown clip": {`"clip": "censer-swing"`, `"clip": "dance"`, "clip \"dance\""},
		"order":        {`"id": "bow"`, `"id": "sword_shield"`, `want "bow"`},
		"placed basic": {`"shot": {"speed_blocks_s": 30, "range_blocks": 24, "width_blocks": 1.0, "assist_deg": 12},
        "draw": {"full_s": 0.7, "tap_power": 0.25, "tap_speed": 0.7, "full_bonus": 1.25}`, `"spot": {"range_blocks": 16, "radius_blocks": 2.5, "seconds": 2, "every_seconds": 0.5, "heal": 0}`, "not placed"},
		// The Bow's draw (#341).
		"drawn spot":  {`"assist_deg": 12},`, `"assist_deg": 12}, "spot": {"range_blocks": 16, "radius_blocks": 2.5, "seconds": 2, "every_seconds": 0.5, "heal": 0},`, "a shot or a spot"},
		"slow draw":   {`"full_s": 0.7`, `"full_s": 3`, "full_s 3"},
		"weak tap":    {`"tap_power": 0.25`, `"tap_power": 0.1`, "tap_power 0.1"},
		// A full draw's bonus (#366).
		"big bonus":   {`"full_bonus": 1.25`, `"full_bonus": 3`, "full_bonus 3"},
		"less bonus":  {`"full_bonus": 1.25`, `"full_bonus": 0.5`, "full_bonus 0.5"},
		"drawn skill": {`"clip": "volley",`, `"clip": "volley", "draw": {"full_s": 0.7, "tap_power": 0.55, "tap_speed": 0.7},`, "only a shot is drawn"},
		"cast drawn":  {`"clip": "bow-shot",`, `"clip": "bow-shot", "cast": true,`, "a drawn shot is not also cast"},
		"quick cast":  {`"clip": "staff-cast",`, `"clip": "thrust",`, "a cast bar is from 0.3 to 1.5 s"},
		"melee no shape": {`,
        "shot": {"speed_blocks_s": 30, "range_blocks": 12, "width_blocks": 3, "assist_deg": 0, "pierce": true}`, ``, "hits nothing"},
	} {
		bad := strings.Replace(good, c.from, c.to, 1)
		if bad == good {
			t.Fatalf("%s: %q is not in the file", name, c.from)
		}
		if _, err := ReadWeapons("weapons.json", []byte(bad)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}
