package combat

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

func TestEveryFamilyHasAWeapon(t *testing.T) {
	for _, f := range progress.AllBuilt() {
		w := Of(f)
		if w.Kind != f || w.Family == "" || w.Pick(0) == nil || w.Pick(1) == nil || w.Pick(len(w.Skills)+1) != nil {
			t.Errorf("%s: %+v", f.ID(), w)
		}
		// The signature skill is first, at level 1 (#371).
		if s := w.Skills[0]; s.Level != 1 || s.ID == "" {
			t.Errorf("%s: the signature skill is %q at level %d", f.ID(), s.ID, s.Level)
		}
	}
	// The Sword & Shield's skills are read from the file (#371), and it
	// keeps its basic attack, combo and finisher from code.
	ss := Of(progress.SwordShield)
	if slam := ss.Skills[0]; slam.ID != "shield_slam" || slam.Act != pose.Slam || slam.Harm != 25 || slam.Wait != 6 || ss.Back.Act == nil || ss.Finisher == "" || ss.Length != 1.5 || ss.Name != "Sword & Shield" {
		t.Errorf("the sword and shield: %+v", ss)
	}
	if Of(progress.Types) != SwordAndShield {
		t.Error("a family that is not one has another weapon than the sword")
	}
	bow := Of(progress.Bow)
	if s := bow.Basic.Shot; s == nil || s.Speed != 30 || s.Width != 1.25 || math.Abs(s.Assist-6*math.Pi/180) > 1e-12 {
		t.Errorf("the arrow: %+v", s)
	}
	// The arrow is drawn (#341): held 0.6 to 0.8 s for a full draw. A tap
	// shoots at 20 to 35% power, and a full draw has a bonus (#366).
	if d := bow.Basic.Draw; d == nil || d.Full < 0.6 || d.Full > 0.8 || d.TapPower < 0.2 || d.TapPower > 0.35 || d.FullBonus <= 1 || bow.Basic.Act != pose.BowShot {
		t.Errorf("the arrow's draw: %+v, clip %v", d, bow.Basic.Act.Name)
	}
	// Volley (#606): the Bow's signature, open from level 1, after the skills
	// that were there before it.
	if v := bow.Pick(bow.Signature); bow.Signature != 6 || v.ID != "volley" || v.Level != 1 || v.Wait != 6 || v.Act != pose.BowVolley || v.Act.HitTime() != 0.22 {
		t.Errorf("volley, at %d: %+v", bow.Signature, v)
	} else if sh := v.Shot; sh == nil || sh.Count != 3 || math.Abs(sh.Spread-15*math.Pi/180) > 1e-12 || math.Abs(sh.Assist-6*math.Pi/180) > 1e-12 || sh.Range != 16 || sh.Width != 1.25 {
		t.Errorf("volley's shot: %+v", sh)
	}
	// The Fire Staff (#342): Lantern Bolt points the staff; Burning Ground
	// raises it over a cast bar of 0.6 to 0.8 s, and lands at its end.
	staff := Of(progress.FireStaff)
	if staff.Basic.Act != pose.StaffBolt || staff.Basic.Cast {
		t.Errorf("lantern bolt plays %s, cast %v", staff.Basic.Act.Name, staff.Basic.Cast)
	}
	if s := staff.Basic.Shot; staff.Basic.Act.HitTime() != 0.18 || math.Abs(staff.Basic.Act.Length()-0.52) > 1e-9 || s.Range != 22 || s.Width != 1.5 || math.Abs(s.Assist-6*math.Pi/180) > 1e-12 {
		t.Errorf("the lantern bolt: %+v", s)
	}
	// Arcane Nova (#606): the Fire Staff's signature, after the skills that
	// were there before it.
	if v := staff.Pick(staff.Signature); staff.Signature != 6 || v.ID != "arcane_nova" || v.Level != 1 || !v.Self || v.Around != 4.5 || v.Knock != 3 || v.Harm != 12 || v.Wait != 8 || v.Act != pose.StaffNova || v.Act.HitTime() != 0.3 {
		t.Errorf("arcane nova, at %d: %+v", staff.Signature, v)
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
	// Hearth-Mend (#606): an orb, out at 200 ms and ready again at 690, that
	// looks for a hurt friend within 16 blocks and harms less than a swing.
	censer := Of(progress.EmberCenser)
	orb := censer.Basic
	mend, ok := Own[HearthMend](&orb)
	if sh := orb.Shot; !ok || sh == nil || !sh.Pierce || sh.Range != 16 || sh.Width != 1.5 || orb.Harm >= Of(progress.SwordShield).Basic.Harm || mend.Heal != 12 {
		t.Errorf("hearth-mend: %+v, shot %+v, mends %+v", orb, sh, mend)
	}
	if orb.Act != pose.CenserMend || orb.Act.Reach != 0 || ring.Act != pose.Blessing || orb.Act.Hit != 0.2 || math.Abs(orb.Act.Length()-0.69) > 1e-9 {
		t.Errorf("the censer plays %s and %s", orb.Act.Name, ring.Act.Name)
	}
	// Sanctuary Pulse, on key 1: it harms nothing.
	pulse := censer.Pick(censer.Signature)
	if h, ok := Own[SanctuaryPulse](pulse); !ok || pulse.Around != 6 || pulse.Wait != 12 || pulse.Harm != 0 || h.Heal != 20 || h.Down != 0.5 ||
		pulse.Act.Hit != 0.25 || math.Abs(pulse.Act.Length()-0.9) > 1e-9 {
		t.Errorf("sanctuary pulse: %+v, %+v", pulse, h)
	}
	if bow.Basic.Shot.Pierce || Of(progress.FireStaff).Basic.Shot.Pierce {
		t.Error("an arrow or a fire bolt goes on through what it hits")
	}
	// Piercing Arrow (#371): the Bow's level-6 skill, a cast shot of 32
	// blocks that flies through every enemy in a line.
	pa := bow.Pick(4) // after Leap Back (S4) and Triple Shot
	if pa == nil || pa.ID != "piercing_arrow" || pa.Level != 6 || !pa.Cast || pa.Act != pose.BowPierce || pa.Harm != 28 || pa.Wait != 10 {
		t.Fatalf("piercing arrow: %+v", pa)
	}
	if sh := pa.Shot; sh == nil || !sh.Pierce || sh.Range != 32 || sh.Speed != 30 || sh.Width != 1 || math.Abs(sh.Assist-12*math.Pi/180) > 1e-12 {
		t.Errorf("piercing arrow's shot: %+v", sh)
	}
}

// Every skill after the signature is at one of progress.json's skill
// levels (#371).
func TestSkillsAreAtTheSkillLevels(t *testing.T) {
	weapons := map[progress.Type]*Weapon{}
	for _, f := range progress.AllBuilt() {
		weapons[f] = Of(f)
	}
	tu := progress.Built()
	if err := CheckLevels(weapons, tu); err != nil {
		t.Fatal(err)
	}
	moved := *tu
	moved.SkillLevels = [4]int{2, 4, 5, 8} // not a tuning progress.Read takes: CheckLevels does not ask
	if err := CheckLevels(weapons, &moved); err == nil || !strings.Contains(err.Error(), "spin_slash: level 6") {
		t.Errorf("a skill at a level that brings none: %v", err)
	}
}

func TestBadWeaponsAreRefused(t *testing.T) {
	good := map[string]string{}
	for f := range progress.Type(progress.Basics) {
		b, err := data.Weapons.ReadFile(WeaponFile(f))
		if err != nil {
			t.Fatal(err)
		}
		good[WeaponFile(f)] = string(b)
	}
	for name, c := range map[string]struct{ from, to, want string }{
		"slow arrow":   {`"speed_blocks_s": 30, "range_blocks": 24`, `"speed_blocks_s": 0, "range_blocks": 24`, "speed_blocks_s"},
		"thin arrow":   {`"range_blocks": 24, "width_blocks": 1.25`, `"range_blocks": 24, "width_blocks": 0.5`, "rule 4"},
		"small circle": {`"radius_blocks": 2.5, "seconds": 2`, `"radius_blocks": 1, "seconds": 2`, "rule 4"},
		"heal and harm": {`"clip": "blessing",
      "harm": 0`, `"clip": "blessing",
      "harm": 3`, "rule 9"},
		"unknown clip":   {`"clip": "censer-mend"`, `"clip": "dance"`, "clip \"dance\""},
		"another's file": {`"id": "bow"`, `"id": "fire_staff"`, `want "bow"`},
		"no such weapon": {`"id": "bow"`, `"id": "spoon"`, "is not a weapon type"},
		"placed basic": {`"shot": {"speed_blocks_s": 30, "range_blocks": 24, "width_blocks": 1.25, "assist_deg": 6},
      "draw": {"starts_s": 0.2, "full_s": 0.8, "tap_power": 0.25, "tap_speed": 0.95, "full_bonus": 1.25, "full_through": 2, "through_share": 0.2}`, `"spot": {"range_blocks": 16, "radius_blocks": 2.5, "seconds": 2, "every_seconds": 0.5, "heal": 0}`, "not placed"},
		// The Bow's draw (#341).
		"drawn spot": {`"assist_deg": 6},`, `"assist_deg": 6}, "spot": {"range_blocks": 16, "radius_blocks": 2.5, "seconds": 2, "every_seconds": 0.5, "heal": 0},`, "a shot or a spot"},
		"slow draw":  {`"full_s": 0.8`, `"full_s": 3`, "full_s 3"},
		"weak tap":   {`"tap_power": 0.25`, `"tap_power": 0.1`, "tap_power 0.1"},
		"late start": {`"starts_s": 0.2`, `"starts_s": 0.75`, "starts_s 0.75"},
		"endless":    {`"full_through": 2`, `"full_through": 9`, "full_through 9"},
		"no share":   {`, "through_share": 0.2`, ``, "through_share 0"},
		// The signature (#606).
		"late signature":  {`"id": "volley",`, `"id": "volley", "level": 2,`, "leave level out"},
		"drawn signature": {`"id": "volley",`, `"id": "volley", "draw": {"full_s": 0.7, "tap_power": 0.5, "tap_speed": 0.7},`, "only a basic attack is drawn"},
		"signature twice": {`"id": "volley",`, `"id": "leap_back",`, "used twice"},
		// A full draw's bonus (#366).
		"big bonus":   {`"full_bonus": 1.25`, `"full_bonus": 3`, "full_bonus 3"},
		"less bonus":  {`"full_bonus": 1.25`, `"full_bonus": 0.5`, "full_bonus 0.5"},
		"drawn skill": {`"clip": "volley",`, `"clip": "volley", "draw": {"full_s": 0.7, "tap_power": 0.55, "tap_speed": 0.7},`, "only a shot is drawn"},
		"cast drawn":  {`"clip": "bow-shot",`, `"clip": "bow-shot", "cast": true,`, "a drawn shot is not also cast"},
		"quick cast":  {`"clip": "staff-cast",`, `"clip": "thrust",`, "a cast bar is from 0.3 to 1.5 s"},
		// Version 2 (#371).
		"skill level order": {`"level": 6`, `"level": 1`, "level 1 is not from 2"},
		"skill level back": {`"id": "piercing_arrow",
      "level": 6`, `"id": "piercing_arrow",
      "level": 11`, "level 11 is not from 2 to 10"},
		"signature level": {`"id": "rain_of_arrows",
      "level": 1`, `"id": "rain_of_arrows",
      "level": 2`, "the first skill is the signature, at level 1"},
		"skill id twice": {`"id": "piercing_arrow"`, `"id": "rain_of_arrows"`, "used twice"},
		"skill id form":  {`"id": "piercing_arrow"`, `"id": "Piercing-Arrow"`, "is not 3 to 32"},
		"skill no id":    {`"id": "piercing_arrow",`, ``, "id \"\" is not 3 to 32"},
		"sword basic":    {`"length_blocks": 1.5,`, `"length_blocks": 1.5, "basic": {"name": "Swing", "note": "Swing!", "clip": "slash", "harm": 10, "wait_s": 0},`, "basic attack is in code"},
		"no basic": {`"basic": {
      "name": "Quick Shot",`, `"other": {
      "name": "Quick Shot",`, "unknown field"},
		"basic with id": {`"name": "Lantern Bolt",`, `"name": "Lantern Bolt", "id": "fire_bolt",`, "no id and no level"},
		"no skills": {`"skills": [
      {
        "id": "shield_slam",`, `"skills": [], "x": [
      {
        "id": "shield_slam",`, "unknown field"},
		"old skill field": {`"skills": [{
      "id": "burning_ground",`, `"skill": [{
      "id": "burning_ground",`, "unknown field"},
		"unknown skill field": {`"id": "burning_ground",`, `"id": "burning_ground", "bogus": 1,`, "unknown field"},
		// The shapes of S2 (#371).
		"self shot": {`"name": "Triple Shot",`, `"name": "Triple Shot", "self": true,`, "a self skill is not aimed"},
		"around unaimed": {`"self": true,
        "around"`, `"around"`, "give it \"self\": true"},
		"small around":    {`"around": {"radius_blocks": 4.5}`, `"around": {"radius_blocks": 1}`, "rule 4"},
		"around and spot": {`"around": {"radius_blocks": 3.5},`, `"around": {"radius_blocks": 3.5}, "spot": {"at_self": true, "radius_blocks": 2, "seconds": 3, "every_seconds": 0.5, "heal": 0},`, "around, a shot or a spot"},
		"burn no around":  {`"name": "Meteor",`, `"name": "Meteor", "burn": {"harm": 2, "ticks": 3, "every_seconds": 0.5},`, "a skill's own burn is for an around hit"},
		"self cast":       {`"name": "Warm Glow",`, `"name": "Warm Glow", "cast": true,`, "self skill is used at once"},
		"self no shape": {`"clip": "spin",
        "self": true,
        "around": {"radius_blocks": 4.5},`, `"clip": "slash",
        "self": true,`, "a self skill needs around, a spot at_self, a guard or a move"},
		"spin no shape": {`"clip": "spin",
        "self": true,
        "around": {"radius_blocks": 4.5},`, `"clip": "spin",
        "self": true,`, `clip "spin" hits nothing`},
		"at_self range": {`"at_self": true,`, `"at_self": true, "range_blocks": 4,`, "no range_blocks"},
		"at_self unself": {`"self": true,
      "harm": 0,`, `"harm": 0,`, "a spot at_self is a self skill"},
		"strip radius":   {`"strip": {"length_blocks": 10, "width_blocks": 2},`, `"strip": {"length_blocks": 10, "width_blocks": 2}, "radius_blocks": 2,`, "not radius_blocks"},
		"long strip":     {`"length_blocks": 10`, `"length_blocks": 20`, "length_blocks 20"},
		"thin strip":     {`"width_blocks": 2}`, `"width_blocks": 0.5}`, "rule 4"},
		"strip range":    {`"strip": {"length_blocks": 10, "width_blocks": 2},`, `"strip": {"length_blocks": 10, "width_blocks": 2}, "range_blocks": 10,`, "no range_blocks"},
		"healing meteor": {`"first_harm": 35, "seconds": 3, "every_seconds": 0.5, "heal": 0}`, `"first_harm": 35, "seconds": 3, "every_seconds": 0.5, "heal": 3}`, "rule 9"},
		"huge meteor":    {`"first_harm": 35`, `"first_harm": 4000`, "first_harm 4000"},
		"zero meteor":    {`"first_harm": 35`, `"first_harm": 0`, "first_harm 0"},
		"six arrows":     {`"count": 3`, `"count": 6`, "count 6"},
		"zero arrows":    {`"count": 3`, `"count": 0`, "count 0"},
		"no spread":      {`"count": 3, "spread_deg": 12`, `"count": 3`, "spread_deg 0"},
		"spread alone":   {`"count": 3, "spread_deg": 12`, `"spread_deg": 12`, "for a count of 2 or more"},
		// The states of S3 (#371).
		"guard unself": {`"self": true,
        "guard"`, `"guard"`, "a raised shield is a self skill"},
		"guard harm": {`"guard": {"seconds": 2.5, "share": 0.3, "arc_deg": 120},
        "harm": 0,`, `"guard": {"seconds": 2.5, "share": 0.3, "arc_deg": 120},
        "harm": 4,`, "harm 0"},
		"long guard":    {`"seconds": 2.5, "share": 0.3`, `"seconds": 6, "share": 0.3`, "seconds 6 is not from 0.5 to 5"},
		"whole guard":   {`"share": 0.3`, `"share": 1`, "share 1 is not from 0 to 0.9"},
		"narrow guard":  {`"arc_deg": 120`, `"arc_deg": 30`, "arc_deg 30"},
		"guard around":  {`"guard": {"seconds": 2.5, "share": 0.3, "arc_deg": 120},`, `"guard": {"seconds": 2.5, "share": 0.3, "arc_deg": 120}, "around": {"radius_blocks": 3},`, "no around, shot or spot"},
		"long taunt":    {`"taunt_s": 4`, `"taunt_s": 12`, "taunt_s 12"},
		"zero taunt":    {`"taunt_s": 4`, `"taunt_s": 0`, "taunt_s 0"},
		"taunt shot":    {`"name": "Snare Arrow",`, `"name": "Snare Arrow", "taunt_s": 2,`, "taunt_s is for an around hit"},
		"far knock":     {`"knock_blocks": 2`, `"knock_blocks": 5`, "knock_blocks 5"},
		"zero knock":    {`"knock_blocks": 2`, `"knock_blocks": 0`, "knock_blocks 0"},
		"knock heal":    {`"name": "Ember Shield",`, `"name": "Ember Shield", "knock_blocks": 2,`, "not a guard"},
		"knock guard":   {`"name": "Raise Shield",`, `"name": "Raise Shield", "knock_blocks": 2,`, "not a guard"},
		"long pin":      {`"pin_s": 2.5`, `"pin_s": 5`, "pin_s 5"},
		"zero pin":      {`"pin_s": 2.5`, `"pin_s": 0`, "pin_s 0"},
		"slow spot":     {`"slow": 0.5`, `"slow": 0.1`, "slow 0.1"},
		"zero slow":     {`"slow": 0.5`, `"slow": 0`, "slow 0"},
		"slow and heal": {`"heal": 0, "slow": 0.5`, `"heal": 2, "slow": 0.5`, "rule 9"},
		"big ward":      {`"absorb": 25`, `"absorb": 250`, "absorb 250"},
		"long ward":     {`"absorb": 25, "seconds": 6`, `"absorb": 25, "seconds": 20`, "seconds 20 is not from 1 to 15"},
		"ward and harm": {`"name": "Ember Shield",
      "note": "Wrap your friends in a shield of embers!",
      "clip": "censer-spin",
      "harm": 0,`, `"name": "Ember Shield",
      "note": "Wrap your friends in a shield of embers!",
      "clip": "censer-spin",
      "harm": 3,`, "rule 9"},
		// The moves, bursts and revives of S4 (#371).
		"short move":  {`"move": {"blocks": 8, "seconds": 0.4}`, `"move": {"blocks": 1, "seconds": 0.4}`, "blocks 1 is not from 2 to 16"},
		"slow move":   {`"move": {"blocks": 8, "seconds": 0.4}`, `"move": {"blocks": 8, "seconds": 1}`, "seconds 1 is not from 0.2 to 0.6"},
		"self charge": {`"name": "Shield Charge",`, `"name": "Shield Charge", "self": true,`, "a dash forward that harms is aimed"},
		"harmful leap": {`"move": {"blocks": 6, "seconds": 0.35, "back": true},
      "harm": 0,`, `"move": {"blocks": 6, "seconds": 0.35, "back": true},
      "harm": 4,`, "a dash back is a self skill that harms nothing"},
		"cast move":    {`"name": "Shield Charge",`, `"name": "Shield Charge", "cast": true,`, "no shot, spot, around, guard or cast"},
		"big burst":    {`"burst": {"radius_blocks": 3}`, `"burst": {"radius_blocks": 8}`, "radius_blocks 8 is not from 1.5 to 6"},
		"pierce burst": {`"burst": {"radius_blocks": 3}`, `"burst": {"radius_blocks": 3}, "pierce": true`, "no pierce"},
		"revive harm": {`"name": "Rekindle",
      "note": "Heal everyone in the circle, and help fallen friends up!",
      "clip": "censer-set",
      "cast": true,
      "harm": 0,`, `"name": "Rekindle",
      "note": "Heal everyone in the circle, and help fallen friends up!",
      "clip": "censer-set",
      "cast": true,
      "harm": 5,`, "rule 9"},
		"melee no shape": {`"shot": {"speed_blocks_s": 30, "range_blocks": 22, "width_blocks": 1.5, "assist_deg": 6, "burn": {"harm": 1, "ticks": 2, "every_seconds": 0.5}}`, `"self": false`, "hits nothing"},
	} {
		changed := false
		for _, file := range slices.Sorted(maps.Keys(good)) {
			was := good[file]
			bad := strings.Replace(was, c.from, c.to, 1)
			if changed = bad != was; !changed {
				continue
			}
			if _, err := ReadWeapon(file, []byte(bad)); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s: %v, want %q", name, err, c.want)
			}
			break
		}
		if !changed {
			t.Fatalf("%s: %q is in no file", name, c.from)
		}
	}
}

// A weapon's file changed as a document: a bow with no basic attack, a
// weapon with no skills or too many (#371).
func TestBadWeaponShapesAreRefused(t *testing.T) {
	for name, c := range map[string]struct {
		edit func(bow map[string]any)
		want string
	}{
		"no basic":  {func(bow map[string]any) { delete(bow, "basic") }, "weapon: needs a basic"},
		"no skills": {func(bow map[string]any) { bow["skills"] = []any{} }, "weapon.skills: has 0, want 1 to 5"},
		"six skills": {func(bow map[string]any) {
			skills := bow["skills"].([]any)
			for l := 2; len(skills) < 6; l++ {
				s := maps.Clone(skills[1].(map[string]any))
				s["id"], s["level"] = fmt.Sprintf("extra_%c", 'a'+l), l
				skills = append(skills, s)
			}
			bow["skills"] = skills
		}, "has 6, want 1 to 5"},
	} {
		if _, err := changedWeapon(t, progress.Bow, c.edit); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

// changedWeapon reads a weapon's own file with a change made to it.
func changedWeapon(t *testing.T, f progress.Type, edit func(weapon map[string]any)) (*Weapon, error) {
	t.Helper()
	b, err := data.Weapons.ReadFile(WeaponFile(f))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	edit(doc["weapon"].(map[string]any))
	if b, err = json.Marshal(doc); err != nil {
		t.Fatal(err)
	}
	return ReadWeapon(WeaponFile(f), b)
}

// Each weapon of a folder is a file of its own: one that is wrong is named
// and leaves the others, and no two weapons have a skill of the same id.
func TestAFolderOfWeapons(t *testing.T) {
	bow, err := data.Weapons.ReadFile(WeaponFile(progress.Bow))
	if err != nil {
		t.Fatal(err)
	}
	got, errs := ReadWeapons(fstest.MapFS{"weapons/bow.json": {Data: bow}, "weapons/spear.json": {Data: bow}, "weapons/sling.json": {Data: []byte("{}")}})
	if len(got) != 1 || got[progress.Bow] == nil || len(errs) != 2 ||
		!strings.HasPrefix(errs[0].Error(), "weapons/sling.json: no $schema_version") || !strings.HasPrefix(errs[1].Error(), `weapons/spear.json: weapon: id "bow"`) {
		t.Errorf("read %v, errors %q", got, errs)
	}
	w := *Of(progress.Bow)
	w.Kind = progress.Spear
	if err := CheckIDs(map[progress.Type]*Weapon{progress.Bow: Of(progress.Bow), progress.Spear: &w}); err == nil || !strings.Contains(err.Error(), "rain_of_arrows") {
		t.Errorf("two weapons with one skill: %v", err)
	}
	w = *Of(progress.Bow)
	w.Twists = slices.Clone(w.Twists)
	pair := w.Twists[0]
	pair[0].ID = w.Skills[0].ID
	w.Twists[0] = pair
	if err := CheckIDs(map[progress.Type]*Weapon{progress.Bow: &w}); err == nil || !strings.Contains(err.Error(), w.Skills[0].ID) {
		t.Errorf("a skill and a Twist with one id: %v", err)
	}
	for f := range progress.Types {
		if f.Built() != (families[f] != nil) {
			t.Errorf("%s: built %v, and read %v", f.ID(), f.Built(), families[f] != nil)
		}
	}
}
