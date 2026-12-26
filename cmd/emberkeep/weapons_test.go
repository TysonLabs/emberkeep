package main

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The weapon in hand follows the server's Progress (#321).
func TestProgressPutsTheWeaponInHand(t *testing.T) {
	g := fighter()
	c := progress.New()
	c.Hand = progress.Bow
	g.hear([]proto.Event{proto.Progress{Character: c}})
	if g.fight.Weapon() != combat.Of(progress.Bow) || g.inHand() != progress.Bow {
		t.Fatalf("holding %v after Progress with the bow", g.fight.Weapon().Name)
	}
	c.Hand = progress.SwordShield
	g.hear([]proto.Event{proto.Progress{Character: c}})
	if g.fight.Weapon() != combat.SwordAndShield {
		t.Fatalf("holding %v after Progress with the sword", g.fight.Weapon().Name)
	}
}

// The training grounds keep the player in Fighting Mode; the server takes
// a weapon choice there, and only its Progress changes the local hand.
func TestAWeaponCanBePickedInTheTrainingGrounds(t *testing.T) {
	g, _, _ := joined(t)
	g.travel(proto.Grounds)
	g.hear(g.link.Events())
	if g.mode != fighting {
		t.Fatal("the test needs the training grounds' Fighting Mode")
	}

	g.pickWeapon(progress.Bow)
	if g.inHand() != progress.SwordShield {
		t.Fatal("the picker changed the hand before the server's Progress")
	}
	g.hear(g.link.Events())
	if g.inHand() != progress.Bow {
		t.Fatalf("the server left %v in hand after choosing the bow in the training grounds", g.inHand())
	}
}

// A placed skill tells the server where it lands; a weapon without a combo
// strikes with combo step 0 every time.
func TestAPlacedSkillSendsItsPoint(t *testing.T) {
	g, asked := comboGame(t)
	g.wield(progress.FireStaff)
	g.fight.Aim(1)
	g.click()
	g.playTo(800)
	got := strikes(*asked)
	if len(got) != 1 || got[0].Skill != 1 {
		t.Fatalf("strikes %+v", got)
	}
	p := got[0].Point
	most := combat.Of(progress.FireStaff).Skills[0].Spot.Range
	if d := math.Hypot(p[0]-g.player.Pos[0], p[2]-g.player.Pos[2]); !(d <= most+1e-6) || p == ([3]float64{}) {
		t.Errorf("the point %v is %.2f blocks away, past %v", p, d, most)
	}

	g, asked = comboGame(t)
	g.wield(progress.Bow)
	// The arrow's hit is on its own clip's clock, not the sword combo's.
	g.click()
	g.drawWork(false, 0) // a tap (#341)
	if want := combat.Of(progress.Bow).Basic.Act.HitTime(); math.Abs(g.blowHit-want) > 1e-9 {
		t.Errorf("the arrow hits at %.3f s, want its clip's %.3f s", g.blowHit, want)
	}
	g.playTo(2000)
	g.play(1)
	for i := 0; i < 2; i++ {
		g.click()
		g.drawWork(false, 0)
		g.playTo(2000)
		g.play(1)
	}
	for _, s := range strikes(*asked) {
		if s.Skill != 0 || s.Combo != 0 || s.Point != ([3]float64{}) {
			t.Errorf("a bow's arrow struck as %+v", s)
		}
	}
	if len(strikes(*asked)) != 3 {
		t.Errorf("three clicks gave %d arrows", len(strikes(*asked)))
	}
}

// A shot flies from where and when it left, and is seen a moment where it
// stopped.
func TestAShotFliesAndStops(t *testing.T) {
	f := &flight{shot: proto.Shot{From: [3]float64{0, 1, 0}, Dir: [3]float64{1, 0, 0}, Speed: 10, Range: 20, At: 5}}
	if at, ok := f.at(6); !ok || math.Abs(at[0]-10) > 1e-9 {
		t.Errorf("one second on: %v %v", at, ok)
	}
	if _, ok := f.at(7.1); ok {
		t.Error("seen past its range")
	}
	f.ended, f.end = true, [3]float64{4, 1, 0}
	f.endAt = 5 + 0.4
	if at, ok := f.at(5.45); !ok || at != f.end {
		t.Errorf("just after it stopped: %v %v", at, ok)
	}
	if _, ok := f.at(5.6); ok {
		t.Error("seen long after it stopped")
	}
}

// Every ability effect the game shows is in the shipped abilities.json
// (#355): one left out would show nothing at all, as the hand-drawn
// effects are gone. Its colours are the validator's to check.
func TestEveryAbilityTheGameShowsIsInTheData(t *testing.T) {
	built, err := impact.BuiltInAbilities()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{arrow, rainOfArrows, fireBolt, burningGround, emberWave, ringOfEmbers, weakGlow, doubleSpark, bowDraw} {
		if len(built.Abilities[name].Emitters) == 0 {
			t.Errorf("abilities.json has no effect for %s", name)
		}
	}
	for _, f := range []progress.Type{progress.Bow, progress.FireStaff, progress.EmberCenser} {
		if shotAbility(f, 0) == "" {
			t.Errorf("the %v's shot has no ability effect", f)
		}
	}
	// And every skill's own (#371 S5), with the shield's, the ward's and
	// the hold's.
	_, _, later := impact.WeaponAbilities() // a later weapon's are in its own file (#469)
	for id, l := range skillLooks {
		for _, name := range []string{l.shot, l.spot, l.burst, l.around, l.move, l.fall, l.pin} {
			if name != "" && len(built.Abilities[name].Emitters) == 0 && len(later[name].Emitters) == 0 {
				t.Errorf("no effects file has %s for %s", name, id)
			}
		}
	}
	for _, name := range []string{shieldRaise, emberWard} {
		if len(built.Abilities[name].Emitters) == 0 {
			t.Errorf("abilities.json has no effect for %s", name)
		}
	}
}

// A healing spot's aimed preview is fainter than the placed, pulsing spot.
func TestAHealingSpotPreviewIsFaint(t *testing.T) {
	_, preview := spotColours(spotLook{heal: true, aimed: true})
	for _, age := range []float64{0, 0.25, 0.5, 0.75} {
		_, placed := spotColours(spotLook{heal: true, age: age})
		if preview.A >= placed.A {
			t.Errorf("preview alpha %d is not fainter than placed alpha %d at age %.2f", preview.A, placed.A, age)
		}
	}
}

// Healing the player takes shows as +n, not as harm (#168 item 2).
func TestHealingShowsAsPlus(t *testing.T) {
	g := fighter()
	g.vitals = vitals{health: 60, most: 100}
	g.hear([]proto.Event{proto.Mended{Who: me, By: me, Heal: 4, Health: 64}})
	if g.vitals.health != 64 || len(g.vitals.marks) != 1 || !g.vitals.marks[0].heal || g.vitals.marks[0].harm != 4 {
		t.Errorf("after healing: %+v", g.vitals)
	}
	g.hear([]proto.Event{proto.Mended{Who: me + 1, Heal: 4, Health: 90}})
	if g.vitals.health != 64 || len(g.vitals.marks) != 1 {
		t.Errorf("another's healing changed this player's: %+v", g.vitals)
	}
}

// Each slot's tooltip is the copy's line.
func TestTheFightingBarTooltips(t *testing.T) {
	for _, c := range []struct {
		f           progress.Type
		basic, skil string
	}{
		{progress.SwordShield, "Swing your sword. Three swings make a combo! Hold the right mouse button to block.", "Slam your shield and bash enemies in front of you!"},
		{progress.Bow, "Tap for a quick arrow. Hold for a mighty one!", "Pick a spot. Arrows rain down on it!"},
		{progress.FireStaff, "Shoot a bolt of golden light!", "Pick a spot. It burns enemies standing there!"},
		{progress.EmberCenser, "Send a wave of warm embers ahead!", "Pick a spot. Friends inside the ring heal!"},
	} {
		w := combat.Of(c.f)
		row := fightRow(w, signatureBar)
		if got := row[0].tip(w); got != c.basic {
			t.Errorf("%s basic: %q", w.Name, got)
		}
		if got := row[1].tip(w); got != c.skil {
			t.Errorf("%s skill: %q", w.Name, got)
		}
		if got := row[2].tip(w); got != "Roll out of the way!" {
			t.Errorf("%s dodge: %q", w.Name, got)
		}
	}
}

// Each family's fighter holds its own stand-in; the sword holds the
// character's sword and shield.
func TestEachWeaponIsHeld(t *testing.T) {
	was, wasStarters := models, starters
	models, starters = figure.Shapes(), figure.StarterItems(false)
	t.Cleanup(func() { models, starters = was, wasStarters })
	own := &models[1]
	if main, off := arms(own, progress.SwordShield); main != own.Weapon || off != own.Shield {
		t.Error("the sword and shield are not the character's own")
	}
	for f, name := range map[progress.Type]string{progress.FireStaff: figure.StaffName, progress.EmberCenser: figure.CenserName} {
		if main, off := arms(own, f); main == nil || main.Name != name || off != nil {
			t.Errorf("%v holds %v and %v", f, main, off)
		}
	}
	// The bow is held in the left hand alone (#341).
	if main, off := arms(own, progress.Bow); main != nil || off == nil || off.Name != figure.BowName || !off.Alone {
		t.Errorf("the bow is held as %v and %v", main, off)
	}
	if _, ok := familyNamed("fire_staff"); !ok {
		t.Error("fire_staff is not a family")
	}
	if _, ok := familyNamed("axe"); ok {
		t.Error("axe is a family")
	}
}

// A Lantern Bolt's trail and hit come from abilities.json (#353): the game
// tells the effects where the bolt is, that it hit, and that it is over.
func TestAFireBoltsEffectComesFromData(t *testing.T) {
	g := &game{}
	g.learnShot(proto.Shot{ID: 4, Family: progress.FireStaff, From: [3]float64{0, 2, 0}, Dir: [3]float64{1, 0, 0}, Speed: 30, Range: 14, At: 0})
	for now := 0.0; now < 0.3; now += 1.0 / 60 {
		g.trackAbilities(g.volleyAt(now))
		g.thrown.Pass(1.0 / 60)
	}
	if g.thrown.Runs() != 1 || len(g.thrown.Motes()) < 10 {
		t.Fatalf("in flight: %d runs, %d motes", g.thrown.Runs(), len(g.thrown.Motes()))
	}
	for _, m := range g.thrown.Motes() {
		if m.Pos[0] > 9.1 || math.Abs(m.Pos[2]) > 1.5 {
			t.Errorf("a mote at %v, off the bolt's way", m.Pos)
		}
	}
	g.learnShotEnded(proto.ShotEnded{ID: 4, Pos: [3]float64{9.5, 2, 0}})
	g.trackAbilities(g.volleyAt(0.33))
	sparks := 0
	for _, m := range g.thrown.Motes() {
		if m.Kind == "spark" {
			sparks++
		}
	}
	if sparks == 0 {
		t.Error("no sparks where it hit")
	}
	g.trackAbilities(g.volleyAt(1)) // long after: it is gone
	if g.thrown.Runs() != 0 {
		t.Errorf("%d runs after the bolt is gone", g.thrown.Runs())
	}
}

// An arrow drawn past a tap flies with the power shot's effect, and a tap's
// with the arrow's (#606).
func TestAPowerShotFliesWithItsOwnEffect(t *testing.T) {
	runs := func(ms float64, as string) int {
		g := &game{}
		speed := combat.Drawn(&combat.Of(progress.Bow).Basic, ms).Shot.Speed
		g.learnShot(proto.Shot{ID: 4, Family: progress.Bow, From: [3]float64{0, 2, 0}, Dir: [3]float64{1, 0, 0}, Speed: speed, Range: 24})
		g.trackAbilities(g.volleyAt(0.1))
		// The run is there under this name: following it makes no second one.
		g.thrown.Track(impact.AbilityKey{Ability: as, ID: 4}, impact.Anchor{Dir: [3]float64{1, 0, 0}})
		return g.thrown.Runs()
	}
	for ms, name := range map[float64]string{0: arrow, 800: powerArrow} {
		if n := runs(ms, name); n != 1 {
			t.Errorf("drawn for %v ms: %d runs, want only %s", ms, n, name)
		}
	}
}

func TestAbilityCapsKeepTheSameMotesFromMapOrder(t *testing.T) {
	if err := impact.UseBuiltIn(); err != nil {
		t.Fatal(err)
	}
	impact.SetQuality(impact.Low)
	impact.SetReducedMotion(false)
	t.Cleanup(func() {
		impact.SetQuality(impact.High)
		impact.SetReducedMotion(false)
	})
	var shots []shotLook
	for id := 1; id <= 18; id++ { // a server's maximum 18 players fire together
		shots = append(shots, shotLook{at: [3]float64{0, 2, float64(id * 20)}, dir: [3]float64{1, 0, 0}, family: progress.FireStaff, stopped: -1, id: id})
	}
	var a, b game
	for range 27 { // their trails nearly fill Low's cap before they hit
		a.trackAbilities(volley{shots: shots})
		b.trackAbilities(volley{shots: shots})
		a.thrown.Pass(1.0 / 60)
		b.thrown.Pass(1.0 / 60)
		for i := range shots {
			shots[i].at[0] += 0.5 // 30 blocks a second
		}
	}
	for i := range shots {
		shots[i].stopped = 0
	}
	reversed := slices.Clone(shots)
	slices.Reverse(reversed)
	a.trackAbilities(volley{shots: shots})
	b.trackAbilities(volley{shots: reversed})
	if got, most := a.thrown.AbilityMotes(); got != most || most != 500 {
		t.Fatalf("the simultaneous hits made %d motes and ribbon points, want Low's cap %d", got, most)
	}
	if !reflect.DeepEqual(a.thrown.Motes(), b.thrown.Motes()) || !reflect.DeepEqual(a.thrown.Ribbons(), b.thrown.Ribbons()) {
		t.Error("the map's shot order changed which capped hit motes were kept")
	}
}

func TestReducedMotionImmediatelyCalmsAbilityMotes(t *testing.T) {
	if err := impact.UseBuiltIn(); err != nil {
		t.Fatal(err)
	}
	impact.SetQuality(impact.High)
	impact.SetReducedMotion(false)
	t.Cleanup(func() {
		impact.SetQuality(impact.High)
		impact.SetReducedMotion(false)
	})
	var g game
	g.setReducedMotion(true) // as the Settings menu does while play is paused
	g.trackAbilities(volley{shots: []shotLook{{at: [3]float64{1, 2, 3}, dir: [3]float64{1, 0, 0}, family: progress.FireStaff, stopped: 0, id: 1}}})
	// Each hit emitter's count at Reduced motion's share, rounded.
	want := 0
	share := impact.AbilityCapsOf(impact.High, true).RateShare
	for _, e := range impact.TunedAbilities().Abilities[fireBolt].Emitters {
		if e.When == "hit" {
			want += int(math.Round(float64(e.Count) * share))
		}
	}
	if got := len(g.thrown.Motes()); got != want || want == 0 {
		t.Errorf("Reduced motion made %d hit motes, want %d", got, want)
	}
}
