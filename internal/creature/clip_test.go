package creature

import (
	"bytes"
	"encoding/json"
	"flag"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

var update = flag.Bool("update", false, "write the built-in creatures' clips again, the way the playground writes them")

const deg = math.Pi / 180

// sampled gives a kind's pose t seconds into its attack: how each bone is
// turned and the root's height above the ground.
func sampled(k *Kind, t float64) (rig.Stance, float64) {
	a := Animator{Kind: k}
	a.AttackAt(t, 0)
	return a.Stance(nil)
}

// turnOf gives how far a bone is turned about an axis.
func turnOf(s rig.Stance, bone int, axis rig.Axis) float64 {
	for _, t := range s[bone] {
		if t.Axis == axis {
			return t.Angle
		}
	}
	return 0
}

// Each built-in clip file reads back as the bytes the playground would
// write for it, so a save changes only what was changed. The Bubbling Bog's
// (#567) and the Mossy Meadowlands' (#570) are Design's files, kept byte for byte: they say the same as the
// playground would write, with their fields in another order, and -update
// leaves them alone.
func TestTheClipFilesAreWrittenAsTheyAre(t *testing.T) {
	for _, k := range Kinds {
		for name, c := range k.Clips {
			file := filepath.Join("..", "..", "data", "animation", k.Folder, name+".json")
			b, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			got := k.WriteClip(c)
			designs := slices.Contains([]string{"barf_blob", "bog_goblin_mage", "swamp_bear", "barf_hound",
				"acorn_slinger", "duck_family", "glasswing_moth", "meadow_snake", "mossy_ruin_golem", "vine_lash",
				"goblin_scavenger", "goblin_sapper", "goblin_shaman", "crag_troll", "crystal_troll_boss",
				"lantern_myconid", "hollow_scarecrow", "shrine_wisp", "amber_treant", "elder_owlbear",
				"skeleton_warrior", "skeleton_mage", "keep_phantom", "ashen_dread_knight", "cinder_hatchling", "obsidian_gargoyle"}, k.Folder) ||
				slices.Contains([]string{"sproutling", "brambleback"}, k.Folder) && (name == "attack" || name == "special")
			if *update && !designs {
				if err := os.WriteFile(file, got, 0o644); err != nil {
					t.Fatal(err)
				}
				continue
			}
			if designs {
				var is, want any
				if json.Unmarshal(b, &is) != nil || json.Unmarshal(got, &want) != nil || !reflect.DeepEqual(is, want) {
					t.Errorf("%s says other than what is written for it", file)
				}
			} else if !bytes.Equal(got, b) {
				t.Errorf("%s does not read back as written", file)
			}
			again, err := k.ReadClip(file, got)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(k.WriteClip(again), got) {
				t.Errorf("%s: written and read again, it changes", file)
			}
		}
	}
}

// The attack the server runs is the clip's: its ground, its times and its
// travel come from the clip file, so the server and the game cannot
// disagree.
func TestTheAttacksComeFromTheirClips(t *testing.T) {
	for _, c := range []struct {
		k                               *Kind
		a                               *Attack
		form                            int
		windUp, travel, open, end, size float64
		leap                            bool
		path                            []Step
	}{
		{Cinderhound, EmberLunge, combat.Strip, 0.8, 0.55, 2.2, 2.6, 6, false, []Step{{0.55, 0}, {0.68, 1.6}, {0.8, 4}, {1.0, 4.5}}},
		{Sproutling, SeedlingHop, combat.Circle, 1.0, 0.6, 2.3, 2.7, 1.5, true, []Step{{0.6, 0}, {0.7, 0.45}, {0.85, 1.7}, {1.0, 3}}},
	} {
		a := c.a
		if c.k.Attack != a || c.k.AttackClip == nil {
			t.Fatalf("%s does not play %s", c.k.Name, a.Name)
		}
		size := a.Length
		if a.Form == combat.Circle {
			size = a.Radius
		}
		if a.Form != c.form || a.WindUp != c.windUp || a.Travel != c.travel || a.OpenEnd != c.open || a.RecoverEnd != c.end || size != c.size || a.Leap != c.leap {
			t.Errorf("%s: %+v", a.Name, a)
		}
		if len(a.Path) != len(c.path) {
			t.Fatalf("%s: path %v", a.Name, a.Path)
		}
		for i := range c.path {
			if a.Path[i] != c.path[i] {
				t.Errorf("%s: path %v, want %v", a.Name, a.Path, c.path)
			}
		}
		// The timeline the playground shows hits at the same moment.
		if c.k.Act.HitTime() != a.WindUp || c.k.Act.Length() != a.RecoverEnd {
			t.Errorf("%s: the timeline hits at %v and ends at %v", a.Name, c.k.Act.HitTime(), c.k.Act.Length())
		}
	}
	// A clip that changes changes the attack.
	k := *Cinderhound
	file := strings.Replace(string(k.WriteClip(k.AttackClip)), `"windup_ms": 800`, `"windup_ms": 900`, 1)
	file = strings.Replace(file, `"hit_ms": 800`, `"hit_ms": 900`, 1)
	file = strings.Replace(file, `"strike_ms": 1400`, `"strike_ms": 1300`, 1)
	file = strings.Replace(file, "\"ms\": 800,", "\"ms\": 900,", 1)
	c, err := k.ReadClip("lunge.json", []byte(file))
	if err != nil {
		t.Fatal(err)
	}
	a := &Attack{Name: "test", Range: 1, Harm: 1}
	if err := a.fromClip(&k, c); err != nil {
		t.Fatal(err)
	}
	if a.WindUp != 0.9 || a.OpenEnd != 2.2 || a.Path[2] != (Step{0.9, 4}) {
		t.Errorf("a slower lunge: %+v", a)
	}
}

// A clip may hit after its wind-up's pose ends (#567): the attack hits,
// and the ground is full, at the clip's hit_ms.
func TestAnAttackHitsAtItsClipsHit(t *testing.T) {
	c := Named("bog_goblin_mage").AttackClip
	if c.WindUp != 0.65 || c.Hit != 0.76 {
		t.Fatalf("the Staff Bolt's clip winds up for %v and hits at %v", c.WindUp, c.Hit)
	}
	if StaffBolt.WindUp != 0.76 || StaffBolt.OpenEnd != 1.15 || StaffBolt.RecoverEnd != 1.65 {
		t.Errorf("the Staff Bolt hits at %v, open to %v, over at %v", StaffBolt.WindUp, StaffBolt.OpenEnd, StaffBolt.RecoverEnd)
	}
	if bolt := c.Marks[len(c.Marks)-1]; bolt.At != StaffBolt.WindUp {
		t.Errorf("the bolt leaves the staff at %v, and the hit is at %v", bolt.At, StaffBolt.WindUp)
	}
	// So do three of the Mossy Meadowlands' (#570), the goblins of the Crags
	// (#575), the Amberwood's (#576) and three of the mountain's (#578). Every other attack's clip hits as
	// its wind-up ends, as before.
	for a, hit := range map[*Attack]float64{
		ScrapSlash: 0.72, BombLob: 0.82, CrystalBolt: 0.76,
		CapBash: 0.72, ScytheSweep: 0.82, EmberSpark: 0.72, BranchHaymaker: 1.15, ClawCombo: 0.95,
	} {
		if a.WindUp != hit {
			t.Errorf("%s hits at %v, not %v", a.Name, a.WindUp, hit)
		}
	}
	late := []*Attack{
		StaffBolt, AcornLob, PrismSwoop, VineWhip, ScrapSlash, BombLob, CrystalBolt,
		CapBash, ScytheSweep, EmberSpark, BranchHaymaker, ClawCombo,
		SwordChop, EmberBolt, PhantomReach,
	}
	for _, ac := range attackClips {
		if c := named(ac.folder).Clips[ac.clip]; !slices.Contains(late, ac.attack) && (c.Hit != c.WindUp || ac.attack.WindUp != c.WindUp) {
			t.Errorf("%s hits at %v, its clip winds up for %v", ac.attack.Name, ac.attack.WindUp, c.WindUp)
		}
	}
}

// The specials are written in code, for a kind has one attack clip: their
// ground, times and travel are those of their clips (#567, #578).
func TestTheSpecialsAreTheirClips(t *testing.T) {
	for _, c := range []struct {
		a      *Attack
		folder string
	}{{BlobSpit, "barf_blob"}, {BogHex, "bog_goblin_mage"}, {BogSlam, "swamp_bear"}, {SlimeLob, "barf_hound"},
		{ShieldBash, "skeleton_warrior"}, {LavaRing, "skeleton_mage"}, {ChillPulse, "keep_phantom"},
		{DreadSlam, "ashen_dread_knight"}, {SparkBreath, "cinder_hatchling"}, {StoneSlam, "obsidian_gargoyle"}} {
		k := Named(c.folder)
		got := *c.a
		if err := got.fromClip(k, k.Clips["special"]); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, *c.a) {
			t.Errorf("%s is %+v, its clip's is %+v", c.a.Name, *c.a, got)
		}
	}
}

// The Spring floor is 650 ms (#339): the old 600 ms Mire Newt lob is
// refused now.
func TestASpringAttackClipCannotWindUpUnderSixHundredFiftyMilliseconds(t *testing.T) {
	k := freshKind(t, "mire_newt")
	file := strings.NewReplacer(
		`"windup_ms": 700`, `"windup_ms": 600`,
		`"strike_ms": 500`, `"strike_ms": 600`,
		`"hit_ms": 700`, `"hit_ms": 600`,
		`"ms": 700,`, `"ms": 600,`,
	).Replace(string(k.WriteClip(k.AttackClip)))
	c, err := k.ReadClip("lob.json", []byte(file))
	if err != nil {
		t.Fatal(err)
	}
	a := *k.Attack
	if err := a.fromClip(k, c); err == nil || !strings.Contains(err.Error(), "at least 650 ms") {
		t.Errorf("a Spring attack with a 600 ms wind-up: %v", err)
	}
}

func TestASectorWiderThanTheClientCanDrawIsRefused(t *testing.T) {
	shape, radius, arc := "sector", 7.0, 181.0
	if _, err := readHit(&hitFile{Shape: &shape, Radius: &radius, Arc: &arc}); err == nil || !strings.Contains(err.Error(), "25 to 180") {
		t.Errorf("a 181-degree sector: %v", err)
	}
}

func TestARingKeepsAReachableSafeMiddle(t *testing.T) {
	shape, radius, inner := "ring", 2.0, 0.5
	if _, err := readHit(&hitFile{Shape: &shape, Radius: &radius, Inner: &inner}); err == nil || !strings.Contains(err.Error(), "at least 1.5") {
		t.Errorf("a ring with no room for a keeper in its middle: %v", err)
	}
}

// A mistake checked only when a clip is made into an attack still names
// the clip file. ReadClip accepts this hit because it is inside the strike;
// linking rejects it because the creature would never be open.
func TestAnAttackLinkErrorNamesTheClipFile(t *testing.T) {
	kinds, err := BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range kinds {
		if k.Folder != "cinderhound" {
			continue
		}
		file := strings.Replace(string(k.WriteClip(k.AttackClip)), `"hit_ms": 800`, `"hit_ms": 2200`, 1)
		clip, err := k.ReadClip("lunge.json", []byte(file))
		if err != nil {
			t.Fatal(err)
		}
		k.Clips["lunge"] = clip
	}
	err = link(kinds, "data/animation")
	if err == nil || !strings.HasPrefix(err.Error(), "data/animation/cinderhound/lunge.json: ") || !strings.Contains(err.Error(), "times are out of order") {
		t.Errorf("an attack-specific clip mistake: %v", err)
	}
}

// The hit lands at the end of the wind-up, and the pose there is the hit
// key's.
func TestTheHitKeyIsTheClips(t *testing.T) {
	for _, k := range Kinds {
		c, a := k.AttackClip, k.Attack
		if a == nil {
			continue // a creature whose attacks are not played from one clip (#325)
		}
		hit := -1
		for i, key := range c.Keys {
			if key.At == a.WindUp {
				hit = i
			}
		}
		if hit < 0 {
			t.Fatalf("%s: no key at the hit", k.Name)
		}
		s, lift := sampled(k, a.WindUp)
		key := &c.Keys[hit]
		for j := range k.Joints {
			v, ok := key.Value(k, j)
			jt := &k.Joints[j]
			switch {
			case !ok:
			case jt.Move == MoveUp:
				if math.Abs(lift-(k.Stand+v)) > 1e-12 {
					t.Errorf("%s at the hit: lift %v, want %v", k.Name, lift, k.Stand+v)
				}
			case jt.Move == 0:
				if got := turnOf(s, jt.Bone, jt.Axis); math.Abs(got-jt.ToInner(v)) > 1e-12 {
					t.Errorf("%s at the hit: %s is %v, want %v", k.Name, jt.Name, got, jt.ToInner(v))
				}
			}
		}
		// The travel reaches its end at the hit (the hound's 4 blocks of
		// its 4.5, the Brambleback's 8), a leap lands on the middle of its
		// circle, and the rest stand where they are.
		want := map[string]float64{"Cinderhound": 4, "Brambleback": 8,
			"Bog Goblin Mage": 0.25, "Mossback Swamp Bear": 0.3, "Three-Headed Barf Hound": 2.6,
			"Acorn Slinger": 0.18, "Mossy Ruin Golem": 0.38, "Meadow Snake": 1.1, "Glasswing Moth": 0.75, "Vine Lash": 0.08,
			"Goblin Scavenger": 0.45, "Goblin Sapper": 0.15, "Goblin Shaman": 0.25, "Crag Troll": 0.35, "Crystal Troll Boss": 0.35,
			"Lantern-Cap Myconid": 0.45, "Hollow-Gourd Scarecrow": 0.35, "Shrine-Bound Will-o'-Wisp": 0.3, "Amber Treant": 0.3, "Elder Owlbear": 0.3,
			"Skeleton Warrior": 0.85, "Skeleton Mage": 0.25, "Keep Phantom": 1.05,
			"Ashen Dread-Knight": 0.8, "Cinder-Scale Hatchling": 0.6, "Obsidian Gargoyle": 0.85}[k.Name]

		if f := a.Forward(a.WindUp, 5+a.Short); a.Leap && f != 5 || !a.Leap && f != want {
			t.Errorf("%s at the hit is %v blocks along", k.Name, f)
		}
	}
}

func TestTheKeysAreTheDesigns(t *testing.T) {
	body, hind := boneOf(Cinderhound, "body"), boneOf(Cinderhound, "hind_lower_l")
	s, lift := sampled(Cinderhound, 0.2)
	if math.Abs(turnOf(s, body, rig.Pitch)-16*deg) > 1e-12 || math.Abs(turnOf(s, hind, rig.Pitch)-60*deg) > 1e-12 || math.Abs(lift-(1.3125+1.16-1.3125)) > 1e-12 {
		t.Errorf("the hound's crouch: body %v, hind leg %v, lift %v", turnOf(s, body, rig.Pitch), turnOf(s, hind, rig.Pitch), lift)
	}
	// A splayed leg rolls out to its own side: the file writes both as
	// 20, and the left is turned the other way.
	s, _ = sampled(Cinderhound, 1.0)
	r, l := boneOf(Cinderhound, "fore_upper_r"), boneOf(Cinderhound, "fore_upper_l")
	if math.Abs(turnOf(s, r, rig.Tilt)-20*deg) > 1e-12 || math.Abs(turnOf(s, l, rig.Tilt)+20*deg) > 1e-12 {
		t.Errorf("the skid's splay: right %v, left %v", turnOf(s, r, rig.Tilt), turnOf(s, l, rig.Tilt))
	}
	// The sproutling rocks on its root while it is open.
	s, _ = sampled(Sproutling, 1.45)
	if math.Abs(turnOf(s, 0, rig.Tilt)+22*deg) > 1e-9 {
		t.Errorf("open at 1450 ms it rocks %v", turnOf(s, 0, rig.Tilt))
	}
}

// Between two keys each value moves with the first key's easing, but the
// travel moves at one speed.
func TestKeysEaseBetween(t *testing.T) {
	k := Cinderhound
	body := boneOf(k, "body")
	// From the crouch at 200 ms (16°, in-out) to the held crouch at 550 ms
	// (22°): halfway in time is halfway in angle for an in-out easing.
	s, _ := sampled(k, 0.375)
	if math.Abs(turnOf(s, body, rig.Pitch)-19*deg) > 1e-9 {
		t.Errorf("halfway through the crouch the body is %v", turnOf(s, body, rig.Pitch)/deg)
	}
	// From the held crouch (out) to the lunge: more than halfway at half.
	s, _ = sampled(k, 0.615)
	if got := turnOf(s, body, rig.Pitch) / deg; !(got < 7) {
		t.Errorf("halfway into the lunge, an out easing, the body is %v", got)
	}
	vals, touched := make([]float64, len(k.Joints)), make([]bool, len(k.Joints))
	k.AttackClip.lay(k, 0.615, vals, touched)
	if f := vals[k.move(MoveForward)]; math.Abs(f-0.8) > 1e-9 || !touched[k.move(MoveForward)] {
		t.Errorf("halfway into the lunge, root.forward is %v, want 0.8 at one speed", f)
	}
}

// A joint a key leaves out follows what is under the clip.
func TestALeftOutJointFollowsTheGait(t *testing.T) {
	k := *Cinderhound
	tail := boneOf(&k, "tail")
	file := string(k.WriteClip(k.AttackClip))
	file = strings.ReplaceAll(file, "\"tail.yaw\": 0,\n", "")
	c, err := k.ReadClip("lunge.json", []byte(file))
	if err != nil {
		t.Fatal(err)
	}
	k.AttackClip = c
	a := Animator{Kind: &k}
	a.Settle(Motions["walk"])
	under, _ := a.gait(nil)
	a.StartAttack()
	s, _ := a.Stance(nil)
	if got, want := turnOf(s, tail, rig.Yaw), turnOf(under, tail, rig.Yaw); got != want || want == 0 {
		t.Errorf("the tail's yaw is %v under the clip, and %v walking", got, want)
	}
	if turnOf(s, tail, rig.Pitch) != c.Keys[0].vals[k.JointNamed("tail.pitch")] {
		t.Error("the tail's pitch is not the key's")
	}
}

func TestStarsFadeInAndOut(t *testing.T) {
	for _, c := range []struct{ open, close, want float64 }{
		{-0.01, -1, 0}, {0, -1, 0}, {0.075, -1, 0.5}, {0.15, -1, 1}, {1, -1, 1},
		{1, 0, 1}, {1, 0.1, 0.5}, {1, 0.2, 0}, {1, 5, 0}, {0.05, 0.05, 1.0 / 3},
		{math.NaN(), -1, 0}, {math.Inf(1), -1, 0},
	} {
		if got := StarsShow(c.open, c.close); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("open %v s, closed %v s: the stars show %v, want %v", c.open, c.close, got, c.want)
		}
	}
	a := Animator{Kind: Cinderhound}
	for _, c := range []struct{ at, want float64 }{{0.5, 0}, {1.5, 1}, {2.3, 0.5}, {2.5, 0}} {
		a.AttackAt(c.at, 0)
		if show, turn := a.Stars(); math.Abs(show-c.want) > 1e-9 || (c.at > EmberLunge.WindUp) != (turn > 0) {
			t.Errorf("at %v s the stars show %v and have turned %v", c.at, show, turn)
		}
	}
}

func TestSquashFollowsTheKeys(t *testing.T) {
	a := Animator{Kind: Sproutling}
	if a.Squash() != 1 {
		t.Error("standing, it is squashed")
	}
	a.AttackAt(0.6, 0)
	if a.Squash() != 0.58 {
		t.Errorf("squashed for the leap it is %v", a.Squash())
	}
	if (&Animator{Kind: Cinderhound}).Squash() != 1 {
		t.Error("the hound is squashed")
	}
	h := Animator{Kind: Cinderhound}
	h.AttackAt(0.6, 0)
	if h.Squash() != 1 {
		t.Error("the hound's clip has no squash, and it squashes")
	}
}

// A clip is read strictly: each mistake stops the read with a message
// that names the file and the field.
func TestAWrongClipIsRefused(t *testing.T) {
	k := Cinderhound
	good := string(k.WriteClip(k.AttackClip))
	if _, err := k.ReadClip("lunge.json", []byte(good)); err != nil {
		t.Fatal(err)
	}
	sub := func(old, new string) string {
		if !strings.Contains(good, old) {
			t.Fatalf("the clip has no %q", old)
		}
		return strings.Replace(good, old, new, 1)
	}
	for _, c := range []struct{ name, file, says string }{
		{"an unknown field", sub(`"layer": "full",`, `"layer": "full", "speed": 2,`), `unknown field "speed"`},
		{"a field twice", sub(`"layer": "full",`, `"layer": "full", "layer": "full",`), "twice"},
		{"a wrong version", sub(`"$schema_version": 1`, `"$schema_version": 2`), "version 2"},
		{"a wrong name", sub(`"action": "lunge"`, `"action": "bite"`), "named after its action"},
		{"no layer", sub(`"layer": "full",`, ``), "no layer"},
		{"an unknown layer", sub(`"layer": "full"`, `"layer": "wings"`), `layer "wings"`},
		{"a bone it has not got", sub(`"head.pitch"`, `"horn.pitch"`), `no bone called "horn"`},
		{"an axis it does not turn", sub(`"jaw.pitch"`, `"jaw.yaw"`), "jaw turns about pitch"},
		{"a value over its limit", sub(`"jaw.pitch": 0`, `"jaw.pitch": 10`), "jaw.pitch is 10: it is from -45 to 0"},
		{"a move out of range", sub(`"root.forward": 0`, `"root.forward": 99`), "root.forward is 99"},
		{"no ease", sub(`"ease": "out",`, ``), "no ease"},
		{"an unknown ease", sub(`"ease": "out"`, `"ease": "bounce"`), `ease "bounce"`},
		{"a short wind-up", strings.Replace(sub(`"windup_ms": 800`, `"windup_ms": 300`), `"strike_ms": 1400`, `"strike_ms": 1900`, 1), "the telegraph rule"},
		{"a hit outside the strike", sub(`"hit_ms": 800`, `"hit_ms": 100`), "not in the strike"},
		{"a wrong shape", sub(`"shape": "strip"`, `"shape": "cone"`), `shape "cone"`},
		{"a strip with a radius", sub(`"width": 1.5`, `"width": 1.5, "radius": 2`), "no radius"},
		{"a leap off a strip", sub(`"keys": [`, `"leap": true, "keys": [`), "only a clip whose hit is a circle"},
		{"a side step in an attack", sub(`"root.forward": 0,`, `"root.forward": 0, "root.side": 1,`), "travels only forwards"},
		{"keys out of order", sub(`"ms": 200,`, `"ms": 900,`), "not after the key before"},
		{"a last key not at the end", sub(`"ms": 2600,`, `"ms": 2500,`), "the last key is at the end"},
		{"a loop with phases", sub(`"layer": "full",`, `"layer": "full", "loop": true, "blend_ms": 100,`), "no phases"},
		{"more after", good + "{}", "more after"},
	} {
		_, err := k.ReadClip("data/animation/cinderhound/lunge.json", []byte(c.file))
		if err == nil || !strings.Contains(err.Error(), c.says) || !strings.HasPrefix(err.Error(), "data/animation/cinderhound/lunge.json: ") {
			t.Errorf("%s: got %v, want an error naming the file and saying %q", c.name, err, c.says)
		}
	}
}

// A looping stance, on a layer of its own, reads and plays round.
func TestALoopOnALayer(t *testing.T) {
	file := []byte(`{
  "$schema_version": 1,
  "action": "wag",
  "layer": "tail",
  "loop": true,
  "blend_ms": 150,
  "keys": [
    {"ms": 0, "ease": "in-out", "joints": {"tail.yaw": -30}},
    {"ms": 400, "ease": "in-out", "joints": {"tail.yaw": 30}},
    {"ms": 800, "joints": {"tail.yaw": -30}}
  ]
}`)
	k := *Cinderhound
	if _, err := k.ReadClip("wag.json", file); err == nil || !strings.Contains(err.Error(), `layer "tail"`) {
		t.Fatalf("a layer it has not got: %v", err)
	}
	k.Layers = map[string][]bool{"tail": make([]bool, len(k.Rig.Bones))}
	k.Layers["tail"][boneOf(&k, "tail")] = true
	c, err := k.ReadClip("wag.json", file)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Loop || c.Blend != 0.15 || c.Length() != 0.8 {
		t.Fatalf("%+v", c)
	}
	if _, err := k.ReadClip("wag.json", bytes.Replace(file, []byte(`"tail.yaw": 30`), []byte(`"head.yaw": 30`), 1)); err == nil || !strings.Contains(err.Error(), "not in the layer tail") {
		t.Errorf("a bone outside the layer: %v", err)
	}
	tail := boneOf(&k, "tail")
	for _, at := range []float64{0.4, 1.2} {
		s, _ := k.Laid(c, at, make(rig.Stance, len(k.Rig.Bones)), k.Stand, nil)
		if math.Abs(turnOf(s, tail, rig.Yaw)-30*deg) > 1e-9 {
			t.Errorf("at %v s the tail is at %v", at, turnOf(s, tail, rig.Yaw)/deg)
		}
	}
	if got := string(k.WriteClip(c)); !strings.Contains(got, "\"loop\": true,\n  \"blend_ms\": 150,") {
		t.Errorf("a loop written: %s", got)
	}
}

// The easings a creature's clips use are the ones of people's clips.
func TestTheEasingsArePeoples(t *testing.T) {
	for _, name := range pose.EaseNames() {
		if e, ok := pose.EaseNamed(name); !ok || e.String() != name {
			t.Errorf("easing %s", name)
		}
	}
}

// A clip that hits and winds up for 400 ms or more but less than 600 ms is
// read, with a warning for the playground to show.
func TestAShortWindUpIsWarnedOf(t *testing.T) {
	k := *Cinderhound
	if w := k.Warnings(); len(w) != 0 {
		t.Errorf("the lunge winds up for 800 ms, and is warned of: %v", w)
	}
	file := string(k.WriteClip(k.AttackClip))
	for _, r := range [][2]string{{`"windup_ms": 800`, `"windup_ms": 500`}, {`"strike_ms": 1400`, `"strike_ms": 1700`}, {`"hit_ms": 800`, `"hit_ms": 500`}, {"\"ms\": 550,", "\"ms\": 450,"}, {"\"ms\": 680,", "\"ms\": 480,"}, {"\"ms\": 800,", "\"ms\": 500,"}} {
		file = strings.Replace(file, r[0], r[1], 1)
	}
	c, err := k.ReadClip("lunge.json", []byte(file))
	if err != nil {
		t.Fatal(err)
	}
	k.Clips = map[string]*Clip{"lunge": c}
	if w := k.Warnings(); len(w) != 1 || !strings.Contains(w[0], "winds up for 500 ms") {
		t.Errorf("a 500 ms wind-up: %v", w)
	}
}

// A clip is named after its action in a path written with either slash,
// as a path on Windows is.
func TestAClipNameIsFoundInAWindowsPath(t *testing.T) {
	k := *Cinderhound
	file := k.WriteClip(k.AttackClip)
	for _, name := range []string{`..\..\data\animation\cinderhound\lunge.json`, "data/animation/cinderhound/lunge.json", "lunge.json"} {
		if _, err := k.ReadClip(name, file); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := k.ReadClip(`cinderhound\bite.json`, file); err == nil {
		t.Error("a clip named for another action is read")
	}
}
