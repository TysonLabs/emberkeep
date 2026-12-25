package creature

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

// withEvents gives the file of the Cinderhound's attack with events, a
// line for each.
func withEvents(lines ...string) []byte {
	k := Cinderhound
	return []byte(strings.Replace(string(k.WriteClip(k.AttackClip)), `"keys"`,
		"\"events\": [\n    "+strings.Join(lines, ",\n    ")+"\n  ],\n  \"keys\"", 1))
}

func TestAClipHasEffectsAndCuesAtItsBones(t *testing.T) {
	k := Cinderhound
	file := withEvents(
		`{"ms": 0, "cue": "glint", "bone": "head"}`,
		`{"ms": 100, "sound": "creatures.a"}`,
		`{"ms": 100, "vfx": "barf_lob", "bone": "jaw"}`,
		`{"ms": 332.5, "sound": "creatures.b"}`,
		`{"ms": 400, "cue": "flare", "bone": "jaw"}`)
	c, err := k.ReadClip("lunge.json", file)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Sounds) != 2 || c.Sounds[1].At != 0.3325 {
		t.Errorf("the sounds are %+v", c.Sounds)
	}
	want := []BoneMark{{At: 0, Cue: "glint", Bone: "head"}, {At: 0.1, VFX: "barf_lob", Bone: "jaw"}, {At: 0.4, Cue: "flare", Bone: "jaw"}}
	if len(c.Marks) != 3 || c.Marks[0] != want[0] || c.Marks[1] != want[1] || c.Marks[2] != want[2] {
		t.Errorf("the marks are %+v", c.Marks)
	}
	if b := k.WriteClip(c); !bytes.Equal(b, file) {
		t.Errorf("written back otherwise:\n%s", b)
	}
	// Undo keeps them, and shares nothing with the clip.
	s := c.State()
	c.Marks[0].Bone = "jaw"
	c.Sounds = nil
	c.SetState(s)
	if b := k.WriteClip(c); !bytes.Equal(b, file) {
		t.Errorf("after undo:\n%s", b)
	}
}

func TestABadEventSaysWhatIsWrong(t *testing.T) {
	const good = `{"ms": 10, "sound": "creatures.a"}`
	for _, c := range []struct {
		event string
		want  []string
	}{
		{`{"ms": 100, "vfx": "arrow", "bone": "wing"}`, []string{"lunge.json", "event 2", `"wing"`, "the bones are", "jaw"}},
		{`{"ms": 100, "cue": "boom", "bone": "jaw"}`, []string{"lunge.json", "event 2", `"boom"`, "glint, flare"}},
		{`{"ms": 100}`, []string{"event 2", `no "sound", "vfx" or "cue"`}},
		{`{"ms": 100, "bone": "jaw"}`, []string{"event 2", `no "sound", "vfx" or "cue"`}},
		{`{"ms": 100, "sound": "creatures.a", "vfx": "arrow", "bone": "jaw"}`, []string{"event 2", "sound and vfx"}},
		{`{"ms": 100, "vfx": "arrow", "cue": "glint", "bone": "jaw"}`, []string{"event 2", "vfx and cue"}},
		{`{"ms": 100, "vfx": "arrow"}`, []string{"event 2", `no "bone"`, "jaw"}},
		{`{"ms": 100, "sound": "creatures.a", "bone": "jaw"}`, []string{"event 2", "a sound has no bone"}},
		{`{"ms": 100, "sound": "Bad Name"}`, []string{"event 2: "}},
		{`{"ms": 5, "vfx": "arrow", "bone": "jaw"}`, []string{"event 2", "before the event before it"}},
		{`{"ms": 100000, "vfx": "arrow", "bone": "jaw"}`, []string{"event 2", "the clip ends at"}},
	} {
		_, err := Cinderhound.ReadClip("lunge.json", withEvents(good, c.event))
		if err == nil {
			t.Errorf("%s was read", c.event)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %q does not say %q", c.event, err, w)
			}
		}
	}
}

// An effect may start on the ground in the middle of the hit's circle, from
// the hit on, in place of at a bone (#567).
func TestAClipHasAnEffectOnItsGround(t *testing.T) {
	k := Sproutling // its hop hits a circle at 1000 ms
	with := func(k *Kind, event string) (*Clip, []byte, error) {
		b := []byte(strings.Replace(string(k.WriteClip(k.AttackClip)), `"keys"`, "\"events\": [\n    "+event+"\n  ],\n  \"keys\"", 1))
		c, err := k.ReadClip(k.AttackClip.Name+".json", b)
		return c, b, err
	}
	c, file, err := with(k, `{"ms": 1000, "vfx": "bog_hex", "at": "ground"}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Marks) != 1 || c.Marks[0] != (BoneMark{At: 1, VFX: "bog_hex", Ground: true}) {
		t.Errorf("the marks are %+v", c.Marks)
	}
	if b := k.WriteClip(c); !bytes.Equal(b, file) {
		t.Errorf("written back otherwise:\n%s", b)
	}
	for _, c := range []struct {
		k           *Kind
		event, want string
	}{
		{k, `{"ms": 990, "vfx": "bog_hex", "at": "ground"}`, "10 ms before the hit"},
		{k, `{"ms": 1000, "cue": "flare", "at": "ground"}`, "a cue is at a bone"},
		{k, `{"ms": 1000, "sound": "creatures.a", "at": "ground"}`, `a sound has no "at"`},
		{k, `{"ms": 1000, "vfx": "bog_hex", "at": "target"}`, `"target"`},
		{k, `{"ms": 1000, "vfx": "bog_hex", "at": "ground", "bone": "body"}`, "one of them"},
		{Cinderhound, `{"ms": 1000, "vfx": "bog_hex", "at": "ground"}`, "no hit with a circle"},
	} {
		if _, _, err := with(c.k, c.event); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v does not say %q", c.event, err, c.want)
		}
	}
}

// The bones that Design named for the bog's specials (#567).
func TestTheBogSpecialsStartWhereDesignSays(t *testing.T) {
	for folder, want := range map[string][]string{
		"swamp_bear":      {"flare arm_l", "flare arm_r", "bog_slam paw_l", "bog_slam paw_r"},
		"bog_goblin_mage": {"flare staff_tip", "bog_hex ground"},
	} {
		var got []string
		for _, m := range Named(folder).SpecialClip.Marks {
			_, name := m.Name()
			got = append(got, name+" "+m.Place())
		}
		if strings.Join(got, ", ") != strings.Join(want, ", ") {
			t.Errorf("%s: %v, want %v", folder, got, want)
		}
	}
}

// The goblins' throws leave the hand and the staff 40 and 30 ms before the
// hit, while the bone still points ahead; their bursts are on the ground
// they hit, at the hit (#575).
func TestTheGoblinsEffectsStartAtTheirHits(t *testing.T) {
	for _, c := range []struct {
		clip  *Clip
		a     *Attack
		vfx   string
		place string
		early float64
	}{
		{Named("goblin_sapper").AttackClip, BombLob, "bomb_lob", "bomb", 0.04},
		{Named("goblin_sapper").SpecialClip, BigBomb, "big_bomb", "ground", 0},
		{Named("goblin_shaman").AttackClip, CrystalBolt, "crystal_bolt", "staff_tip", 0.03},
		{Named("goblin_shaman").SpecialClip, CrystalHex, "crystal_hex", "ground", 0},
	} {
		n := 0
		for _, m := range c.clip.Marks {
			if m.VFX != "" {
				n++
				if m.VFX != c.vfx || m.Place() != c.place || math.Abs(c.a.WindUp-m.At-c.early) > 1e-9 {
					t.Errorf("%s starts %s at %s at %v s; want %s at %s at %v s", c.a.Name, m.VFX, m.Place(), m.At, c.vfx, c.place, c.a.WindUp-c.early)
				}
			}
		}
		if n != 1 {
			t.Errorf("%s starts %d effects", c.a.Name, n)
		}
	}
}

// The amber creatures' effects start at the hit, where the ground they hit
// is or at the part that makes them (#576).
func TestTheAmberSpecialsStartTheirEffects(t *testing.T) {
	for folder, want := range map[string]string{
		"lantern_myconid": "spore_flash cap", "amber_treant": "root_slam ground", "elder_owlbear": "wing_gust ground",
		"shrine_wisp":      "lure_flash body",
		"hollow_scarecrow": "", // it has none
	} {
		k := Named(folder)
		got := ""
		for _, m := range k.SpecialClip.Marks {
			if m.VFX != "" {
				got += m.VFX + " " + m.Place()
				if m.At != k.Special.WindUp {
					t.Errorf("%s: %s starts at %v s, and the hit is at %v", folder, m.VFX, m.At, k.Special.WindUp)
				}
			}
		}
		if got != want {
			t.Errorf("%s starts %q, want %q", folder, got, want)
		}
	}
}

// The mountain's specials and the mage's bolt start their effects where and
// when the hand-over from the effects says (#578), and Design's flares are
// kept.
func TestTheMountainsClipsStartTheirEffects(t *testing.T) {
	flares := 0
	for _, c := range []struct {
		folder, clip string
		at           float64
		vfx, bone    string // no bone: on the ground
	}{
		{"skeleton_mage", "attack", 0.73, "ember_bolt", "staff_tip"},
		{"skeleton_mage", "special", 1.25, "lava_ring", ""},
		{"keep_phantom", "special", 1.25, "chill_pulse", "body"},
		{"ashen_dread_knight", "special", 1.3, "dread_slam", ""},
		{"cinder_hatchling", "special", 0.988, "spark_breath", "jaw"},
		{"obsidian_gargoyle", "special", 1.9, "stone_slam", ""},
	} {
		n := 0
		for _, m := range Named(c.folder).Clips[c.clip].Marks {
			if m.Cue == "flare" {
				flares++
			}
			if m.VFX == "" {
				continue
			}
			n++
			if m.VFX != c.vfx || m.At != c.at || m.Bone != c.bone || m.Ground != (c.bone == "") {
				t.Errorf("%s's %s starts %+v", c.folder, c.clip, m)
			}
		}
		if n != 1 {
			t.Errorf("%s's %s has %d effects, want 1", c.folder, c.clip, n)
		}
	}
	if flares != 14 {
		t.Errorf("%d flares, want Design's 14", flares)
	}
}
