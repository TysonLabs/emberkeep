package creature

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestTheAttacksAreWhole(t *testing.T) {
	// The numbers go up one by one.
	last := 0
	for _, a := range Attacks {
		if err := a.Check(); err != nil {
			t.Error(err)
		}
		if a.ID != last+1 || AttackNumbered(a.ID) != a {
			t.Errorf("%s has number %d", a.Name, a.ID)
		}
		last = a.ID
	}
	if SeedlingHop.ID != proto.SeedlingHop || EmberLunge.ID != proto.EmberLunge || BrambleRoll.ID != proto.BrambleRoll ||
		MudLob.ID != proto.MudLob || ThornLob.ID != proto.ThornLob || Splash.ID != proto.Splash || ThornRing.ID != proto.ThornRing ||
		RootSweep.ID != proto.RootSweep || RootSlam.ID != proto.RootSlam || ElementalSlam.ID != proto.ElementalSlam ||
		ElementalSweep.ID != proto.ElementalSweep || ThornWalls.ID != proto.ThornWalls || BloomBlast.ID != proto.BloomBlast ||
		FallingPetals.ID != proto.FallingPetals ||
		BounceSplat.ID != proto.BounceSplat || StaffBolt.ID != proto.StaffBolt || ClawSwipe.ID != proto.ClawSwipe || TripleBite.ID != proto.TripleBite ||
		BlobSpit.ID != proto.BlobSpit || BogHex.ID != proto.BogHex || BogSlam.ID != proto.BogSlam || SlimeLob.ID != proto.SlimeLob ||
		ScrapSlash.ID != proto.ScrapSlash || SpinLeap.ID != proto.SpinLeap || BombLob.ID != proto.BombLob || BigBomb.ID != proto.BigBomb ||
		CrystalBolt.ID != proto.CrystalBolt || CrystalHex.ID != proto.CrystalHex || ClubChop.ID != proto.ClubChop || CragSlam.ID != proto.CragSlam ||
		MaulChop.ID != proto.MaulChop || CrystalSlam.ID != proto.CrystalSlam ||
		CapBash.ID != proto.CapBash || SporeFlash.ID != proto.SporeFlash || ScytheSweep.ID != proto.ScytheSweep || HarvestWhirl.ID != proto.HarvestWhirl ||
		EmberSpark.ID != proto.EmberSpark || LureFlash.ID != proto.LureFlash ||
		BranchHaymaker.ID != proto.BranchHaymaker || RootQuake.ID != proto.RootQuake || ClawCombo.ID != proto.ClawCombo || WingGust.ID != proto.WingGust ||
		SwordChop.ID != proto.SwordChop || ShieldBash.ID != proto.ShieldBash || EmberBolt.ID != proto.EmberBolt || LavaRing.ID != proto.LavaRing ||
		PhantomReach.ID != proto.PhantomReach || ChillPulse.ID != proto.ChillPulse || DreadCleave.ID != proto.DreadCleave || DreadSlam.ID != proto.DreadSlam ||
		CinderBite.ID != proto.CinderBite || SparkBreath.ID != proto.SparkBreath || ObsidianRake.ID != proto.ObsidianRake || StoneSlam.ID != proto.StoneSlam {
		t.Error("the attacks' numbers are not the protocol's")
	}
	if AttackNumbered(0) != nil || AttackNumbered(last+1) != nil {
		t.Error("an attack has a number that is none")
	}
}

// The approved timings, and the sizes of the ground, from the spec.
// stepsBack are the attacks that step in and back again, some of the way:
// the mountain's (#578).
var stepsBack = []*Attack{SwordChop, ShieldBash, PhantomReach, DreadCleave, CinderBite, ObsidianRake}

func TestTheAttacksTimes(t *testing.T) {
	for _, c := range []struct {
		a                                             *Attack
		form                                          int
		radius, length, width, rng                    float64
		harm                                          int
		windUp, travel, open, recover, cool, traveled float64
	}{
		{SeedlingHop, combat.Circle, 1.5, 0, 0, 5, 8, 1.0, 0.6, 2.3, 2.7, 2.0, 3},
		{EmberLunge, combat.Strip, 0, 6, 1.5, 6, 12, 0.8, 0.55, 2.2, 2.6, 2.5, 4.5},
		{BrambleRoll, combat.Strip, 0, 8, 2, 8, 12, 1.0, 0.6, 3.0, 3.5, 3.0, 8},
		// #325, #339: the spring tier's wind-ups are at least 650 ms (rule 5).
		{MudLob, combat.Circle, 1.5, 0, 0, 9, 8, 0.7, 0, 1.2, 1.6, 2.5, 0},
		{ThornLob, combat.Circle, 1.5, 0, 0, 10, 10, 0.7, 0, 1.2, 1.6, 2.2, 0},
		{Splash, combat.Circle, 1.8, 0, 0, 10, 12, 0.9, 0, 1.6, 2.1, 2.5, 0},
		{ThornRing, combat.Ring, 6, 0, 0, 5.5, 14, 1.0, 0, 1.8, 2.3, 2.0, 0},
		{RootSweep, combat.Sector, 7, 0, 0, 6.5, 14, 1.2, 0, 1.9, 2.4, 2.0, 0},
		{ElementalSlam, combat.Circle, 2.2, 0, 0, 40, 14, 1.2, 0, 2.0, 2.6, 0, 0},
		// The Bubbling Bog's (#567). The Staff Bolt hits 110 ms after its
		// clip's wind-up.
		{BounceSplat, combat.Circle, 1.5, 0, 0, 3, 8, 0.7, 0.5, 1.25, 1.75, 2.0, 3},
		{StaffBolt, combat.Strip, 0, 6, 1.5, 6, 14, 0.76, 0.65, 1.15, 1.65, 2.5, 0.25},
		{ClawSwipe, combat.Strip, 0, 2.5, 2.5, 2.95, 20, 0.75, 0.68, 1.3, 1.9, 2.5, 0.4},
		{TripleBite, combat.Strip, 0, 5, 2.5, 5, 22, 0.7, 0.52, 1.3, 1.8, 2.5, 0}, // its target is nearer than its Short
		{BlobSpit, combat.Strip, 0, 5, 1.5, 5, 10, 1, 0.92, 1.65, 2.35, 6, 0.2},
		{BogHex, combat.Circle, 3, 0, 0, 6, 16, 1.25, 1.1, 1.75, 2.3, 8, 0.15},
		{BogSlam, combat.Circle, 3, 0, 0, 3.5, 24, 1.15, 0, 1.8, 2.55, 8, 0},
		{SlimeLob, combat.Circle, 2, 0, 0, 6, 20, 1.5, 0.95, 1.7, 2.3, 7, 0.3},
		// The Goblin Crags' (#575). The goblins hit after their wind-ups.
		{ScrapSlash, combat.Strip, 0, 2.5, 1.5, 2.6, 10, 0.72, 0.6, 1.1, 1.55, 2, 0}, // it springs back
		{SpinLeap, combat.Circle, 2.5, 0, 0, 4, 14, 1.25, 0.9, 1.5, 2.3, 7, 3},
		{BombLob, combat.Strip, 0, 6, 1.5, 6, 12, 0.82, 0.7, 1.15, 1.65, 2.5, 0.15},
		{BigBomb, combat.Circle, 3, 0, 0, 6, 16, 1.25, 1.1, 1.7, 2.25, 8, 0.3},
		{CrystalBolt, combat.Strip, 0, 6, 1.5, 6, 13, 0.76, 0.65, 1.15, 1.65, 2.5, 0.25},
		{CrystalHex, combat.Circle, 3, 0, 0, 6, 16, 1.25, 1.1, 1.75, 2.3, 8, 0.15},
		{ClubChop, combat.Strip, 0, 4, 2.5, 3.5, 18, 0.85, 0.81, 1.4, 2.05, 2.5, 0},
		{CragSlam, combat.Circle, 3.5, 0, 0, 3.7, 22, 1.3, 0, 1.95, 2.8, 8, 0},
		{MaulChop, combat.Strip, 0, 4.5, 2.5, 4.15, 22, 1, 0.96, 1.6, 2.4, 2.5, 0},
		{CrystalSlam, combat.Circle, 4, 0, 0, 4.2, 25, 1.5, 0, 2.2, 3.15, 8, 0},
		// The Whispering Amberwood's (#576). The first two spring back, and the wisp drifts back.
		{CapBash, combat.Strip, 0, 1.65, 1.5, 2.05, 12, 0.72, 0.22, 1.05, 1.5, 2, 0.2},
		{SporeFlash, combat.Circle, 2.5, 0, 0, 2.7, 16, 1, 0, 1.45, 1.9, 8, 0},
		{ScytheSweep, combat.Strip, 0, 1.75, 2, 2.2, 16, 0.82, 0.68, 1.18, 1.7, 2, 0.15},
		{HarvestWhirl, combat.Circle, 2.5, 0, 0, 2.7, 20, 1.25, 0, 1.45, 2.15, 7, 0},
		{EmberSpark, combat.Strip, 0, 6, 1.5, 6, 15, 0.72, 0.02, 1.05, 1.5, 2.5, 0.15},
		{LureFlash, combat.Circle, 3, 0, 0, 3.2, 18, 1, 0, 1.45, 1.9, 8, 0},
		{BranchHaymaker, combat.Strip, 0, 2.35, 3, 2.75, 24, 1.15, 1, 1.7, 2.4, 2.5, 0.35},
		{RootQuake, combat.Circle, 4, 0, 0, 4.2, 29, 1.55, 0, 2.25, 3.15, 8, 0},
		{ClawCombo, combat.Strip, 0, 2.3, 3, 2.7, 26, 0.95, 0.85, 1.45, 2.05, 2.5, 0.4},
		{WingGust, combat.Circle, 3.5, 0, 0, 3.5, 31, 1.5, 1.05, 1.75, 2.45, 8, 3},
		// The mountain's (#578). Those that step in step back again.
		{SwordChop, combat.Strip, 0, 2.1, 1.5, 2.55, 16, 0.76, 0.64, 1.1, 1.5, 2.3, 0.4},
		{ShieldBash, combat.Strip, 0, 2.1, 2, 2.55, 19, 1, 0.86, 1.4, 1.9, 7, 0.4},
		{EmberBolt, combat.Strip, 0, 6, 1.5, 6, 18, 0.76, 0.65, 1.15, 1.65, 2.5, 0.25},
		{LavaRing, combat.Circle, 3, 0, 0, 6, 21, 1.25, 1.1, 1.75, 2.3, 8, 0.15},
		{PhantomReach, combat.Strip, 0, 2.1, 1.5, 2.55, 16, 0.76, 0.24, 1.1, 1.6, 2.5, 0.65},
		{ChillPulse, combat.Circle, 3, 0, 0, 3.3, 19, 1.25, 0, 1.75, 2.3, 8, 0},
		{DreadCleave, combat.Strip, 0, 2.5, 3.5, 2.95, 27, 0.9, 0.75, 1.45, 2.1, 2.8, 0.5},
		{DreadSlam, combat.Circle, 3.5, 0, 0, 3.7, 32, 1.3, 0, 1.95, 2.8, 8, 0},
		{CinderBite, combat.Strip, 0, 2.5, 1.5, 2.9, 11, 0.65, 0.62, 1, 1.45, 2, 0.3},
		{SparkBreath, combat.Strip, 0, 4, 2.5, 4, 14, 1, 0.96, 1.6, 2.2, 6, 0.15},
		{ObsidianRake, combat.Strip, 0, 2.5, 2.5, 2.95, 25, 0.75, 0.63, 1.2, 1.75, 2.6, 0.5},
		{StoneSlam, combat.Circle, 3.5, 0, 0, 5, 30, 1.9, 1.12, 2.3, 2.7, 8, 3},
	} {
		a := c.a
		if a.Form != c.form || a.Radius != c.radius || a.Length != c.length || a.Width != c.width {
			t.Errorf("%s covers form %d, %v, %v x %v", a.Name, a.Form, a.Radius, a.Length, a.Width)
		}
		if a.Range != c.rng || a.Harm != c.harm {
			t.Errorf("%s has range %v and harm %d", a.Name, a.Range, a.Harm)
		}
		if a.WindUp != c.windUp || a.Travel != c.travel || a.OpenEnd != c.open || a.RecoverEnd != c.recover || a.Cooldown != c.cool {
			t.Errorf("%s has times %v %v %v %v %v", a.Name, a.Travel, a.WindUp, a.OpenEnd, a.RecoverEnd, a.Cooldown)
		}
		// Still until the travel; the whole way when it is over.
		for _, s := range []float64{-1, 0, a.Travel / 2, a.Travel} {
			if f := a.Forward(s, 3); f != 0 {
				t.Errorf("%s has moved %v at %v s, before its travel", a.Name, f, s)
			}
		}
		for _, s := range []float64{a.RecoverEnd, a.RecoverEnd + a.Cooldown, 100} {
			if f := a.Forward(s, 3); !near(f, c.traveled) {
				t.Errorf("%s has moved %v at %v s", a.Name, f, s)
			}
		}
		if f := a.Forward(math.NaN(), 3); f != 0 {
			t.Errorf("%s has moved %v at a time that is no number", a.Name, f)
		}
		// It only goes forward, and more as time goes.
		last := 0.0
		for s := 0.0; s <= a.RecoverEnd; s += 0.01 {
			f := a.Forward(s, 3)
			if f < last-1e-12 && a != ScrapSlash && a != CapBash && a != ScytheSweep && a != EmberSpark && !slices.Contains(stepsBack, a) {
				t.Errorf("%s goes back at %v s", a.Name, s)
			}
			last = f
		}
	}
}

func TestTheTravelInsideTheWindUp(t *testing.T) {
	// The hound is 4 blocks along at the hit, and skids to 4.5.
	if f := EmberLunge.Forward(EmberLunge.WindUp, 0); !near(f, 4) {
		t.Errorf("the lunge is %v blocks along at the hit", f)
	}
	if f := EmberLunge.Forward(0.68, 0); !near(f, 1.6) {
		t.Errorf("the lunge is %v blocks along at 680 ms", f)
	}
	if f := EmberLunge.Forward(0.74, 0); !near(f, 2.8) {
		t.Errorf("the lunge is %v blocks along at 740 ms, between its steps", f)
	}
	// The roll reaches the far end of its strip at the hit, speeding up.
	if f := BrambleRoll.Forward(BrambleRoll.WindUp, 0); !near(f, BrambleRoll.Length) {
		t.Errorf("the roll is %v blocks along at the hit", f)
	}
	if f := BrambleRoll.Forward(0.8, 0); !near(f, 2) {
		t.Errorf("the roll is %v blocks along at 800 ms", f)
	}
	// The hop lands on the middle of its circle, however far it is.
	for _, far := range []float64{0, 1.2, 3, 5} {
		if f := SeedlingHop.Forward(SeedlingHop.WindUp, far); !near(f, far) {
			t.Errorf("a hop to %v blocks lands %v along", far, f)
		}
		if f := SeedlingHop.Forward(0.85, far); !near(f, far*1.7/3) {
			t.Errorf("a hop to %v blocks is %v along at the top", far, f)
		}
	}
	for _, far := range []float64{-1, math.NaN(), math.Inf(1)} {
		if f := SeedlingHop.Forward(0.9, far); f != 0 {
			t.Errorf("a hop to %v blocks goes %v", far, f)
		}
	}
}

func TestTheAreaOfAnAttack(t *testing.T) {
	from, aim := [3]float64{100, 8, 100}, [3]float64{100, 9, 104}
	strip, facing := EmberLunge.Area(from, aim)
	if !near(facing, math.Pi/2) || strip.Form != combat.Strip || strip.At != from || strip.Length != 6 || strip.Width != 1.5 {
		t.Errorf("the lunge covers %+v, facing %v", strip, facing)
	}
	if !strip.Inside([3]float64{100, 8, 105.9}, 0) || strip.Inside([3]float64{100, 8, 99}, 0) {
		t.Error("the lunge's strip does not run towards its aim")
	}
	circle, _ := SeedlingHop.Area(from, aim)
	if circle.Form != combat.Circle || circle.At != [3]float64{100, 8, 104} || circle.Radius != 1.5 {
		t.Errorf("the hop covers %+v", circle)
	}
	// Where the hound has travelled to at the hit, its middle is still on
	// its strip.
	end := [3]float64{from[0], from[1], from[2] + EmberLunge.Forward(EmberLunge.WindUp, 0)}
	if !strip.Inside(end, 0) {
		t.Error("the hound leaves its strip")
	}
}

func TestAnAttackThatIsWrongIsFound(t *testing.T) {
	good := *EmberLunge
	for name, change := range map[string]func(a *Attack){
		"a strip with no width":         func(a *Attack) { a.Width = 0 },
		"a strip with a radius":         func(a *Attack) { a.Radius = 1 },
		"a form it does not know":       func(a *Attack) { a.Form = 5 },
		"no harm":                       func(a *Attack) { a.Harm = 0 },
		"no range":                      func(a *Attack) { a.Range = math.NaN() },
		"an open end before the hit":    func(a *Attack) { a.OpenEnd = 0.5 },
		"travel after the hit":          func(a *Attack) { a.Travel = 0.9 },
		"a cooldown below zero":         func(a *Attack) { a.Cooldown = -1 },
		"a path that starts later":      func(a *Attack) { a.Path = []Step{{0.6, 0}, {0.8, 4}} },
		"a path that goes back in time": func(a *Attack) { a.Path = []Step{{0.55, 0}, {0.8, 4}, {0.7, 4.5}} },
		"a path past the recovery":      func(a *Attack) { a.Path = []Step{{0.55, 0}, {3, 4}} },
		"a leap down a strip":           func(a *Attack) { a.Leap = true },
	} {
		a := good
		a.Path = append([]Step(nil), good.Path...)
		change(&a)
		if a.Check() == nil {
			t.Errorf("%s passes", name)
		}
	}
	circle := *SeedlingHop
	circle.Radius = 0
	if circle.Check() == nil {
		t.Error("a circle with no radius passes")
	}
}

// An attack that stops short travels no nearer to its target than Short,
// no farther than its clip, and never backwards (#567).
func TestAnAttackThatStopsShort(t *testing.T) {
	a := TripleBite
	for _, c := range []struct{ away, want float64 }{
		{1, 0}, {a.Short, 0}, {a.Short + 0.5, 0.5}, {a.Short + 3, 3}, {a.Short + 9, 3},
		{0, 3}, {math.NaN(), 3}, {math.Inf(1), 3}, // not known: the whole way
	} {
		if f := a.Forward(a.RecoverEnd, c.away); !near(f, c.want) {
			t.Errorf("a target %v away: it goes %v, want %v", c.away, f, c.want)
		}
	}
	// One that springs back is held to its farthest, and ends where it
	// stood (#575).
	s := ScrapSlash
	for _, c := range []struct{ away, want float64 }{{1, 0}, {s.Short + 0.35, 0.35}, {s.Range, 0.7}} {
		far := 0.0
		for at := 0.0; at < s.RecoverEnd; at += 0.01 {
			far = max(far, s.Forward(at, c.away))
		}
		if !near(far, c.want) || s.Forward(s.RecoverEnd, c.away) != 0 {
			t.Errorf("a slash at a target %v away goes %v, want %v, and ends %v along", c.away, far, c.want, s.Forward(s.RecoverEnd, c.away))
		}
	}
	// One that springs back is held to its farthest (#576).
	b := CapBash
	for _, c := range []struct{ away, want float64 }{{1, 0}, {b.Short + 0.2, 0.2}, {b.Range, 0.45}, {b.Range + 3, 0.45}} {
		far := 0.0
		for at := 0.0; at < b.RecoverEnd; at += 0.01 {
			far = max(far, b.Forward(at, c.away))
		}
		if !near(far, c.want) {
			t.Errorf("a bash at a target %v away goes %v, want %v", c.away, far, c.want)
		}
	}
	// One that steps back is held to its farthest, not to its end (#578).
	for _, s := range stepsBack {
		most := 0.0
		for _, p := range s.Path {
			most = max(most, p.Forward)
		}
		for _, away := range []float64{1, s.Short + most/2, s.Short + most, s.Short + most + 1} {
			far := 0.0
			for at := 0.0; at < s.RecoverEnd; at += 0.01 {
				far = max(far, s.Forward(at, away))
			}
			if want := min(most, max(0, away-s.Short)); !near(far, want) {
				t.Errorf("%s at a target %v away goes %v, want %v", s.Name, away, far, want)
			}
		}
	}
	if area, _ := a.Area([3]float64{1, 0, 1}, [3]float64{4, 7, 5}); area.Radius != 5 || area.Length != a.Length {
		t.Errorf("its ground is %+v", area)
	}
	circle := *BounceSplat
	circle.Short = 1
	if circle.Check() == nil {
		t.Error("a circle stops short")
	}
}
