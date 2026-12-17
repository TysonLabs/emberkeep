package creature

import (
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
)

// Attack is what a creature does to players in a sparring run: the ground it
// covers, when it hits, how long it is open after, and how its middle
// travels. The server runs it and the game draws it, from these same
// numbers, which come from the creature's clip.
//
// Times are seconds from the start of the wind-up, when the ground is shown.
// The hit is at WindUp, when the ground is full; its travel may go on a
// little after it, as the Ember Lunge's skid does. Then the creature is open
// (stars) until OpenEnd, recovers until RecoverEnd, and may start its next
// wind-up Cooldown seconds after that. Lengths are in blocks.
type Attack struct {
	ID   int // its number in the protocol: proto.SeedlingHop, proto.EmberLunge or proto.BrambleRoll
	Name string

	Form   int     // combat.Circle or combat.Strip
	Radius float64 // of a circle: it is centred where the target stood when the wind-up started
	Length float64 // of a strip, from the creature's middle towards where the target stood
	Width  float64 // of a strip, across

	Range float64 // a creature starts a wind-up when its target is this near, between middles
	Harm  int     // the health a hit takes from a player

	WindUp     float64 // the hit
	Travel     float64 // when the creature's middle starts to move: inside the wind-up
	OpenEnd    float64 // the end of the open window, which starts at the hit
	RecoverEnd float64 // the end of the recovery
	Cooldown   float64 // after RecoverEnd, before the next wind-up may start
	// Shell says that hits from the start of the wind-up to the hit take no
	// health: the creature is curled up.
	Shell bool

	// Path is how far the creature's middle has moved along the attack, by
	// time: straight lines between its steps, 0 before the first and the
	// last after it. The first step is at Travel, at 0 blocks.
	Path []Step
	// Leap says that the travel is not fixed: the creature lands on the
	// middle of its circle, wherever that is. Path is then drawn for a leap
	// as long as its last step, and Forward stretches it to the real one.
	Leap bool
}

// Step is a point of an attack's Path.
type Step struct {
	At      float64 // seconds from the start of the wind-up
	Forward float64 // blocks along the attack from where the creature stood at the start
}

// Forward gives how far the creature's middle has moved along the attack t
// seconds after the start of its wind-up, in blocks. toArea is how far the
// middle of the area was from the creature's middle when the wind-up
// started: a Leap travels exactly that far. An attack that is not a Leap
// pays it no heed.
func (a *Attack) Forward(t, toArea float64) float64 {
	if len(a.Path) == 0 || !(t > a.Path[0].At) {
		return 0
	}
	f := a.Path[len(a.Path)-1].Forward
	for i := 1; i < len(a.Path); i++ {
		p, q := a.Path[i-1], a.Path[i]
		if t < q.At {
			f = p.Forward + (q.Forward-p.Forward)*(t-p.At)/(q.At-p.At)
			break
		}
	}
	if a.Leap {
		last := a.Path[len(a.Path)-1].Forward
		if !(toArea >= 0) || math.IsInf(toArea, 0) || last == 0 {
			return 0
		}
		f *= toArea / last
	}
	return f
}

// Area gives the ground the attack covers, for a creature whose feet are
// at from and whose target stood at aim when the wind-up started. A strip
// runs from the creature towards aim. A circle is centred on aim, on the
// creature's ground. facing is the way from the creature to aim, which a
// game shows the creature turning to.
func (a *Attack) Area(from, aim [3]float64) (area combat.Area, facing float64) {
	facing = math.Atan2(aim[2]-from[2], aim[0]-from[0])
	area = combat.Area{Form: a.Form, Facing: facing, Radius: a.Radius, Length: a.Length, Width: a.Width}
	if a.Form == combat.Circle {
		area.At = [3]float64{aim[0], from[1], aim[2]}
	} else {
		area.At = from
	}
	return area, facing
}

// Check says what is wrong with an attack, if anything.
func (a *Attack) Check() error {
	switch {
	case a.Form == combat.Circle && !(a.Radius > 0 && a.Length == 0 && a.Width == 0):
		return fmt.Errorf("attack %q: a circle needs a radius and nothing else", a.Name)
	case a.Form == combat.Strip && !(a.Length > 0 && a.Width > 0 && a.Radius == 0):
		return fmt.Errorf("attack %q: a strip needs a length and a width and nothing else", a.Name)
	case a.Form != combat.Circle && a.Form != combat.Strip:
		return fmt.Errorf("attack %q has form %d", a.Name, a.Form)
	case !(a.Range > 0) || a.Harm <= 0:
		return fmt.Errorf("attack %q needs a range and harm", a.Name)
	case !(0 < a.Travel && a.Travel < a.WindUp && a.WindUp < a.OpenEnd && a.OpenEnd < a.RecoverEnd && a.Cooldown >= 0):
		return fmt.Errorf("attack %q: its times are out of order", a.Name)
	case len(a.Path) < 2 || a.Path[0].At != a.Travel || a.Path[0].Forward != 0:
		return fmt.Errorf("attack %q: its path must start at its travel, at 0 blocks", a.Name)
	case a.Leap && a.Form != combat.Circle:
		return fmt.Errorf("attack %q leaps, and only a circle is landed on", a.Name)
	}
	for i := 1; i < len(a.Path); i++ {
		if !(a.Path[i].At > a.Path[i-1].At) || a.Path[i].At > a.RecoverEnd {
			return fmt.Errorf("attack %q: step %d of its path is out of order", a.Name, i)
		}
	}
	return nil
}

// The attacks of the creatures in a sparring run. The ground, the times
// and the travel of an attack that a creature has are read from its clip
// (see attackClips), so the server and the game play the clip they draw.
// Range, harm and cooldown are estimates to tune in the playtest.
var (
	// SeedlingHop is the Sproutling's: it squashes, then leaps onto a
	// circle under where its target stood. Its clip is sproutling/hop.json.
	SeedlingHop = &Attack{ID: 1, Name: "Seedling Hop", Range: 5, Harm: 8, Cooldown: 2.0}
	// EmberLunge is the Cinderhound's: it crouches, then lunges down a
	// strip, and skids on a little after the hit. Its clip is
	// cinderhound/lunge.json. Its jaws are about 1.9 blocks ahead of its
	// middle, so at the hit they reach the far end of the strip.
	EmberLunge = &Attack{ID: 2, Name: "Ember Lunge", Range: 6, Harm: 12, Cooldown: 2.5}
	// BrambleRoll is the Brambleback's, for the bonus wave: it tucks into
	// its shell, rolls to the far end of a strip, and lands belly up. The
	// Brambleback has no model or clips yet, so its attack is all here.
	BrambleRoll = &Attack{
		ID: 3, Name: "Bramble Roll", Form: combat.Strip, Length: 8, Width: 2,
		Range: 8, Harm: 12,
		WindUp: 1.0, Travel: 0.6, OpenEnd: 3.0, RecoverEnd: 3.5, Cooldown: 3.0,
		Shell: true,
		Path:  []Step{{0.6, 0}, {0.8, 2}, {1.0, 8}},
	}
)

// attackClips names the clip each attack is played from: the creature's
// folder and the clip's name.
var attackClips = []struct {
	attack       *Attack
	folder, clip string
}{
	{SeedlingHop, "sproutling", "hop"},
	{EmberLunge, "cinderhound", "lunge"},
}

// fromClip gives an attack its ground, its times and its travel from a
// clip: the hit ends the wind-up, the strike is the time the creature is
// open, and its root.forward keys are its Path.
func (a *Attack) fromClip(k *Kind, c *Clip) error {
	switch {
	case c.Loop || c.Area == nil:
		return fmt.Errorf("%s is the clip of the attack %q, and it has no hit", c.Name, a.Name)
	case c.Hit != c.WindUp:
		return fmt.Errorf("%s: a creature's attack hits as its wind-up ends: hit_ms is windup_ms", c.Name)
	}
	a.Form, a.Radius, a.Length, a.Width = c.Area.Form, c.Area.Radius, c.Area.Length, c.Area.Width
	a.WindUp, a.OpenEnd, a.RecoverEnd = c.WindUp, c.OpenEnd(), c.Length()
	a.Path, a.Leap = c.travel(k), c.Leap
	a.Travel = 0
	if len(a.Path) > 0 {
		a.Travel = a.Path[0].At
	}
	if err := a.Check(); err != nil {
		return fmt.Errorf("%s: %w (its travel is its root.forward keys: at 0, then moving, after 0 ms and before the hit)", c.Name, err)
	}
	return nil
}

// Attacks are the attacks built in, in the order of their numbers.
var Attacks = []*Attack{SeedlingHop, EmberLunge, BrambleRoll}

// AttackNumbered gives the attack with a protocol number, or nil.
func AttackNumbered(id int) *Attack {
	for _, a := range Attacks {
		if a.ID == id {
			return a
		}
	}
	return nil
}
