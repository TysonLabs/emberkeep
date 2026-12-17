package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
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

// The one-button combo (#235): a click from 260 ms of the slash (the
// buffer before the 400 ms window) to its end starts slash-back as the
// slash ends; a click before 260 ms is dropped. slash-back chains back
// into the slash the same way. With no click each blow ends and the body
// returns to Ready.
func TestTheAttackButtonChainsTheCombo(t *testing.T) {
	for _, c := range []struct {
		clickMS int
		chains  bool
	}{
		{259, false}, {260, true}, {399, true}, {400, true}, {659, true},
	} {
		g, asked := comboGame(t)
		g.click()
		g.play(c.clickMS)
		g.click()
		g.play(661 - c.clickMS)
		got := strikes(*asked)
		if !c.chains {
			if len(got) != 1 || acting(g) != nil {
				t.Errorf("click at %d ms: %d strikes, body does %v; want the slash alone, then Ready", c.clickMS, len(got), acting(g))
			}
			continue
		}
		if len(got) != 2 || got[1].Skill != 0 || got[1].Combo != combat.StepSlashBack || acting(g) != pose.SlashBack {
			t.Fatalf("click at %d ms: strikes %+v, body does %v; want slash-back", c.clickMS, got, acting(g))
		}
		// slash-back chains into the slash.
		g.play(300)
		g.click()
		g.play(361)
		got = strikes(*asked)
		if len(got) != 3 || got[2].Combo != combat.StepSlash || acting(g) != pose.Slash {
			t.Errorf("after slash-back: strikes %+v, body does %v; want the slash", got, acting(g))
		}
	}
}

// A click at the slash's end, once it has ended, starts a new slash: the
// combo's first step.
func TestAClickAfterTheEndStartsANewSlash(t *testing.T) {
	g, asked := comboGame(t)
	g.click()
	g.play(661)
	g.click()
	if got := strikes(*asked); len(got) != 2 || got[1].Combo != combat.StepSlash || acting(g) != pose.Slash {
		t.Errorf("strikes %+v, body %v", got, acting(g))
	}
}

func TestOnlyOneClickIsKeptForTheCombo(t *testing.T) {
	g, asked := comboGame(t)
	g.click()
	g.play(300)
	for i := 0; i < 5; i++ {
		g.click()
		g.play(50)
	}
	g.play(800)
	if got := strikes(*asked); len(got) != 2 {
		t.Errorf("five clicks in the window made %d strikes, want 2: %+v", len(got), got)
	}
}

// A kept press chooses its blow when it is pressed. Changing the aimed
// skill while it waits must not replace a queued combo blow or a queued
// slam with the newly selected blow.
func TestAKeptPressKeepsTheBlowItChose(t *testing.T) {
	g, asked := comboGame(t)
	g.click()
	g.play(300)
	g.click() // queues slash-back
	g.fight.Aim(1)
	g.play(361)
	got := strikes(*asked)
	if len(got) != 2 || got[1].Skill != 0 || got[1].Combo != combat.StepSlashBack || acting(g) != pose.SlashBack {
		t.Fatalf("aiming after the kept combo press started %+v with body %v", got, acting(g))
	}

	s, asked := comboGame(t)
	s.click()
	s.play(520)
	s.fight.Aim(1)
	s.click()      // queues the slam
	s.fight.Aim(1) // puts the aim away while the press waits
	s.play(141)
	got = strikes(*asked)
	if len(got) != 2 || got[1].Skill != 1 || got[1].Combo != combat.StepSlash || acting(s) != pose.Slam {
		t.Errorf("putting aim away after the kept slam press started %+v with body %v", got, acting(s))
	}
}

// First person has no slash-back clip yet: the body replays the slash,
// and the server is told slash-back all the same.
func TestFirstPersonReplaysTheSlash(t *testing.T) {
	g, asked := comboGame(t)
	g.third = false
	g.click()
	g.play(300)
	g.click()
	g.play(361)
	got := strikes(*asked)
	if len(got) != 2 || got[1].Combo != combat.StepSlashBack || acting(g) != pose.Slash {
		t.Errorf("strikes %+v, body does %v", got, acting(g))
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
	off.Step.SlashBlocks, off.Step.SlashBackBlocks, off.Step.SlamBlocks = 0, 0, 0
	off.Cancel.SlashOpenMS, off.Cancel.SlamOpenMS = pose.Slash.Length()*1000, pose.Slam.Length()*1000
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
				t.Fatalf("skill %d: at %v ms the body does %v", skill, ms, acting(g))
			}
		}
		g.playOut(50)
		if got := strikes(*asked); len(got) != 1 || got[0].Combo != 0 || acting(g) != nil {
			t.Errorf("skill %d: strikes %+v, body %v; want one blow, then Ready", skill, got, acting(g))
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

// Two games agree on slash-back through the server: Ann chains the combo,
// the server passes the combo step on, and Bob's game plays slash-back for
// her.
func TestTwoGamesAgreeOnSlashBack(t *testing.T) {
	s, err := server.New(server.Config{Seed: 3, Capacity: 2})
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
	a.click()
	a.play(300)
	a.click()
	for i := 0; i < 400; i++ {
		a.animate(comboFrame)
		s.Tick(comboFrame)
		b.hear(s.Events(bob))
		b.otherActs(other, pose.Input{Ground: true, Ready: true}, comboFrame, func() *figure.Figure { return nil })
	}
	if act, _, _, _ := other.anim.Acting(); act != pose.SlashBack || acting(a) != pose.SlashBack {
		t.Errorf("Ann's game plays %v; Bob's game plays %v for her; want slash-back in both", acting(a), act)
	}
}
