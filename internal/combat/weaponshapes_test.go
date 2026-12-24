package combat

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// testPart is a weapon's own part, as a weapon's file makes one.
type testPart struct {
	Harm int `json:"harm"`
}

func (p testPart) Check(at string) error {
	if p.Harm < 1 {
		return fmt.Errorf("%s: harm %d", at, p.Harm)
	}
	return nil
}

func (p testPart) Scaled(harm, _ func(int) int) Part { p.Harm = harm(p.Harm); return p }

var _ = OwnPart("test_part", testPart{})

const aFan = `"harm":10,"fan":{"reach_blocks":4,"arc_deg":140}`

// Every shape two of the later weapons share is read from the data, by the
// names the storyboards give their skills.
func TestTheShapesAreRead(t *testing.T) {
	for name, fields := range map[string]string{
		"Sweep":             aFan,
		"Round and Round":   `"harm":6,"self":true,"around":{"radius_blocks":3},"held":{"most_s":3,"every_s":0.5,"walk_share":0.6}`,
		"Louder, Louder!":   `"harm":6,"self":true,"around":{"radius_blocks":3},"held":{"most_s":4,"every_s":0.5,"walk_share":0.4,"grow_blocks":0.7,"grow_to_blocks":8}`,
		"Pinwheel":          aFan + `,"held":{"most_s":3,"every_s":0.4,"walk_share":0.5,"shots":{"does":"stop"}}`,
		"Bouncy Ball":       `"harm":10,"skips":{"count":3,"apart_blocks":3,"every_s":0.3,"radius_blocks":1.5}`,
		"Hop, Hop, Hop":     `"harm":10,"skips":{"count":3,"apart_blocks":3,"every_s":0.3,"radius_blocks":1.5,"seeks":true}`,
		"Hopscotch":         `"harm":10,"skips":{"count":3,"apart_blocks":3,"every_s":0.3,"radius_blocks":1.5},"move":{"blocks":9,"seconds":0.9}`,
		"Cold Snap":         `"harm":10,"self":true,"around":{"radius_blocks":4},"stop_s":1.5`,
		"The Other Boot":    `"knock_blocks":3,` + aShot + `}`,
		"Tent Pegs":         `"stop_s":1.5,` + aShot + `}`,
		"You're It":         `"mark":{"seconds":2,"harm":12,"radius_blocks":3},` + aShot + `}`,
		"Calling Card":      `"harm":10,"mark":{"seconds":4,"harm":12,"friend_hit":true}`,
		"Stamp":             `"harm":10,"sets_off":true`,
		"One More Thing":    `"harm":12,"move":{"blocks":7,"seconds":0.3,"width_blocks":1.5},"again":{"within_s":2,"change":{"harm":9}}`,
		"Forgot My Hat":     `"self":true,"move":{"blocks":6,"seconds":0.3,"back":true},"again":{"within_s":3,"change":{"move":{"back":null,"blocks":16,"to":"home"}}}`,
		"Shake It":          aSpot + `,"slow":0.4},"again":{"within_s":4,"change":{"spot":null,"harm":5,"around":{"radius_blocks":4},"toss_blocks":2,"self":true}}`,
		"Blink":             `"move":{"blocks":8,"seconds":0.2}`,
		"Sky Drop":          `"harm":24,"around":{"radius_blocks":3},"move":{"blocks":12,"seconds":0.6,"up_blocks":4,"to":"aim"}`,
		"First to Blink":    `"harm":40,"move":{"blocks":14,"seconds":0.3,"width_blocks":3}`,
		"Everything":        `"clip":"cast","harm":5,"spot":{"fan":{"reach_blocks":8,"arc_deg":60},"heal":0,"seconds":2,"every_seconds":0.25}`,
		"Ring Fence":        `"clip":"cast","self":true,"raise":{"ring":true,"radius_blocks":2.5,"depth_blocks":1,"height_blocks":2,"seconds":3}`,
		"Walking Fence":     `"clip":"cast","harm":5,"raise":{"ahead_blocks":2,"width_blocks":5,"depth_blocks":1,"height_blocks":2,"seconds":4,"walks":{"blocks_s":2,"blocks":5}}`,
		"Forgot Something":  `"move":{"blocks":8,"seconds":0.2,"trap":{"harm":12,"radius_blocks":1,"seconds":8}}`,
		"Jack-in-the-Box":   aShot + `,"trap":{"harm":18,"blast_blocks":2.5,"knock_blocks":2,"radius_blocks":2.5,"seconds":10}}`,
		"Whoops-a-Daisy":    `"toss_blocks":2,` + aSpot + `,"first_harm":8,"slow":0.5}`,
		"Sunny Side Up":     `"harm":10,"wander_s":2`,
		"a part of its own": `"harm":10,"own":{"test_part":{"harm":4}}`,
	} {
		if _, err := partSkill(t, fields); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A file that breaks a shape's rules is refused, with words that say what.
func TestBadShapesAreRefused(t *testing.T) {
	healing := strings.Replace(aSpot, `"heal":0`, `"heal":4`, 1)
	for name, c := range map[string]struct{ fields, want string }{
		"a fan on a shot":        {`"fan":{"reach_blocks":4,"arc_deg":140},` + aShot + `}`, "fan"},
		"a fan too long":         {`"harm":10,"fan":{"reach_blocks":40,"arc_deg":140}`, "reach_blocks"},
		"a healing spot stops":   {`"stop_s":1,` + healing + `}`, "rule 9"},
		"a mending shot marks":   {`"mark":{"seconds":2,"harm":5},` + aMend + `,"mend":5}`, "rule 9"},
		"stop 0":                 {`"harm":10,"stop_s":0`, "stop_s"},
		"a mark that does none":  {`"harm":10,"mark":{"seconds":2}`, "harm 0"},
		"one skip":               {`"harm":10,"skips":{"count":1,"apart_blocks":3,"every_s":0.3,"radius_blocks":1.5}`, "count 1"},
		"held for ever":          {aFan + `,"held":{"most_s":60,"every_s":0.5,"walk_share":0.6}`, "most_s"},
		"held shot":              {`"held":{"most_s":3,"every_s":0.5,"walk_share":0.6},` + aShot + `}`, "held"},
		"grows to nowhere":       {aFan + `,"held":{"most_s":3,"every_s":0.5,"walk_share":0.6,"grow_blocks":1}`, "go together"},
		"a third press":          {`"harm":10,"again":{"within_s":3,"change":{"again":{"within_s":3,"change":{"harm":4}}}}`, "no third"},
		"again changes nothing":  {`"harm":10,"again":{"within_s":3,"change":{"harm":10}}`, "changes nothing"},
		"a move to the moon":     {`"move":{"blocks":8,"seconds":0.2,"to":"moon"}`, "to \"moon\""},
		"a move too long":        {`"move":{"blocks":30,"seconds":0.2}`, "2 to 16"},
		"a fan spot with radius": {`"clip":"cast","harm":5,"spot":{"fan":{"reach_blocks":8,"arc_deg":60},"radius_blocks":3,"heal":0,"seconds":2,"every_seconds":0.25}`, "no at_self"},
		"a ring that is aimed":   {`"clip":"cast","raise":{"ring":true,"radius_blocks":2.5,"depth_blocks":1,"height_blocks":2,"seconds":3}`, "ring stands round"},
		"a pillar that walks":    {`"clip":"cast","raise":{"ahead_blocks":2,"radius_blocks":1.5,"height_blocks":2,"seconds":4,"walks":{"blocks_s":2,"blocks":5}}`, "for a wall"},
		"an empty parcel":        {`"move":{"blocks":8,"seconds":0.2,"trap":{"radius_blocks":1,"seconds":8}}`, "pin_s"},
		"no such own part":       {`"harm":10,"own":{"nobodys":{}}`, "no such part"},
		"a bad own part":         {`"harm":10,"own":{"test_part":{"harm":0}}`, "own.test_part: harm 0"},
		"an own part's field":    {`"harm":10,"own":{"test_part":{"harm":1,"x":2}}`, "x"},
	} {
		if _, err := partSkill(t, c.fields); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

// Levels and gear reach the harm in the shapes and in a weapon's own part,
// and leave the weapon's own skill as it was.
func TestLevelsReachTheShapes(t *testing.T) {
	s, err := partSkill(t, `"harm":10,"mark":{"seconds":2,"harm":12},"own":{"test_part":{"harm":4}},"move":{"blocks":8,"seconds":0.2,"width_blocks":2,"trap":{"harm":6,"radius_blocks":1,"seconds":8}}`)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second time shows that the first changed nothing
		got := Levelled(s, 2, 1)
		own, ok := Own[testPart](got)
		if got.Harm != 20 || got.Mark.Harm != 24 || !ok || own.Harm != 8 || got.Move.Trap.Harm != 12 {
			t.Errorf("levelled: harm %d, mark %d, own %+v, parcel %d", got.Harm, got.Mark.Harm, own, got.Move.Trap.Harm)
		}
	}
}

// A basic attack's later blows are the basic with their changes, at the
// combo's steps, and clicks soon after each other go through them.
func TestABasicAttackOfSeveralBlows(t *testing.T) {
	w, err := changedWeapon(t, progress.EmberCenser, func(w map[string]any) {
		b := w["basic"].(map[string]any)
		delete(b, "shot")
		b["harm"], b["fan"] = 9, map[string]any{"reach_blocks": 4, "arc_deg": 90}
		w["combo"] = []any{map[string]any{"clip": "slash"}, map[string]any{"harm": 14, "fan": map[string]any{"reach_blocks": 6}}}
	})
	if err != nil {
		t.Fatal(err)
	}
	last := w.Blow(0, StepFinisher, nil)
	if len(w.Steps) != 2 || last == nil || last.Harm != 14 || last.Fan.Reach != 6 || math.Abs(last.Fan.Arc-math.Pi/2) > 1e-9 || w.Blow(1, StepSlashBack, nil) != nil {
		t.Fatalf("steps %+v", w.Steps)
	}
	if a := last.Shape(); a.Reach != 6 || !a.Hits(6, 4, 3.9) || a.Hits(6, 3, 4) {
		t.Errorf("its ground is %+v, want a fan of 45° to each side", a)
	}
	var f Fighter
	f.Hold(w)
	var got []int
	for _, since := range []float64{9, 0.1, 0.1, 0.1, 0.1, ComboGap + 0.1} {
		step, s := f.NextStep(since)
		if s == nil {
			t.Fatal("no blow")
		}
		got = append(got, step)
	}
	if want := []int{0, 1, 2, 0, 1, 0}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the clicks did blows %v, want %v", got, want)
	}
}

// A second press does the changed skill once, in its time, while the skill
// waits.
func TestASecondPress(t *testing.T) {
	s, err := partSkill(t, `"harm":12,"self":true,"around":{"radius_blocks":3},"again":{"within_s":2,"change":{"harm":9}}`)
	if err != nil {
		t.Fatal(err)
	}
	var f Fighter
	f.Hold(&Weapon{Skills: []Skill{*s}})
	first, _ := f.UseSkill(1, true)
	second, n := f.UseSkill(1, true)
	if first == nil || second == nil || n != 1 || first.Harm != 12 || second.Harm != 9 {
		t.Fatalf("first %+v, second %+v", first, second)
	}
	if third, _ := f.UseSkill(1, true); third != nil {
		t.Error("a third press did something")
	}
	f.Advance(10)
	f.UseSkill(1, true)
	f.Advance(s.Act.HitTime() + 2.1)
	if late, _ := f.UseSkill(1, true); late != nil {
		t.Error("a press too late did something")
	}
}

// A held skill that grows is bigger at each turn, up to its most.
func TestAHeldSkillGrows(t *testing.T) {
	s, err := partSkill(t, `"harm":6,"self":true,"around":{"radius_blocks":3},"held":{"most_s":4,"every_s":0.5,"walk_share":0.4,"grow_blocks":1,"grow_to_blocks":5}`)
	if err != nil {
		t.Fatal(err)
	}
	if n := s.Held.Turns(); n != 9 {
		t.Errorf("%d turns, want 9", n)
	}
	for turn, want := range []float64{3, 4, 5, 5} {
		if got := s.Grown(turn).Around; got != want {
			t.Errorf("turn %d: %v blocks, want %v", turn, got, want)
		}
	}
}

// A move to a place goes there and no farther than its blocks.
func TestAMoveToAPlace(t *testing.T) {
	m := &Move{Blocks: 6, Seconds: 0.4, To: ToAim}
	near, yaw := m.Toward([3]float64{1, 0, 1}, [3]float64{1, 0, 4}, 0)
	if near.Blocks != 3 || math.Abs(yaw-math.Pi/2) > 1e-9 {
		t.Errorf("%v blocks, yaw %v", near.Blocks, yaw)
	}
	if far, _ := m.Toward([3]float64{}, [3]float64{90, 0, 0}, 0); far.Blocks != 6 || m.Blocks != 6 {
		t.Errorf("%v blocks, want its 6", far.Blocks)
	}
}
