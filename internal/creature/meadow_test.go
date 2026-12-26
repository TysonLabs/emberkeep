package creature

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
)

// The Mossy Meadowlands' attacks (#570) are what Design's clips say: their
// ground, when they hit and end, and how far they go.
func TestTheMeadowAttacksAreTheirClips(t *testing.T) {
	for _, c := range []struct {
		a                 *Attack
		folder, clip      string
		form              int
		size, wide        float64 // the circle's radius, or the strip's length and width
		hit, open, ends   float64
		atHit             float64
		leap, roundItself bool
	}{
		{HopLunge, "sproutling", "attack", combat.Circle, 1.5, 0, 0.8, 1.9, 2.3, 1.8, true, false},
		{PollenPop, "sproutling", "special", combat.Circle, 2, 0, 1, 1.8, 2.3, 0, false, true},
		{AcornLob, "acorn_slinger", "attack", combat.Circle, 1.5, 0, 0.7, 1.05, 1.6, 0.18, false, false},
		{AcornScatter, "acorn_slinger", "special", combat.Circle, 2.5, 0, 1, 1.4, 2.05, 0.05, false, true},
		{HornCharge, "brambleback", "attack", combat.Strip, 7, 2, 1.2, 2.1, 2.6, 6, false, false},
		{ThornShake, "brambleback", "special", combat.Circle, 2.5, 0, 1.1, 1.9, 2.4, 0, false, true},
		{StoneSweep, "mossy_ruin_golem", "attack", combat.Strip, 4, 2.5, 0.85, 1.4, 2.05, 0.38, false, false},
		{RuinStomp, "mossy_ruin_golem", "special", combat.Circle, 3.5, 0, 1.3, 1.95, 2.8, 0.18, false, true},
		{CoilStrike, "meadow_snake", "attack", combat.Strip, 3, 1.2, 0.7, 1.15, 1.8, 1.1, false, false},
		{PrismSwoop, "glasswing_moth", "attack", combat.Strip, 5, 1.5, 0.72, 0.95, 1.6, 0.75, false, false},
		{DazzlingDust, "glasswing_moth", "special", combat.Circle, 2.5, 0, 1, 1.3, 2, 0, false, true},
		{VineWhip, "vine_lash", "attack", combat.Strip, 4.5, 1.5, 0.76, 1, 1.6, 0.08, false, false},
		{SpinLash, "vine_lash", "special", combat.Circle, 2.5, 0, 1.22, 1.5, 2.15, 0, false, true},
	} {
		k := Named(c.folder)
		if a, clip := k.Played(c.a); a != c.a || clip != k.Clips[c.clip] || clip == nil {
			t.Errorf("%s plays %v", c.a.Name, clip)
			continue
		}
		near := func(is, want float64) bool { return math.Abs(is-want) < 1e-9 }
		size := c.a.Radius
		if c.form == combat.Strip {
			size = c.a.Length
		}
		if c.a.Form != c.form || size != c.size || c.form == combat.Strip && c.a.Width != c.wide || c.a.Leap != c.leap || c.a.Around != c.roundItself {
			t.Errorf("%s has the ground of %+v", c.a.Name, c.a)
		}
		if !near(c.a.WindUp, c.hit) || !near(c.a.OpenEnd, c.open) || !near(c.a.RecoverEnd, c.ends) {
			t.Errorf("%s hits at %v, open to %v, over at %v", c.a.Name, c.a.WindUp, c.a.OpenEnd, c.a.RecoverEnd)
		}
		if at := clipForward(c.a, c.a.WindUp); !near(at, c.atHit) {
			t.Errorf("%s is %v blocks along at its hit, want %v", c.a.Name, at, c.atHit)
		}
	}
}

// clipForward is how far along its own path an attack is at a moment.
func clipForward(a *Attack, at float64) float64 {
	if len(a.Path) == 0 {
		return 0
	}
	return a.Forward(at, a.Forward(a.OpenEnd, a.Path[len(a.Path)-1].Forward))
}

// The Sproutling and the Brambleback keep the attacks they had (#570): the
// new art and clips give them others beside, for the open land.
func TestTheOldAttacksOfTheMeadowCreaturesStay(t *testing.T) {
	for _, c := range []struct {
		folder    string
		old, wild *Attack
		clip      string
		want      Attack
	}{
		{"sproutling", SeedlingHop, HopLunge, "hop", Attack{Radius: 1.5, WindUp: 1, OpenEnd: 2.3, RecoverEnd: 2.7, Range: 5, Harm: 8, Cooldown: 2}},
		{"brambleback", BrambleRoll, HornCharge, "roll", Attack{Length: 8, Width: 2, WindUp: 1, OpenEnd: 3, RecoverEnd: 3.5, Range: 8, Harm: 12, Cooldown: 3}},
	} {
		k := Named(c.folder)
		if k.Attack != c.old || k.AttackClip != k.Clips[c.clip] || k.Wild != c.wild || k.WildClip != k.Clips["attack"] {
			t.Errorf("%s: its attack is %v, its wild attack %v", c.folder, k.Attack, k.Wild)
		}
		a := c.old
		got := Attack{Radius: a.Radius, Length: a.Length, Width: a.Width, WindUp: a.WindUp, OpenEnd: a.OpenEnd, RecoverEnd: a.RecoverEnd, Range: a.Range, Harm: a.Harm, Cooldown: a.Cooldown}
		if got.Radius != c.want.Radius || got.Length != c.want.Length || got.Width != c.want.Width || got.WindUp != c.want.WindUp ||
			got.OpenEnd != c.want.OpenEnd || got.RecoverEnd != c.want.RecoverEnd || got.Range != c.want.Range || got.Harm != c.want.Harm || got.Cooldown != c.want.Cooldown {
			t.Errorf("%s is %+v, want %+v", a.Name, got, c.want)
		}
	}
}

// A wild attack plays its own clip, and the creature's own attack its own.
func TestAWildAttackPlaysItsClip(t *testing.T) {
	k := Named("sproutling")
	a := Animator{Kind: k}
	a.PlayAttackAt(HopLunge, 0.4, 0)
	if a.playing != k.WildClip {
		t.Errorf("the hop-lunge plays %v", a.playing)
	}
	a.PlayAttackAt(SeedlingHop, 0.4, 0)
	if a.playing == k.WildClip {
		t.Error("the Seedling Hop plays the hop-lunge")
	}
}

func TestAWrongWildAttackIsFound(t *testing.T) {
	for name, change := range map[string]func(k *Kind){
		"no clip":           func(k *Kind) { k.WildClip = nil },
		"a clip alone":      func(k *Kind) { k.Wild = nil },
		"the attack again":  func(k *Kind) { k.Wild = k.Attack },
		"the attack's clip": func(k *Kind) { k.WildClip = k.AttackClip },
		"the special again": func(k *Kind) { k.Wild, k.WildClip = k.Special, k.SpecialClip },
		"a wrong attack":    func(k *Kind) { bad := *k.Wild; bad.Harm = 0; k.Wild = &bad },
	} {
		k := *Named("sproutling")
		if err := k.Check(); err != nil {
			t.Fatal(err)
		}
		change(&k)
		if k.Check() == nil {
			t.Errorf("%s passes", name)
		}
	}
}
