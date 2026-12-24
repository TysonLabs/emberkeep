package main

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// comboFrame is the frame time of the combo tests: 1 ms, so every edge
// of a window is met exactly.
const comboFrame = 0.001

// comboGame is a fighter in fighting mode, third person, on the ground,
// that keeps what it tells the server.
func comboGame(t *testing.T) (*game, *[]proto.Request) {
	t.Helper()
	was := models
	models = figure.Shapes()
	t.Cleanup(func() { models = was })
	g := fighter()
	asked := &[]proto.Request{}
	g.link = linkFunc(func(r proto.Request) { *asked = append(*asked, r) })
	g.mode = fighting
	g.third = true
	g.tick(physics.Input{}) // on the ground
	return g, asked
}

// play lets ms milliseconds of frames go by.
func (g *game) play(ms int) {
	for i := 0; i < ms; i++ {
		g.animate(comboFrame)
	}
}

// strikes gives the Strikes a game told the server.
func strikes(asked []proto.Request) []proto.Strike {
	var out []proto.Strike
	for _, r := range asked {
		if s, ok := r.(proto.Strike); ok {
			out = append(out, s)
		}
	}
	return out
}

// playTo plays frames until the blow going is ms milliseconds in, by its
// own clock: a slam's hit holds the body a moment (hit-stop), so its clock
// runs behind the frames.
// It stops when that blow ends.
func (g *game) playTo(ms float64) {
	going := acting(g)
	for i := 0; i < 5000; i++ {
		act, _, _, since := g.anim.Acting()
		if act == nil || act != going || since*1000 >= ms-1e-6 {
			return
		}
		g.animate(comboFrame)
	}
}

// playOut plays frames until no blow is going, and n frames more.
func (g *game) playOut(n int) {
	for i := 0; i < 5000 && acting(g) != nil; i++ {
		g.animate(comboFrame)
	}
	g.play(n)
}

func acting(g *game) *pose.Action {
	act, _, _, _ := g.anim.Acting()
	return act
}

// actName gives the name of the action going, for a message.
func actName(g *game) string {
	if a := acting(g); a != nil {
		return a.Name
	}
	return "nothing"
}

// stepsTold gives the combo step and time of each Strike.
func stepsTold(asked []proto.Request) [][2]int {
	var out [][2]int
	for _, s := range strikes(asked) {
		out = append(out, [2]int{s.Combo, s.At})
	}
	return out
}

// The one-button combo (#235, #243): a click from 260 ms of slash down
// (the buffer before the 400 ms window) to 660 ms continues the combo:
// slash up starts at 500 ms of the combo, or at the click if it is later,
// on the clip of the combo broken after hit 2 until a click continues it.
// A click before 260 ms is dropped. With no click the slash ends at 660
// ms and the body returns to Ready.
func TestTheAttackButtonChainsTheCombo(t *testing.T) {
	for _, c := range []struct {
		clickMS int
		chains  bool
		at      int // where slash up starts on the combo's clock
		clip    *pose.Action
	}{
		{259, false, 0, nil}, {260, true, 500, pose.ComboBroken}, {409, true, 500, pose.ComboBroken}, {410, true, 500, pose.ComboBroken},
		{411, true, 500, pose.ComboBroken}, {499, true, 500, pose.ComboBroken}, {500, true, 500, pose.ComboBroken},
		{600, true, 600, pose.ComboBroken}, {659, true, 659, pose.ComboBroken},
	} {
		g, asked := comboGame(t)
		g.click()
		g.play(c.clickMS)
		g.click()
		g.play(661 - c.clickMS)
		got := stepsTold(*asked)
		if !c.chains {
			if len(got) != 1 || acting(g) != nil {
				t.Errorf("click at %d ms: %d strikes, body does %v; want the slash alone, then Ready", c.clickMS, len(got), actName(g))
			}
			continue
		}
		if !slices.Equal(got, [][2]int{{0, 0}, {combat.StepSlashBack, c.at}}) || acting(g) != c.clip || g.step != combat.StepSlashBack {
			t.Errorf("click at %d ms: strikes %v, body does %v at step %d; want slash up at %d ms", c.clickMS, got, actName(g), g.step, c.at)
		}
	}
}

// Slash up's window is the same from its step's start, 500 ms: a click
// from 760 to 1160 ms of the combo continues to the finisher, which
// starts at 1000 ms or at the click. One before 760 is dropped, and the
// combo breaks after hit 2: the body plays the combo broken to its end at
// 1160 ms.
func TestSlashUpChainsTheFinisher(t *testing.T) {
	for _, c := range []struct {
		clickMS int
		chains  bool
		at      int
	}{
		{759, false, 0}, {760, true, 1000}, {909, true, 1000}, {910, true, 1000}, {911, true, 1000},
		{1000, true, 1000}, {1100, true, 1100}, {1159, true, 1159},
	} {
		g, asked := comboGame(t)
		g.click()
		g.play(300)
		g.click()
		g.play(c.clickMS - 300)
		g.click()
		g.play(1161 - c.clickMS)
		got := stepsTold(*asked)
		if !c.chains {
			if !slices.Equal(got, [][2]int{{0, 0}, {1, 500}}) || acting(g) != nil {
				t.Errorf("click at %d ms: strikes %v, body does %v; want two blows, then Ready", c.clickMS, got, actName(g))
			}
			continue
		}
		if !slices.Equal(got, [][2]int{{0, 0}, {1, 500}, {combat.StepFinisher, c.at}}) || acting(g) != pose.Combo || g.step != combat.StepFinisher {
			t.Errorf("click at %d ms: strikes %v, body does %v at step %d; want the finisher at %d ms", c.clickMS, got, actName(g), g.step, c.at)
		}
	}
}

// The body is on the combo's clip from the click that continues it, and
// on the slash or the combo broken when no click comes (#243). A click by
// the split changes the clip with no seam: the pose is the same as with
// no click up to the split, and the same as with an earlier click after
// it. A late click blends: no jump at the click, and the pose of an
// on-time click once crossfade_ms has gone by.
func TestTheBodyFollowsTheTrack(t *testing.T) {
	// played gives the pose of a game, clicked at each time, every ms to
	// the end.
	played := func(clicks ...int) (poses [][]float64, acts []*pose.Action) {
		g, _ := comboGame(t)
		g.click()
		for ms := 0; ms < 1300; ms++ {
			if slices.Contains(clicks, ms) {
				g.click()
			}
			g.play(1)
			poses, acts = append(poses, poseValues(g.anim.Pose())), append(acts, acting(g))
		}
		return poses, acts
	}
	none, noneActs := played()
	early, earlyActs := played(260)
	onTime, _ := played(300)
	late, _ := played(450)
	both, bothActs := played(300, 800)
	for ms := 0; ms < 410; ms++ {
		if d := maxDiff(onTime[ms], none[ms]); d > 1e-9 {
			t.Fatalf("at %d ms, before the split, a click at 300 ms changed the pose by %v", ms, d)
		}
	}
	if maxDiff(onTime[450], none[450]) < 1e-3 || maxDiff(onTime[450], early[450]) > 1e-9 {
		t.Error("at 450 ms a click at 300 ms is not on the combo's pose")
	}
	if noneActs[450] != pose.Slash || earlyActs[450] != pose.Combo || earlyActs[950] != pose.ComboBroken || bothActs[950] != pose.Combo {
		t.Errorf("the clips are %s, %s, %s, %s; want slash, combo, combo-broken, combo",
			noneActs[450].Name, earlyActs[450].Name, earlyActs[950].Name, bothActs[950].Name)
	}
	if maxDiff(both[950], early[950]) < 1e-3 {
		t.Error("at 950 ms a click at 800 ms is not on the combo's pose")
	}
	// The late click: the frame of the click moves no more than the
	// frames around it, and after the blend the pose is the combo's.
	worst := 0.0
	for ms := 440; ms < 460; ms++ {
		if ms != 450 {
			worst = math.Max(worst, maxDiff(late[ms], late[ms-1]))
		}
	}
	if d := maxDiff(late[450], late[449]); d > 2*worst+1e-3 {
		t.Errorf("the late click moved a joint %v rad in a ms; the frames around it at most %v", d, worst)
	}
	after := 450 + int(fluidity.Tuned().Combo.CrossfadeMS) + 1
	if d := maxDiff(late[after], onTime[after]); d > 1e-9 {
		t.Errorf("after the blend the pose differs from an on-time click's by %v", d)
	}
}

// poseValues gives every number of a pose, in order.
func poseValues(p pose.Pose) []float64 {
	var out []float64
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Float64:
			out = append(out, v.Float())
		case reflect.Array, reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					walk(v.Field(i))
				}
			}
		}
	}
	walk(reflect.ValueOf(p))
	return out
}

func maxDiff(a, b []float64) float64 {
	d := 0.0
	for i := range a {
		d = math.Max(d, math.Abs(a[i]-b[i]))
	}
	return d
}

// After a break, and after the finisher, the next attack is slash down
// (#243).
func TestTheNextAttackIsSlashDown(t *testing.T) {
	for _, c := range []struct {
		name   string
		clicks []int
		end    int
	}{
		{"break after hit 1", nil, 661},
		{"break after hit 2", []int{300}, 1161},
		{"after the finisher", []int{300, 800}, 1881},
	} {
		g, asked := comboGame(t)
		g.click()
		was := 0
		for _, ms := range c.clicks {
			g.play(ms - was)
			g.click()
			was = ms
		}
		g.play(c.end - was)
		if acting(g) != nil {
			t.Fatalf("%s: the body does %v at %d ms", c.name, actName(g), c.end)
		}
		g.click()
		got := strikes(*asked)
		if last := got[len(got)-1]; len(got) != len(c.clicks)+2 || last.Combo != combat.StepSlash || last.At != 0 || acting(g) != pose.Slash {
			t.Errorf("%s: strikes %+v, body does %v; want slash down", c.name, got, actName(g))
		}
	}
	// A click in the finisher's last 140 ms is the next-blow buffer's: it
	// starts slash down as the finisher ends.
	g, asked := comboGame(t)
	g.click()
	g.play(300)
	g.click()
	g.play(500)
	g.click()
	g.play(1000)
	g.click()
	g.play(81)
	if got := stepsTold(*asked); !slices.Equal(got, [][2]int{{0, 0}, {1, 500}, {2, 1000}, {0, 0}}) || acting(g) != pose.Slash {
		t.Errorf("a click at 1800 ms: strikes %v, body %v", got, actName(g))
	}
}

// The combo's steps land their hits at 332, 832 and 1410 ms (#243): the
// game's own hit, that the server also lands.
func TestTheGameLandsEachStepsHit(t *testing.T) {
	g, _ := comboGame(t)
	g.click()
	var hits []float64
	was := 0.0
	for ms := 0; ms < 1900 && acting(g) != nil; ms++ {
		if ms == 300 || ms == 800 {
			g.click()
		}
		g.animate(comboFrame)
		if _, _, _, since := g.anim.Acting(); was < g.blowHit && since >= g.blowHit {
			hits = append(hits, float64(ms+1))
		}
		_, _, _, was = g.anim.Acting()
	}
	want := []float64{332, 832, 1410}
	if len(hits) != 3 {
		t.Fatalf("the hits came at %v ms", hits)
	}
	for i := range hits {
		if math.Abs(hits[i]-want[i]) > 1 { // frames add up to a ms off
			t.Errorf("the hits came at %v ms, want %v", hits, want)
		}
	}
}

// First person plays the combo as third person does (#243): the same
// clips, the same steps.
func TestFirstPersonPlaysTheCombo(t *testing.T) {
	g, asked := comboGame(t)
	g.third = false
	g.click()
	g.play(300)
	g.click()
	g.play(361)
	if got := stepsTold(*asked); !slices.Equal(got, [][2]int{{0, 0}, {1, 500}}) || acting(g) != pose.ComboBroken {
		t.Errorf("strikes %v, body does %v", got, actName(g))
	}
}

// What clears a kept click: a roll, being downed, leaving fighting mode
// and a late-recovery move cancel. The roll here is after the hit, so it
// cancels nothing; the click is dropped all the same.
func TestWhatClearsAKeptClick(t *testing.T) {
	for name, clear := range map[string]func(g *game){
		"roll":         func(g *game) { g.tick(physics.Input{Roll: true}) },
		"downed":       func(g *game) { g.spar = &sparring{downed: true} },
		"mode":         func(g *game) { g.changeMode(); g.changeMode() },
		"move cancel":  func(g *game) { g.moveCancel([2]float64{}); g.moveCancel([2]float64{1, 0}) },
		"put away (r)": nil,
	} {
		if clear == nil {
			continue
		}
		g, asked := comboGame(t)
		g.click()
		g.play(450)
		g.click()
		if kept, _ := g.chain.Kept(); !kept {
			t.Fatalf("%s: the click at 450 ms is not kept", name)
		}
		clear(g)
		g.play(1)
		g.spar = nil
		g.play(900)
		if got := strikes(*asked); len(got) != 1 {
			t.Errorf("%s: %d strikes, want the first alone: %+v", name, len(got), got)
		}
	}
}

// A roll before a step's hit cancels that step and the click kept for the
// next (#243): slash up before 832 ms, the finisher before 1410 ms. The
// server is told; the steps before stay landed.
func TestARollBeforeAStepsHitCancelsIt(t *testing.T) {
	for _, c := range []struct {
		name    string
		clicks  []int
		rollMS  int
		cancels bool
	}{
		{"slash up before its hit", []int{300}, 700, true},
		{"slash up with a click kept", []int{300, 780}, 800, true},
		{"slash up after its hit", []int{300, 840}, 850, false},
		{"the finisher before its hit", []int{300, 800}, 1300, true},
		{"the finisher after its hit", []int{300, 800}, 1420, false},
	} {
		g, asked := comboGame(t)
		g.click()
		was := 0
		for _, ms := range c.clicks {
			g.play(ms - was)
			g.click()
			was = ms
		}
		g.play(c.rollMS - was)
		n := len(strikes(*asked))
		g.tick(physics.Input{Roll: true})
		g.play(1200)
		if told := slices.Contains(*asked, proto.Request(proto.Roll{})); told != c.cancels {
			t.Errorf("%s: the server was told to cancel %v, want %v", c.name, told, c.cancels)
		}
		if got := len(strikes(*asked)); got != n {
			t.Errorf("%s: %d strikes after the roll, want %d", c.name, got, n)
		}
		if kept, _ := g.chain.Kept(); kept || acting(g) != nil {
			t.Errorf("%s: a click is kept, or the body does %v", c.name, actName(g))
		}
	}
}

// A roll before the hit cancels the blow and the click kept with it, and
// a cancelled slam still gets its wait back.
func TestARollBeforeTheHitCancelsTheBlowAndTheKeptClick(t *testing.T) {
	g, asked := comboGame(t)
	g.click()
	g.play(280)
	g.click() // kept: in the buffer
	g.tick(physics.Input{Roll: true})
	g.play(1000)
	if got := strikes(*asked); len(got) != 1 || !slices.Contains(*asked, proto.Request(proto.Roll{})) {
		t.Errorf("told %+v: want one strike and a Roll", *asked)
	}

	s, asked := comboGame(t)
	s.fight.Aim(1)
	s.click()
	s.play(200)
	s.click() // too early for the buffer: dropped
	s.tick(physics.Input{Roll: true})
	if left, _ := s.fight.Waiting(1); left != 0 {
		t.Errorf("the cancelled slam waits %v s", left)
	}
	if !slices.Contains(*asked, proto.Request(proto.Roll{})) {
		t.Error("the slam's cancel was not told")
	}
}

// A player cannot start a blow during a roll: a press then is dropped,
// and nothing starts when the roll ends.
func TestNoBlowDuringARoll(t *testing.T) {
	g, asked := comboGame(t)
	g.tick(physics.Input{Roll: true})
	g.click()
	for i := 0; i < 60; i++ {
		g.tick(physics.Input{})
		g.animate(1.0 / 60)
	}
	if got := strikes(*asked); len(got) != 0 || g.player.Rolling() != 0 {
		t.Errorf("a press during a roll made %d strikes", len(got))
	}
}

// The next-blow buffer: a press in the last 140 ms of the slam starts the
// next blow as the slam ends; an earlier one is dropped.
func TestTheNextBlowBufferStartsTheNextBlow(t *testing.T) {
	for _, c := range []struct {
		ms   int
		kept bool
	}{{659, false}, {660, true}} {
		g, asked := comboGame(t)
		g.fight.Aim(1)
		g.click()
		g.playTo(float64(c.ms))
		g.click()
		g.playTo(800)
		g.play(1)
		got := strikes(*asked)
		if c.kept != (len(got) == 2) || (c.kept && (got[1].Skill != 0 || got[1].Combo != 0 || acting(g) != pose.Slash)) {
			t.Errorf("press at %d ms of the slam: strikes %+v", c.ms, got)
		}
	}
}

// Another game may still be drawing the old blow when a next-blow-buffer
// event arrives. The accepted new blow replaces that stale animation; it
// must not be silently lost because Animator.Start found an action going.
func TestAnotherPlayerShowsABufferedSkillWhenTheirOldBlowLooksGoing(t *testing.T) {
	g := fighter()
	o := &other{fighting: true}
	g.others = map[int]*other{2: o}
	g.hear([]proto.Event{proto.Blow{Who: 2, Skill: 0, Combo: combat.StepSlash, Seed: 1}})
	o.anim.Advance(pose.Input{Ground: true, Ready: true}, 0.2)
	g.hear([]proto.Event{proto.Blow{Who: 2, Skill: 1, Combo: combat.StepSlash, Seed: 2}})
	if act, _, _, _ := o.anim.Acting(); act != pose.Slam || o.skill != 1 || o.seed != 2 {
		t.Errorf("the buffered skill is shown as %v, skill %d, seed %d", act, o.skill, o.seed)
	}
}

// Spin Slash's clip reaches nothing itself: its hit is the skill's circle.
// It is still a blow, so a click in its next-blow buffer starts the basic
// attack when the spin ends, as it did when the skill played slash.
func TestSpinSlashKeepsANextBlowPress(t *testing.T) {
	g, asked := comboGame(t)
	g.progress.Character.Weapons[progress.SwordShield].Level = 6
	g.progress.Character.Loadout[progress.SwordShield] = [progress.BarSlots]uint8{6}
	spin := placeOf(t, g.fight.Weapon(), "spin_slash")
	g.tryAim(spin) // a self skill starts at once
	if acting(g) != pose.Spin {
		t.Fatalf("Spin Slash plays %v", acting(g))
	}
	g.playTo((pose.Spin.Length() - 0.01) * 1000)
	g.click()
	g.play(20)
	if got := strikes(*asked); len(got) != 2 || got[0].Skill != spin || got[1].Skill != 0 || acting(g) != pose.Slash {
		t.Errorf("after a buffered click, Strikes are %+v and the body plays %v; want Spin Slash then the basic slash", got, acting(g))
	}
}

// The late-recovery cancel (#235): from 420 ms of the slash and 460 ms
// of the slam, a movement input that starts moving ends the blow; before
// that it does not. A roll in the window ends it too, once the roll has
// taken it over, and does not undo the hit.
func TestTheLateRecoveryCancelEdges(t *testing.T) {
	for _, c := range []struct {
		skill, ms int
		cancels   bool
	}{{0, 419, false}, {0, 420, true}, {1, 459, false}, {1, 460, true}} {
		g, _ := comboGame(t)
		if c.skill == 1 {
			g.fight.Aim(1)
		}
		g.click()
		g.playTo(float64(c.ms))
		g.moveCancel([2]float64{})
		g.moveCancel([2]float64{0, 1})
		if ended := acting(g) == nil; ended != c.cancels {
			t.Errorf("skill %d, move at %d ms: ended %v, want %v", c.skill, c.ms, ended, c.cancels)
		}
		// Holding the same key does not cancel later.
		if !c.cancels {
			g.play(30)
			g.moveCancel([2]float64{0, 1})
			if acting(g) == nil {
				t.Errorf("skill %d: a held key cancelled", c.skill)
			}
		}
	}
	// Slash up's window opens 420 ms after its step's start, at 920 ms
	// of the combo; the finisher's 98 ms after its hit, at 1508 ms.
	for _, c := range []struct {
		clicks  []int
		ms      int
		cancels bool
	}{
		{[]int{300}, 919, false}, {[]int{300}, 920, true}, {[]int{300}, 1159, true},
		{[]int{300, 800}, 1507, false}, {[]int{300, 800}, 1508, true}, {[]int{300, 800}, 1879, true},
	} {
		g, _ := comboGame(t)
		g.click()
		was := 0
		for _, ms := range c.clicks {
			g.play(ms - was)
			g.click()
			was = ms
		}
		g.play(c.ms - was)
		g.moveCancel([2]float64{})
		g.moveCancel([2]float64{0, 1})
		if ended := acting(g) == nil; ended != c.cancels {
			t.Errorf("step %d, move at %d ms: ended %v, want %v", g.step, c.ms, ended, c.cancels)
		}
	}
	for _, c := range []struct {
		ms   int
		ends bool
	}{{419, false}, {420, true}} {
		g, asked := comboGame(t)
		g.click()
		g.play(c.ms)
		g.tick(physics.Input{Roll: true})
		g.play(100) // the roll takes the blow over
		if ended := acting(g) == nil; ended != c.ends {
			t.Errorf("roll at %d ms: the blow ended %v, want %v", c.ms, ended, c.ends)
		}
		if slices.Contains(*asked, proto.Request(proto.Roll{})) {
			t.Errorf("roll at %d ms, after the hit: the server was told to cancel", c.ms)
		}
	}
}

// With the features turned off in data, a slash, a slam, Ready and a roll
// play as before #235: clicks during a blow do nothing, a movement key
// ends nothing, and a roll cancels only before the hit.
func TestWithTheFeaturesOffNothingChanges(t *testing.T) {
	off := *fluidity.MustBuiltIn()
	off.Combo.Enabled = false
	off.Step.SlashBlocks, off.Step.SlashBackBlocks, off.Step.SlamBlocks, off.Step.FinisherBlocks = 0, 0, 0, 0
	off.Cancel.SlashOpenMS, off.Cancel.SlamOpenMS = pose.Slash.Length()*1000, pose.Slam.Length()*1000
	off.Cancel.FinisherOpenMS = pose.Combo.Length() * 1000
	off.Buffer.NextBlowMS = 0
	off.Aim.ChestMaxDeg, off.Aim.NeckMaxDeg = 0, 0
	off.Locomotion.LeanStartDeg, off.Locomotion.LeanStopDeg, off.Locomotion.LeanSideDeg, off.Locomotion.CombatRunLeanDeg = 0, 0, 0, 0
	fluidity.Use(&off)
	t.Cleanup(func() { fluidity.Use(nil) })

	for _, skill := range []int{0, 1} {
		g, asked := comboGame(t)
		if skill == 1 {
			g.fight.Aim(1)
		}
		act := pose.Slash
		if skill == 1 {
			act = pose.Slam
		}
		g.click()
		end := act.Length() * 1000
		for ms := 20.0; ms < end-1; ms += 20 {
			g.click()
			g.moveCancel([2]float64{float64(int(ms)%40) / 20, 0}) // keys on and off
			g.playTo(ms)
			if acting(g) != act {
				t.Fatalf("skill %d: at %v ms the body does %v", skill, ms, actName(g))
			}
		}
		g.playOut(50)
		if got := strikes(*asked); len(got) != 1 || got[0].Combo != 0 || acting(g) != nil {
			t.Errorf("skill %d: strikes %+v, body %v; want one blow, then Ready", skill, got, actName(g))
		}
		// A roll after the hit changes nothing and ends nothing early.
		if skill == 1 {
			g.fight.Refund(1)
			g.fight.Aim(1)
		}
		g.click()
		g.playTo(act.HitTime()*1000 + 50)
		g.tick(physics.Input{Roll: true})
		g.play(100)
		if acting(g) != act || slices.Contains(*asked, proto.Request(proto.Roll{})) {
			t.Errorf("skill %d: a roll after the hit ended the blow or was told", skill)
		}
	}
}

// serverLink is a game's link to a server in this program, with the
// server's time moved by hand.
type serverLink struct {
	s   *server.Server
	who int
}

func (l serverLink) Send(r proto.Request)  { l.s.Handle(l.who, r) }
func (l serverLink) Events() []proto.Event { return l.s.Events(l.who) }
func (l serverLink) Err() error            { return nil }
func (l serverLink) Close()                {}

// Two games agree on the combo through the server (#243): Ann goes
// through it to the finisher, the server passes each step and its time
// on, and Bob's game plays her combo on the same clip and clock.
func TestTwoGamesAgreeOnTheCombo(t *testing.T) {
	s, err := server.New(server.Config{Seed: 3, Capacity: 2, AllWeapons: true})
	if err != nil {
		t.Fatal(err)
	}
	ann, err := s.Join(proto.Hello{Version: proto.Version, Name: "Ann", Key: [32]byte{'a'}})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := s.Join(proto.Hello{Version: proto.Version, Name: "Bob", Key: [32]byte{'b'}})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := comboGame(t)
	a.link = serverLink{s, ann}
	b := fighter()
	b.link = serverLink{s, bob}
	old := me
	me = bob
	defer func() { me = old }()
	s.Events(ann)
	b.hear(s.Events(bob))
	a.tell(proto.Stance{Fighting: true})
	a.tell(proto.Moved{Pos: a.player.Pos, Yaw: 0.5, Aim: 0.5})
	b.hear(s.Events(bob))
	other := b.others[ann]
	if other == nil || other.aim != 0.5 {
		t.Fatalf("Bob's game sees Ann as %+v", other)
	}
	clicks := map[int]bool{0: true, 300: true, 850: true}
	for ms := 0; ms < 1300; ms++ {
		if clicks[ms] {
			a.click()
		}
		a.animate(comboFrame)
		s.Tick(comboFrame)
		b.hear(s.Events(bob))
		b.otherActs(other, pose.Input{Ground: true, Ready: true}, comboFrame, func() *figure.Figure { return nil })
		// Bob's game is told of a step as it starts: before that it plays
		// the step as one no press has continued (the combo broken), the
		// same pose as Ann's up to the split.
		if want := map[int]*pose.Action{700: pose.ComboBroken, 1200: pose.Combo}[ms]; want != nil {
			act, _, _, since := other.anim.Acting()
			_, _, _, mine := a.anim.Acting()
			if act != want || acting(a) != want || math.Abs(since-mine) > 0.003 || other.step != a.step {
				t.Errorf("at %d ms Ann's game plays %s at %v s step %d; Bob's game plays %v at %v s step %d for her; want %s",
					ms, actName(a), mine, a.step, act.Name, since, other.step, want.Name)
			}
		}
	}
}
