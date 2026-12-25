package main

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// markedLunge is the Cinderhound's lunge with events, in a viewer that
// plays it.
func markedLunge(t *testing.T) *viewer {
	t.Helper()
	k := creature.Cinderhound
	marks, sounds := k.AttackClip.Marks, k.AttackClip.Sounds
	t.Cleanup(func() { k.AttackClip.Marks, k.AttackClip.Sounds = marks, sounds })
	k.AttackClip.Sounds = []pose.SoundMark{{At: 0.12, Sound: "creatures.hound"}}
	k.AttackClip.Marks = []creature.BoneMark{{At: 0.3, Cue: "glint", Bone: "head"}, {At: 0.7, VFX: "arrow", Bone: "jaw"}, {At: k.AttackClip.Length(), Cue: "flare", Bone: "tail"}}
	impact.SetQuality(impact.High)
	v := &viewer{beast: creature.Animator{Kind: k}, motions: creature.MotionNames(), fx: preview{seed: 7}}
	v.motion = slices.Index(v.motions, "attack")
	return v
}

func TestAClipsMarksStartAtTheirTimesAndBones(t *testing.T) {
	v := markedLunge(t)
	p, ok := v.clipPlaying()
	if !ok {
		t.Fatal("no clip plays")
	}
	for _, c := range []struct {
		now  float64
		want int
	}{{0, 0}, {0.299, 0}, {0.3, 1}, {0.69, 1}, {0.7, 2}, {p.clip.Length(), 3}} {
		if got := p.fired(c.now, 7); len(got) != c.want {
			t.Errorf("at %v s %d marks started, want %d", c.now, len(got), c.want)
		}
	}
	got := p.fired(0.7, 7)
	for i, m := range got {
		// The bone is where the creature drawn at that time has it.
		stance, lift, shift, side, squash := v.beastAt(m.at)
		who := beastFigure(p.kind, stance, lift, shift, side, squash)
		at, ok := who.Where(m.mark.Bone)
		if !ok || math.Abs(at[0]-m.where[0])+math.Abs(at[1]-m.where[1])+math.Abs(at[2]-m.where[2]) > 1e-6 {
			t.Errorf("mark %d is at %v, its bone at %v", i+1, m.where, at)
		}
	}
	// The clip plays again, and so do its marks: the same each time.
	again := beastPeriod(p.clip) + 0.7
	marks := p.fired(again, 7)
	if last := marks[len(marks)-1]; last.where != got[1].where || last.seed != got[1].seed {
		t.Errorf("the second playing gives %+v, the first %+v", last, got[1])
	}
}

// Going back in time and on again gives the same picture for a moment.
func TestAMomentShowsTheSameEffectsHoweverItIsReached(t *testing.T) {
	v := markedLunge(t)
	p, _ := v.clipPlaying()
	at := func(now float64) []impact.MoteLook { return eventEffects(p.fired(now, 7), now).Motes() }
	first := at(0.75)
	if len(first) == 0 {
		t.Fatal("nothing shows after the arrow's mark")
	}
	if len(at(0.1)) != 0 {
		t.Error("before the first mark something shows")
	}
	at(2)
	if !slices.Equal(first, at(0.75)) {
		t.Error("the same moment shows something else")
	}
}

func TestTheEventsAreListedWithTheirTimes(t *testing.T) {
	v := markedLunge(t)
	lines, lit := eventWords(v.beastClip(), 0.35)
	want := []string{"120 ms  sound creatures.hound", "300 ms  cue glint at head", "700 ms  vfx arrow at jaw", "2600 ms  cue flare at tail"}
	if !slices.Equal(lines, want) || !slices.Equal(lit, []bool{true, true, false, false}) {
		t.Errorf("the list is %q, lit %v", lines, lit)
	}
	v.posed.on = true
	if _, ok := v.clipPlaying(); ok {
		t.Error("the marks show on a creature posed by hand")
	}
}

// -validate checks the names of a clip's effects with the effect files of
// the folder, or the built-in ones.
func TestValidateChecksTheNamesOfClipEffects(t *testing.T) {
	const at = "animation/cinderhound/lunge.json"
	with := func(events string) []byte {
		b := strings.TrimSpace(string(shipped(t, at)))
		return []byte(strings.TrimSuffix(b, "\n}") + ",\n  \"events\": [\n    " + events + "\n  ]\n}\n")
	}
	good := map[string][]byte{at: with(`{ "ms": 300, "cue": "glint", "bone": "head" },` + "\n    " + `{ "ms": 700, "vfx": "arrow", "bone": "jaw" }`)}
	if v := validate(dataFolder(t, good)); len(v.problems) > 0 {
		t.Errorf("good events: %v", v.problems)
	}
	bad := map[string][]byte{at: with(`{ "ms": 700, "vfx": "test_lob", "bone": "jaw" }`)}
	v := validate(dataFolder(t, bad))
	if len(v.problems) != 1 || !strings.Contains(v.problems[0], `lunge.json: event 1: there is no effect "test_lob": `) || !strings.Contains(v.problems[0], "arrow, ") {
		t.Errorf("an effect that is not there: %v", v.problems)
	}
	// The folder's own effects are names too.
	own := strings.Replace(string(shipped(t, "effects/abilities.json")), "\n  \"creatures\": {", `
  "creatures": {
    "test_lob": {
      "emitters": [
        {"kind": "ember", "beat": "gather", "attach": "socket", "socket": "bone", "when": "cast_start", "count": 6, "jitter_blocks": 0, "aim": "facing", "spread_degrees": 20, "speed_blocks_s": [2, 4], "rise_blocks_s2": -6, "drag_s": 0, "life_ms": [300, 500], "size_blocks": [0.2, 0.1], "alpha": [1, 0], "colour": ["#A8C256", "#7A8F3C"]}
      ]
    },`, 1)
	f, err := impact.ReadAbilities("abilities.json", []byte(own))
	if err != nil {
		t.Fatal(err)
	}
	bad["effects/abilities.json"] = impact.WriteAbilities(f)
	if v := validate(dataFolder(t, bad)); len(v.problems) != 0 {
		t.Errorf("with the folder's own effect: %v", v.problems)
	}
	f.Cues = nil
	good["effects/abilities.json"] = impact.WriteAbilities(f)
	if v := validate(dataFolder(t, good)); len(v.problems) != 1 || !strings.Contains(v.problems[0], `there is no look for the cue "glint"`) {
		t.Errorf("a cue the folder's file does not have: %v", v.problems)
	}
}

func TestLongCueSurvivesIntoNextPlaying(t *testing.T) {
	v := markedLunge(t)
	p, _ := v.clipPlaying()
	p.clip.Marks = []creature.BoneMark{{Cue: "glint", Bone: "head"}}
	was := impact.TunedAbilities()
	t.Cleanup(func() { impact.UseAbilities(was) })
	f, err := impact.BuiltInAbilities()
	if err != nil {
		t.Fatal(err)
	}
	g := f.Cues["glint"].Emitters[0]
	g.LifeMS = [2]float64{5000, 5000}
	f.Cues["glint"] = impact.AbilityFile{Emitters: []impact.AbilityEmitterFile{g}}
	f, err = impact.ReadAbilities("abilities.json", impact.WriteAbilities(f))
	if err != nil {
		t.Fatal(err)
	}
	impact.UseAbilities(f)
	now := beastPeriod(p.clip) + 0.1
	if got := eventEffects(p.fired(now, 7), now).Motes(); len(got) != 2 {
		t.Errorf("want both playings' glints at %v, got %v", now, got)
	}
}

// An effect on the ground starts in the middle of the circle that the
// preview draws (#567).
func TestAMarkOnTheGroundStartsInItsCircle(t *testing.T) {
	k := creature.Named("bog_goblin_mage")
	p := eventPlay{kind: k, clip: k.SpecialClip}
	got := p.fired(k.Special.WindUp, 7)
	if len(got) != 2 || got[0].mark.Bone != "staff_tip" {
		t.Fatalf("the marks are %+v", got)
	}
	if want := [3]float64{circleOf(k, k.Special), creature.GroundRise, 0}; got[1].where != want || want[0] < k.Special.Radius {
		t.Errorf("the burst is at %v, want %v", got[1].where, want)
	}
	// A leap's circle is where it lands, and one Around the creature is on it.
	blob := creature.Named("barf_blob")
	bear := creature.Named("swamp_bear")
	if a, b := circleOf(blob, blob.Attack), circleOf(bear, bear.Special); a != 2 || b != 0 {
		t.Errorf("the splat's circle is at %v and the slam's at %v", a, b)
	}
	if lines, _ := eventWords(k.SpecialClip, 0); lines[1] != "1250 ms  vfx bog_hex at ground" {
		t.Errorf("listed as %q", lines[1])
	}
}
