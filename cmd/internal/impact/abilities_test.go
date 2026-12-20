package impact

import (
	"bytes"
	"math"
	"os"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/data"
)

func TestAbilitiesWriteBackTheSame(t *testing.T) {
	b, err := data.Effects.ReadFile("effects/abilities.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := ReadAbilities("abilities.json", b)
	if err != nil {
		t.Fatal(err)
	}
	if got := WriteAbilities(f); !bytes.Equal(got, b) {
		t.Errorf("written back differently:\n%s", got)
	}
}

// TestWrongAbilitiesAreRefused changes a file of its own
// (testdata/abilities.json), which stays as it is when the shipped one
// is tuned.
func TestWrongAbilitiesAreRefused(t *testing.T) {
	good, err := os.ReadFile("testdata/abilities.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ReadAbilities("abilities.json", good); err != nil {
		t.Fatalf("the good file is refused: %v", err)
	}
	for _, c := range []struct{ name, from, to, says string }{
		{"an unknown field", `"rate_s": 90`, `"rate": 90`, `unknown field "rate"`},
		{"an unknown ability", `"fire_bolt": {`, `"firebolt": {`, `abilities has "firebolt"`},
		{"an unknown kind", `"kind": "ember"`, `"kind": "smoke"`, `kind is "smoke"`},
		{"an unknown attachment", `"attach": "projectile",
          "when": "loop",
          "rate_s": 90`, `"attach": "staff",
          "when": "loop",
          "rate_s": 90`, `attach is "staff"`},
		{"an unknown moment", `"when": "hit",
          "count": 14`, `"when": "landed",
          "count": 14`, `when is "landed"`},
		{"a loop with no rate", `"rate_s": 90,`, `"rate_s": 0,`, `rate_s is 0`},
		{"a hit with no count", `"count": 14`, `"count": 0`, `count is 0`},
		{"one colour stop", `"colour": [
            "#FFF4DC",
            "#F6D98A",
            "#D9A441"
          ]`, `"colour": [
            "#FFF4DC"
          ]`, `colour has 1 stops: from 2 to 4`},
		{"five size stops", `"size_blocks": [
            0.16,`, `"size_blocks": [
            0.16, 0.1, 0.1,`, `size_blocks has 5 stops`},
		{"an alpha above 1", `"alpha": [
            0.95,`, `"alpha": [
            1.5,`, `alpha[1] is 1.5`},
		{"a bad colour", `"#D9A441"`, `"#D9A44"`, `is not a colour written as #RRGGBB`},
		{"danger orange", `"#D9A441"`, `"#FF8A24"`, `may not use the enemies' danger orange or red (#FF8A24`},
		{"danger red-orange", `"#E6B84C"`, `"#FF5A1F"`, `may not use the enemies' danger orange or red (#FF5A1F`},
		{"near danger: copper", `"#D9A441"`, `"#B87333"`, `may not use the enemies' danger orange or red`},
		{"a spark with no stretch", `"stretch": 5`, `"stretch": 0`, `stretch is 0`},
		{"a stretched ember", `"flicker_share": 0.35`, `"flicker_share": 0.35, "stretch": 2`, `only a flame, a spark or a ring_wave is stretched`},
		{"a least above its most", `"life_ms": [
            250,
            550`, `"life_ms": [
            650,
            550`, `life_ms: the least is above the most`},
		{"Low above High", `"motes_on_screen": 500`, `"motes_on_screen": 5000`, `quality.low keeps more than quality.high`},
		{"a share above 1", `"sway_share": 0.3`, `"sway_share": 3`, `reduced_motion.sway_share is 3`},
	} {
		bad := strings.Replace(string(good), c.from, c.to, 1)
		if bad == string(good) {
			t.Errorf("%s: %q is not in the file", c.name, c.from)
			continue
		}
		_, err := ReadAbilities("abilities.json", []byte(bad))
		if err == nil || !strings.Contains(err.Error(), c.says) || !strings.HasPrefix(err.Error(), "abilities.json: ") {
			t.Errorf("%s: got %v, want it to say %q", c.name, err, c.says)
		}
	}
}

func TestAttachmentFieldsGoWithTheirAttachment(t *testing.T) {
	base := func() AbilityEmitterFile {
		return AbilityEmitterFile{Kind: "mote", Attach: "area", Area: "circle", AreaShare: []float64{0, 1}, When: "loop", RateS: 5,
			Aim: "up", SpeedBlocksS: [2]float64{0, 1}, LifeMS: [2]float64{100, 200}, SizeBlocks: []float64{0.1, 0.1}, Alpha: []float64{1, 0}, Colour: []string{"#FFF4DC", "#E6B84C"}}
	}
	for _, c := range []struct {
		name   string
		change func(*AbilityEmitterFile)
		says   string
	}{
		{"an area with no shape", func(e *AbilityEmitterFile) { e.Area = "" }, `area is ""`},
		{"an area with one share", func(e *AbilityEmitterFile) { e.AreaShare = []float64{1} }, "area_share has 1 values"},
		{"a cone with no width", func(e *AbilityEmitterFile) { e.Area = "cone" }, "cone_degrees is 0"},
		{"a socket with an area", func(e *AbilityEmitterFile) { e.Attach, e.Socket = "socket", "hand" }, "area: only an area attachment"},
		{"a socket with no place", func(e *AbilityEmitterFile) { e.Attach, e.Area, e.AreaShare = "socket", "", nil }, `socket is ""`},
		{"an area that hits", func(e *AbilityEmitterFile) { e.When, e.RateS, e.Count = "hit", 0, 3 }, "only a projectile hits"},
		{"an area's emitter behind", func(e *AbilityEmitterFile) { e.BackBlocks = []float64{0, 1} }, "only a projectile's emitter starts behind it"},
		{"a mote that sways", func(e *AbilityEmitterFile) { e.SwayBlocks = 0.1 }, "only a flame sways"},
		{"a mote that spins", func(e *AbilityEmitterFile) { e.SpinTurnsS = 1 }, "only a glyph, a sparkle or a decal spins"},
		{"a loop with a count", func(e *AbilityEmitterFile) { e.Count = 3 }, "a loop has a rate_s, not a count"},
		{"an area spread across", func(e *AbilityEmitterFile) { e.AcrossShare = []float64{-1, 1} }, "only a projectile's emitter is spread across it"},
		{"an area that bows", func(e *AbilityEmitterFile) { e.BowBlocks = 1 }, "only a projectile's emitter bows"},
		{"a lift with one value", func(e *AbilityEmitterFile) { e.LiftBlocks = []float64{3} }, "lift_blocks has 1 values"},
		{"a lift too high", func(e *AbilityEmitterFile) { e.LiftBlocks = []float64{0, 40} }, "lift_blocks"},
		{"an area's after", func(e *AbilityEmitterFile) { e.When, e.RateS, e.Count, e.After = "after", 0, 2, 1 }, "after starts where another's mote ends"},
		{"an after on a loop", func(e *AbilityEmitterFile) { e.After = 1 }, "only an emitter that fires after another names it"},
	} {
		e := base()
		if p := e.check("e", PlayerSide); len(p) > 0 {
			t.Fatalf("the base emitter is refused: %v", p)
		}
		c.change(&e)
		p := strings.Join(e.check("e", PlayerSide), "; ")
		if !strings.Contains(p, c.says) {
			t.Errorf("%s: got %q, want it to say %q", c.name, p, c.says)
		}
	}
}

func TestOnlyEnemiesMayUseDangerColours(t *testing.T) {
	e := AbilityEmitterFile{Kind: "ember", Attach: "projectile", When: "loop", RateS: 5, Aim: "up", SpeedBlocksS: [2]float64{0, 1},
		LifeMS: [2]float64{100, 200}, SizeBlocks: []float64{0.1, 0.1}, Alpha: []float64{1, 0}, Colour: []string{"#FF8A24", "#FF5A1F"}}
	if p := e.check("e", EnemySide); len(p) > 0 {
		t.Errorf("an enemy's orange and red are refused: %v", p)
	}
	if p := strings.Join(e.check("e", PlayerSide), "; "); !strings.Contains(p, "danger") {
		t.Errorf("a player's orange and red are kept: %q", p)
	}
}

func TestDangerColoursAreOrangeAndRedOnly(t *testing.T) {
	for _, c := range []struct {
		hex    string
		danger bool
	}{
		{"#FF8A24", true}, {"#FF5A1F", true}, {"#B87333", true}, {"#FF0000", true}, {"#E0301E", true}, {"#FF9933", true},
		{"#FFF4DC", false}, {"#E6B84C", false}, {"#D9A441", false}, {"#F6D98A", false}, {"#58C4FF", false},
		{"#F2EEE6", false}, {"#BFE6FF", false}, {"#9A6A3E", false}, {"#FFFFFF", false}, {"#000000", false}, {"#FFC8B0", false},
	} {
		col, _ := HexColour(c.hex)
		if got := isDanger(col); got != c.danger {
			t.Errorf("%s: danger %v, want %v", c.hex, got, c.danger)
		}
	}
}

// Two colours that are each fine can pass through orange on the way from
// one to the other: the check sees that too.
func TestAGradientThroughDangerIsRefused(t *testing.T) {
	if where, _, bad := dangerInGradient([]string{"#FFD000", "#FF00A0"}); !bad || !strings.Contains(where, "colour[1] to colour[2] passes through") {
		t.Errorf("yellow to pink passes through orange-red: %q, %v", where, bad)
	}
	if _, _, bad := dangerInGradient([]string{"#FFF4DC", "#F6D98A", "#D9A441"}); bad {
		t.Error("cream to amber gold is refused")
	}
	if _, _, bad := dangerInGradient([]string{"#FFF4DC", "#58C4FF"}); bad {
		t.Error("cream to sky is refused")
	}
}

// This magenta-to-green gradient is dangerous only briefly, between the
// old validator's sixteenth-step samples.
func TestAShortGradientThroughDangerIsRefused(t *testing.T) {
	if where, _, bad := dangerInGradient([]string{"#B8009D", "#E3FE57"}); !bad || !strings.Contains(where, "passes through") {
		t.Errorf("magenta to green briefly passes through danger: %q, %v", where, bad)
	}
}

func TestCurvesRunStraightBetweenEvenStops(t *testing.T) {
	c := curve{0, 1, 0.5}
	for _, k := range []struct{ u, want float64 }{{-1, 0}, {0, 0}, {0.25, 0.5}, {0.5, 1}, {0.75, 0.75}, {1, 0.5}, {2, 0.5}} {
		if got := c.at(k.u); math.Abs(got-k.want) > 1e-9 {
			t.Errorf("at %v: %v, want %v", k.u, got, k.want)
		}
	}
	g := gradient{rl.NewColor(0, 0, 0, 255), rl.NewColor(200, 100, 50, 255)}
	if got := g.at(0.5); got != rl.NewColor(100, 50, 25, 255) {
		t.Errorf("the gradient's middle is %v", got)
	}
	four := curve{1, 2, 3, 4}
	if got := four.at(1.0 / 3); math.Abs(got-2) > 1e-9 {
		t.Errorf("the second of four stops is at a third: %v", got)
	}
}

func TestAnAfterMustNameAnotherEmitterOfMotes(t *testing.T) {
	falling := AbilityEmitterFile{Kind: "spark", Attach: "area", Area: "circle", AreaShare: []float64{0, 1}, When: "loop", RateS: 5,
		Aim: "down", SpeedBlocksS: [2]float64{20, 20}, LifeMS: [2]float64{300, 300}, SizeBlocks: []float64{0.1, 0.1}, Alpha: []float64{1, 1}, Colour: []string{"#FFF4DC", "#FFF4DC"}, Stretch: 8}
	puff := AbilityEmitterFile{Kind: "mote", Attach: "projectile", When: "after", Count: 2,
		Aim: "up", SpeedBlocksS: [2]float64{0, 1}, LifeMS: [2]float64{100, 200}, SizeBlocks: []float64{0.1, 0.1}, Alpha: []float64{1, 0}, Colour: []string{"#FFF4DC", "#E6B84C"}}
	for _, c := range []struct {
		after int
		says  string
	}{
		{0, "after is 0: one of this ability's emitters, from 1 to 2"},
		{3, "after is 3: one of this ability's emitters"},
		{2, "after is itself"},
		{1, ""},
	} {
		p := puff
		p.After = c.after
		f := BuiltInOrFail(t)
		f.Abilities = map[string]AbilityFile{"rain_of_arrows": {Emitters: []AbilityEmitterFile{falling, p}}}
		err := f.check()
		switch {
		case c.says == "" && err != nil:
			t.Errorf("after %d: refused: %v", c.after, err)
		case c.says != "" && (err == nil || !strings.Contains(err.Error(), c.says)):
			t.Errorf("after %d: got %v, want it to say %q", c.after, err, c.says)
		}
	}
}

// BuiltInOrFail gives the shipped abilities.json.
func BuiltInOrFail(t *testing.T) AbilitiesFile {
	t.Helper()
	f, err := BuiltInAbilities()
	if err != nil {
		t.Fatal(err)
	}
	return f
}
