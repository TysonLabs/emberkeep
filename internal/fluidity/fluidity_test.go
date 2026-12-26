package fluidity

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

func shipped(t *testing.T) []byte {
	t.Helper()
	b, err := data.Movement.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func clips(t *testing.T) map[string]*pose.Action {
	t.Helper()
	c, err := pose.BuiltInClips()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestTheShippedFileReadsWithTheSpecDefaults(t *testing.T) {
	f, err := Read(File, shipped(t), clips(t))
	if err != nil {
		t.Fatal(err)
	}
	// The defaults of the spec, section 6 (#235), and the combo's steps
	// and the finisher's placeholders (#243).
	want := Fluidity{
		Version: 1,
		Combo: Combo{Enabled: true, WindowStartMS: 400, WindowEndMS: 660, BufferMS: 140, CrossfadeMS: 100,
			SplitMS: 410, StepMS: 500, SlashBackHitMS: 832, FinisherHitMS: 1410},
		Step: Step{SlashBlocks: 0.5, SlashBackBlocks: 0.4, SlamBlocks: 0.8, FinisherBlocks: 0.6,
			SlashStartMS: 120, SlamStartMS: 150, FinisherStartMS: 1310, MaxDropBlocks: 1, Curve: f.Step.Curve},
		Cancel: Cancel{SlashOpenMS: 420, SlamOpenMS: 460, FinisherOpenMS: 1508, BlendMS: 120},
		Buffer: Buffer{NextBlowMS: 140, RollEndBufferMS: 0},
		Aim: Aim{ChestMaxDeg: 60, NeckMaxDeg: 30, StandTurnStartDeg: 45, StandTurnStopDeg: 20, HipTurnDegS: 360,
			UpperTurnDegS: 540, UpperSmoothMS: 80, BlowTurnMS: 100},
		Locomotion: Locomotion{LeanStartDeg: 6, LeanStopDeg: 4, LeanSideDeg: 5, LeanBuildMS: 120, LeanEaseMS: 200,
			StopLeanMS: 150, StopSettleMS: 200, CombatRunLeanDeg: 4, LandSettleMS: 160, RollSettleMS: 150,
			RollSettleKneeDeg: 8},
		Finisher: Finisher{Damage: 10, LengthBlocks: 3, WidthBlocks: 3, KnockbackBlocks: 0, StaggerMS: 0},
		// The relaxed idle and run's defaults (#270), for design to tune.
		Relaxed: Relaxed{BreathMS: 3600, BreathShoulderDeg: 2.5, BreathChestDeg: 1.5, BreathArmDeg: 1.5,
			BladeDropDeg: 75, BladeSteady: 0.8, WeaponOutDeg: 6, ShieldOutDeg: 10, ShieldTurnDeg: 0,
			BlowInMS: 100, BlowHoldMS: 250, BlowOutMS: 200},
		// The attack slow (#339): 45% of the speed while a blow plays.
		Attack: Attack{MoveShare: 0.45},
		// The middle of a dodge roll, and a hit in the fall of a jump (#635).
		Roll:     Roll{UntouchableStartMS: 100, UntouchableMS: 220},
		JumpCrit: JumpCrit{HarmFactor: 1.25},
		Block: Block{HarmShare: 0.5, ArcDeg: 120, MoveShare: 0.45, ParryMS: 200, ParryRestMS: 600,
			ReelMS: 1000, CounterMS: 4000, CounterHarmFactor: 1.5},
	}
	if *f != want {
		t.Errorf("got %+v\nwant %+v", *f, want)
	}
	// The curve eases out: its first handle is steeper than the line.
	if c := f.Step.Curve; !(c[1] > c[0]) || c[3] != 1 {
		t.Errorf("step.curve %v does not ease out", c)
	}
	if got := MustBuiltIn(); *got != want {
		t.Errorf("the built-in file differs from the shipped one")
	}
}

// The relaxed block reaches the animator field by field (#270).
func TestTheRelaxedBlockIsTheAnimators(t *testing.T) {
	r := MustBuiltIn().Relaxed
	want := pose.Relaxed{BreathMS: r.BreathMS, BreathShoulderDeg: r.BreathShoulderDeg, BreathChestDeg: r.BreathChestDeg,
		BreathArmDeg: r.BreathArmDeg, BladeDropDeg: r.BladeDropDeg, BladeSteady: r.BladeSteady,
		WeaponOutDeg: r.WeaponOutDeg, ShieldOutDeg: r.ShieldOutDeg, ShieldTurnDeg: r.ShieldTurnDeg,
		BlowInMS: r.BlowInMS, BlowOutMS: r.BlowOutMS, BlowHoldMS: r.BlowHoldMS}
	if got := TunedRelaxed(); got != want {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
	if want.BlowInMS == want.BlowOutMS || want.BlowOutMS == want.BlowHoldMS {
		t.Fatal("the test cannot tell the blow times apart")
	}
}

func TestUseAndTuned(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	if Tuned() != MustBuiltIn() {
		t.Fatal("with nothing in use, Tuned is not the built-in file")
	}
	f := *MustBuiltIn()
	f.Combo.Enabled = false
	Use(&f)
	if Tuned().Combo.Enabled {
		t.Error("Tuned does not give what Use put in use")
	}
	Use(nil)
	if Tuned() != MustBuiltIn() {
		t.Error("Use(nil) does not go back to the built-in file")
	}
}

// versionField is a data file's "$schema_version" and what follows it.
var versionField = regexp.MustCompile(`"\$schema_version":\s*\d+,\s*`)

func TestAFileOfAnotherVersionIsRefused(t *testing.T) {
	b := shipped(t)
	for says, bad := range map[string][]byte{
		"no $schema_version: this game reads version 1":      versionField.ReplaceAllLiteral(b, nil),
		"$schema_version 99: this game reads version 1":      versionField.ReplaceAllLiteral(b, []byte(`"$schema_version": 99, "only_in_99": 1, `)),
		"$schema_version 0: this game reads version 1; the ": versionField.ReplaceAllLiteral(b, []byte(`"$schema_version": 0, `)),
	} {
		_, err := Read(File, bad, clips(t))
		if err == nil || !strings.Contains(err.Error(), File+": "+says) {
			t.Errorf("got %v, want the file and %q", err, says)
		}
	}
}

// edit gives the shipped file with one field changed: path is the field's
// keys, and v its new value (deleted when v is remove).
func edit(t *testing.T, v any, path ...string) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(shipped(t), &doc); err != nil {
		t.Fatal(err)
	}
	m := doc
	for _, k := range path[:len(path)-1] {
		m = m[k].(map[string]any)
	}
	if v == remove {
		delete(m, path[len(path)-1])
	} else {
		m[path[len(path)-1]] = v
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

var remove = &struct{}{}

func TestAMissingOrUnknownFieldIsRefusedWithTheFileAndField(t *testing.T) {
	for _, c := range []struct {
		b    []byte
		says string
	}{
		{edit(t, remove, "combo", "buffer_ms"), `combo: no "buffer_ms"`},
		{edit(t, remove, "buffer", "roll_end_buffer_ms"), `buffer: no "roll_end_buffer_ms"`},
		{edit(t, remove, "locomotion"), `no "locomotion"`},
		{edit(t, 1, "step", "slash_blcks"), `step: unknown field "slash_blcks"`},
		{edit(t, 1, "extra"), `unknown field "extra"`},
		{edit(t, "400", "combo", "window_start_ms"), `window_start_ms`},
		{edit(t, []any{0.4, 0.5, 1}, "step", "curve"), `step.curve: has 3 values, want 4`},
		{edit(t, nil, "aim", "neck_max_deg"), `aim: "neck_max_deg" is null`},
	} {
		_, err := Read(File, c.b, clips(t))
		if err == nil || !strings.HasPrefix(err.Error(), File+": ") || !strings.Contains(err.Error(), c.says) {
			t.Errorf("got %v, want %s: …%s", err, File, c.says)
		}
	}
}

func TestEveryValueHasARange(t *testing.T) {
	// For every number in the file, a value under its range and one over
	// it, each refused with the field's name; and the edges that are
	// allowed.
	for _, c := range []struct {
		path      []string
		bad, good []float64
		// says is the field named, when it is not path: a value bound by
		// another field is named against that field.
		says string
	}{
		{[]string{"combo", "window_start_ms"}, []float64{-1, 661}, []float64{140, 660}, ""}, // the buffer's 140 is inside the blow
		// The window ends after the split and inside the blow: the slash
		// ends at 660, and the combo broken after hit 2 at 1160 (500 on).
		{[]string{"combo", "window_end_ms"}, []float64{409, 661}, []float64{410, 660}, "combo.window_"},
		// The clips part at 410 (and 910, a step on); slash up's hit at 832
		// is a step (500) and at most the split on.
		{[]string{"combo", "split_ms"}, []float64{-1, 411}, []float64{332, 410}, "combo."},
		// Slash up's hit (832) is from step_ms to step_ms and the split; the
		// window ends (660) inside the broken combo's 1160 a step on.
		{[]string{"combo", "step_ms"}, []float64{421, 501}, []float64{422, 500}, "combo."},
		{[]string{"combo", "slash_back_hit_ms"}, []float64{499, 911}, []float64{832}, ""},
		{[]string{"combo", "finisher_hit_ms"}, []float64{999, 1881}, []float64{1410}, ""},
		// The buffer is not negative and starts inside the blow.
		{[]string{"combo", "buffer_ms"}, []float64{-1, 401}, []float64{0, 400}, ""},
		{[]string{"combo", "crossfade_ms"}, []float64{-1, 2001}, []float64{0, 2000}, ""},
		{[]string{"step", "slash_blocks"}, []float64{-0.1, 2.1}, []float64{0, 2}, ""},
		{[]string{"step", "slash_back_blocks"}, []float64{-0.1, 2.1}, []float64{0, 2}, ""},
		{[]string{"step", "slam_blocks"}, []float64{-0.1, 2.1}, []float64{0, 2}, ""},
		{[]string{"step", "finisher_blocks"}, []float64{-0.1, 2.1}, []float64{0, 2}, ""},
		// The finisher's step is from its start (1000) to its hit (1410).
		{[]string{"step", "finisher_start_ms"}, []float64{999, 1411}, []float64{1000, 1410}, ""},
		// The step ends at the hit: the slash's at 332, the slam's at 362.
		{[]string{"step", "slash_start_ms"}, []float64{-1, 333}, []float64{0, 332}, ""},
		{[]string{"step", "slam_start_ms"}, []float64{-1, 363}, []float64{0, 362}, ""},
		{[]string{"step", "max_drop_blocks"}, []float64{-1, 2.5}, []float64{0, 2}, ""},
		// The cancel is after the hit and inside the blow.
		{[]string{"cancel", "slash_open_ms"}, []float64{331, 661}, []float64{332, 660}, ""},
		{[]string{"cancel", "slam_open_ms"}, []float64{361, 801}, []float64{362, 800}, ""},
		{[]string{"cancel", "finisher_open_ms"}, []float64{1409, 1881}, []float64{1410, 1880}, ""},
		{[]string{"cancel", "blend_ms"}, []float64{-1, 2001}, []float64{0, 2000}, ""},
		{[]string{"buffer", "next_blow_ms"}, []float64{-1, 1001}, []float64{0, 1000}, ""},
		{[]string{"buffer", "roll_end_buffer_ms"}, []float64{-1, 421}, []float64{0, 420}, ""},
		{[]string{"aim", "chest_max_deg"}, []float64{-1, 61}, []float64{0, 60}, "aim."}, // 61 + the neck's 30 is past 90
		{[]string{"aim", "neck_max_deg"}, []float64{-1, 31}, []float64{0, 30}, ""},
		{[]string{"aim", "stand_turn_start_deg"}, []float64{19, 181}, []float64{20, 180}, ""},
		{[]string{"aim", "stand_turn_stop_deg"}, []float64{-1, 46}, []float64{0, 45}, "aim.stand_turn_"},
		{[]string{"aim", "hip_turn_deg_s"}, []float64{0, 3601}, []float64{1, 3600}, ""},
		{[]string{"aim", "upper_turn_deg_s"}, []float64{0, 3601}, []float64{1, 3600}, ""},
		{[]string{"aim", "upper_smooth_ms"}, []float64{-1, 301}, []float64{0, 300}, ""},
		{[]string{"aim", "blow_turn_ms"}, []float64{-1, 301}, []float64{0, 300}, ""},
		{[]string{"locomotion", "lean_start_deg"}, []float64{-1, 21}, []float64{0, 20}, ""},
		{[]string{"locomotion", "lean_stop_deg"}, []float64{-1, 21}, []float64{0, 20}, ""},
		{[]string{"locomotion", "lean_side_deg"}, []float64{-1, 21}, []float64{0, 20}, ""},
		{[]string{"locomotion", "lean_build_ms"}, []float64{-1, 1001}, []float64{0, 1000}, ""},
		{[]string{"locomotion", "lean_ease_ms"}, []float64{-1, 1001}, []float64{0, 1000}, ""},
		{[]string{"locomotion", "stop_lean_ms"}, []float64{-1, 1001}, []float64{0, 1000}, ""},
		{[]string{"locomotion", "stop_settle_ms"}, []float64{-1, 1001}, []float64{0, 1000}, ""},
		{[]string{"locomotion", "combat_run_lean_deg"}, []float64{-1, 21}, []float64{0, 20}, ""},
		{[]string{"locomotion", "land_settle_ms"}, []float64{-1, 1001}, []float64{0, 1000}, ""},
		{[]string{"locomotion", "roll_settle_ms"}, []float64{-1, 1001}, []float64{0, 1000}, ""},
		{[]string{"locomotion", "roll_settle_knee_deg"}, []float64{-1, 46}, []float64{0, 45}, ""},
		{[]string{"finisher", "damage"}, []float64{-1, 101}, []float64{0, 100}, ""},
		{[]string{"finisher", "length_blocks"}, []float64{0.4, 12.1}, []float64{0.5, 12}, ""},
		{[]string{"finisher", "width_blocks"}, []float64{0.4, 12.1}, []float64{0.5, 12}, ""},
		{[]string{"finisher", "knockback_blocks"}, []float64{-1, 4.1}, []float64{0, 4}, ""},
		{[]string{"finisher", "stagger_ms"}, []float64{-1, 2001}, []float64{0, 2000}, ""},
		{[]string{"relaxed", "breath_ms"}, []float64{999, 10001}, []float64{1000, 10000}, ""},
		{[]string{"relaxed", "breath_shoulder_deg"}, []float64{-0.1, 6.1}, []float64{0, 6}, ""},
		{[]string{"relaxed", "breath_chest_deg"}, []float64{-0.1, 6.1}, []float64{0, 6}, ""},
		{[]string{"relaxed", "breath_arm_deg"}, []float64{-0.1, 6.1}, []float64{0, 6}, ""},
		{[]string{"relaxed", "blade_drop_deg"}, []float64{-1, 181}, []float64{0, 180}, ""},
		{[]string{"relaxed", "blade_steady"}, []float64{-0.1, 1.1}, []float64{0, 1}, ""},
		{[]string{"relaxed", "weapon_out_deg"}, []float64{-1, 31}, []float64{0, 30}, ""},
		{[]string{"relaxed", "shield_out_deg"}, []float64{-1, 31}, []float64{0, 30}, ""},
		{[]string{"relaxed", "shield_turn_deg"}, []float64{-91, 91}, []float64{-90, 90}, ""},
		{[]string{"relaxed", "blow_in_ms"}, []float64{-1, 2001}, []float64{0, 2000}, ""},
		{[]string{"relaxed", "blow_hold_ms"}, []float64{-1, 2001}, []float64{0, 2000}, ""},
		{[]string{"relaxed", "blow_out_ms"}, []float64{-1, 2001}, []float64{0, 2000}, ""},
		{[]string{"roll", "untouchable_start_ms"}, []float64{0, 49, 371}, []float64{50, 150}, ""},
		{[]string{"roll", "untouchable_ms"}, []float64{-1, 271}, []float64{0, 270}, ""},
		{[]string{"jump_crit", "harm_factor"}, []float64{0.99, 2.01}, []float64{1, 2}, ""},
		{[]string{"block", "harm_share"}, []float64{-0.1, 1.1}, []float64{0, 1}, ""},
		{[]string{"block", "parry_ms"}, []float64{179, 221}, []float64{180, 220}, ""},
		{[]string{"block", "parry_rest_ms"}, []float64{399, 2001}, []float64{400, 2000}, ""},
		{[]string{"block", "arc_deg"}, []float64{29, 361}, []float64{30, 360}, ""},
		{[]string{"block", "move_share"}, []float64{0.39, 1.01}, []float64{0.4, 1}, ""},
		{[]string{"block", "reel_ms"}, []float64{-1, 2001}, []float64{0, 2000}, ""},
		{[]string{"block", "counter_ms"}, []float64{-1, 10001}, []float64{0, 10000}, ""},
		{[]string{"block", "counter_harm_factor"}, []float64{0.9, 2.1}, []float64{1, 2}, ""},
		{[]string{"attack", "move_share"}, []float64{0.39, 1.01}, []float64{0.4, 0.5, 1}, ""},
	} {
		field := strings.Join(c.path, ".")
		says := field + " is "
		if c.says != "" {
			says = c.says
		}
		for _, v := range c.bad {
			_, err := Read(File, edit(t, v, c.path...), clips(t))
			if err == nil || !strings.Contains(err.Error(), File+": "+says) {
				t.Errorf("%s %v: got %v, want it refused with the field", field, v, err)
			}
		}
		for _, v := range c.good {
			if _, err := Read(File, edit(t, v, c.path...), clips(t)); err != nil {
				t.Errorf("%s %v: %v", field, v, err)
			}
		}
	}
	if n := countNumbers(t); n != 70 {
		t.Errorf("the file has %d numbers besides the version and the curve; this test checks 70: add the new ones", n)
	}
}

// The next step starts after slash down has landed (#243): with the clips
// parting early, a step_ms before the slash's hit (332) is refused, where
// the split alone would allow it.
func TestTheNextStepStartsAfterTheHit(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal(shipped(t), &doc); err != nil {
		t.Fatal(err)
	}
	combo := doc["combo"].(map[string]any)
	combo["split_ms"], combo["window_start_ms"], combo["step_ms"] = 300.0, 300.0, 320.0
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(File, b, clips(t)); err == nil || !strings.Contains(err.Error(), "combo.step_ms is 320") {
		t.Errorf("got %v, want step_ms refused", err)
	}
}

// countNumbers counts the file's numbers in sections, the curve left out.
func countNumbers(t *testing.T) int {
	var doc map[string]any
	if err := json.Unmarshal(shipped(t), &doc); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, sec := range doc {
		if m, ok := sec.(map[string]any); ok {
			for _, v := range m {
				if _, ok := v.(float64); ok {
					n++
				}
			}
		}
	}
	return n
}

func TestTheCurveNeverGoesBack(t *testing.T) {
	for _, c := range [][]any{
		{-0.1, 0.5, 0.7, 1}, {0.4, 0.5, 1.1, 1}, {0.4, -0.1, 0.7, 1}, {0.4, 0.5, 0.7, 1.2},
		{0.4, 0.9, 0.7, 0.5}, // y1 over y2: the step would go past its end and back
	} {
		_, err := Read(File, edit(t, c, "step", "curve"), clips(t))
		if err == nil || !strings.Contains(err.Error(), "step.curve is ") {
			t.Errorf("curve %v: got %v, want it refused", c, err)
		}
	}
	for _, c := range [][]any{{0, 0, 1, 1}, {0, 0, 0.58, 1}, {0.4, 0.5, 0.5, 0.5}} {
		if _, err := Read(File, edit(t, c, "step", "curve"), clips(t)); err != nil {
			t.Errorf("curve %v: %v", c, err)
		}
	}
}

func TestTheFileIsCheckedAgainstTheClipsInUse(t *testing.T) {
	c := clips(t)
	// A shorter slash (ends at 600) puts the shipped window's end (660)
	// past it.
	short := *c[Slash]
	short.Recover -= 0.06
	tuned := map[string]*pose.Action{}
	for k, v := range c {
		tuned[k] = v
	}
	tuned[Slash] = &short
	if _, err := Read(File, shipped(t), tuned); err == nil || !strings.Contains(err.Error(), "combo.window_end_ms is 660") {
		t.Errorf("got %v, want the window's end refused against the shorter slash", err)
	}
	tuned[Slash] = c[Slash]
	// The combo's first hit is the slash's.
	late := *c[ComboClip]
	late.Hit += 0.01
	tuned[ComboClip] = &late
	if _, err := Read(File, shipped(t), tuned); err == nil || !strings.Contains(err.Error(), "both must be the slash's 332 ms") {
		t.Errorf("got %v, want a combo that hits later than the slash refused", err)
	}
	// A combo that parts from the slash at 332 (the ease after its hit
	// differs) puts the split (410) after where they part.
	parts := *c[ComboClip]
	parts.Keys = append([]pose.Key(nil), parts.Keys...)
	for i := range parts.Keys {
		if parts.Keys[i].At == 0.332 {
			parts.Keys[i].Ease = pose.Linear
		}
	}
	tuned[ComboClip] = &parts
	if _, err := Read(File, shipped(t), tuned); err == nil || !strings.Contains(err.Error(), "combo.split_ms is 410: it is from 0 to where the clips part: the combo and the slash are the same up to 332 ms") {
		t.Errorf("got %v, want the split refused after where the clips part", err)
	}
	// A hit of the combo is a key of its clip.
	for _, path := range [][]string{{"combo", "slash_back_hit_ms"}, {"combo", "finisher_hit_ms"}} {
		tuned[ComboClip] = c[ComboClip]
		v := 833.0
		if path[1] == "finisher_hit_ms" {
			v = 1471 // 1 ms after a key
		}
		_, err := Read(File, edit(t, v, path...), tuned)
		if err == nil || !strings.Contains(err.Error(), strings.Join(path, ".")+" is ") || !strings.Contains(err.Error(), "the moment of a key") {
			t.Errorf("%v at %v: got %v, want it refused off the clip's keys", path, v, err)
		}
	}
	delete(tuned, Slam)
	if _, err := Read(File, shipped(t), tuned); err == nil || !strings.Contains(err.Error(), `no "slam" blow`) {
		t.Errorf("got %v, want the missing slam named", err)
	}
}

// The aim block goes to the animator whole, field for field.
func TestTheAimLimitsAreTheAimBlock(t *testing.T) {
	want := pose.AimLimits{
		ChestDeg: 60, NeckDeg: 30, StandStartDeg: 45, StandStopDeg: 20, HipDegS: 360,
		UpperDegS: 540, UpperSmoothMS: 80, BlowTurnMS: 100,
	}
	if got := MustBuiltIn().AimLimits(); got != want {
		t.Errorf("aim %+v, want %+v", got, want)
	}
}

// The locomotion block goes to the animator whole, field for field.
func TestTheLeansAreTheLocomotionBlock(t *testing.T) {
	want := pose.Leans{
		StartDeg: 6, StopDeg: 4, SideDeg: 5,
		BuildMS: 120, EaseMS: 200, StopMS: 150, StopSettleMS: 200,
		CombatRunDeg: 4, LandSettleMS: 160, RollSettleMS: 150, RollKneeDeg: 8,
	}
	if got := MustBuiltIn().Leans(); got != want {
		t.Errorf("leans %+v, want %+v", got, want)
	}
}
