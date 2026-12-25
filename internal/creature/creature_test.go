package creature

import (
	"math"
	"reflect"
	"slices"
	"sort"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The hound's bones, by name, for the tests.
var (
	houndBones = len(Cinderhound.Rig.Bones)
	houndBody  = boneOf(Cinderhound, "body")
	houndHead  = boneOf(Cinderhound, "head")
)

func boneOf(k *Kind, name string) int {
	i, ok := k.Rig.Find(name)
	if !ok {
		panic(name)
	}
	return i
}

// The hound's legs: each bone 18 voxels long, and a pad of 2 below.
const (
	houndLeg  = 18.0 / 32
	houndFoot = 2.0 / 32
)

// feet gives how high each paw of the hound is above the ground.
func feet(a *Animator) []float64 {
	s, lift := a.Stance(nil)
	placed := a.Kind.Rig.Place(s, rig.Shift(0, lift, 0), nil)
	var out []float64
	for _, l := range a.Kind.Legs {
		out = append(out, placed[l.Lower].Apply([3]float64{0, -houndLeg - houndFoot, 0})[1])
	}
	return out
}

func TestEveryKindIsWellMade(t *testing.T) {
	if len(Kinds) == 0 {
		t.Fatal("there are no creatures")
	}
	for _, k := range Kinds {
		if err := k.Check(); err != nil {
			t.Error(err)
		}
		if k.Name == "" || k.Note == "" {
			t.Errorf("%q has no name or no note", k.Name)
		}
		if slices.Contains([]string{"seedling", "duck_family", "shrine_wisp"}, k.Folder) { // the wisp's attack waits on Design (#576)
			if k.Attack != nil || k.Special != nil || k.Wild != nil {
				t.Errorf("%s attacks", k.Name)
			}
		} else if k.Attack == nil || k.Act.HitTime() != k.Attack.WindUp || k.Act.Length() != k.Attack.RecoverEnd {
			t.Errorf("%s: it has no attack, or its timeline is not the attack's", k.Name)
		}
		if !(k.Over[1] > 0) {
			t.Errorf("%s: its stars are not over it", k.Name)
		}
	}
	if len(Sproutling.Rig.Bones) != 7 {
		t.Errorf("the sproutling has %d bones", len(Sproutling.Rig.Bones))
	}
	if len(Cinderhound.Rig.Bones) != 14 || len(Cinderhound.Legs) != 4 || len(Cinderhound.Tail) != 2 || Cinderhound.Head < 0 || Cinderhound.Jaw < 0 {
		t.Errorf("the hound has %d bones and %d legs", len(Cinderhound.Rig.Bones), len(Cinderhound.Legs))
	}
}

func TestCheckFindsAWrongKind(t *testing.T) {
	for name, spoil := range map[string]func(k *Kind){
		"no skeleton":          func(k *Kind) { k.Rig = nil },
		"body out of range":    func(k *Kind) { k.Body = 99 },
		"head out of range":    func(k *Kind) { k.Head = -2 },
		"jaw out of range":     func(k *Kind) { k.Jaw = houndBones },
		"tail out of range":    func(k *Kind) { k.Tail = []int{-1} },
		"leg out of range":     func(k *Kind) { k.Legs = []Leg{{Upper: 1, Lower: 50, Fold: 1}} },
		"leg with no fold":     func(k *Kind) { k.Legs = []Leg{{Upper: 1, Lower: 2}} },
		"leg out of time":      func(k *Kind) { k.Legs = []Leg{{Upper: 1, Lower: 2, Fold: 1, Walk: 1.5}} },
		"leg bent too far":     func(k *Kind) { k.Legs = []Leg{{Upper: 1, Lower: 2, Fold: 1, Rest: [2]float64{math.NaN(), 0}}} },
		"no height":            func(k *Kind) { k.Stand = 0 },
		"no speed":             func(k *Kind) { k.Trot = math.NaN() },
		"a clip and no attack": func(k *Kind) { k.Attack = nil },
		"a wrong attack":       func(k *Kind) { k.Attack = &Attack{Name: "none"} },
		"a clip not its own":   func(k *Kind) { k.AttackClip = Sproutling.AttackClip },
		"bones not its rig's":  func(k *Kind) { k.Bones = k.Bones[1:] },
	} {
		k := *Cinderhound
		spoil(&k)
		if k.Check() == nil {
			t.Errorf("%s: not found", name)
		}
	}
	k := *Cinderhound
	k.Head, k.Jaw, k.Tail, k.Attack, k.AttackClip, k.Act = -1, -1, nil, nil, nil, nil
	if err := k.Check(); err != nil {
		t.Errorf("a creature with no head, jaw, tail or attack: %v", err)
	}
	a := Animator{Kind: &k}
	a.Settle(Motions["walk"])
	if s, _ := a.Stance(nil); len(s) != houndBones || a.StartAttack() {
		t.Error("a creature with no head moved wrongly, or attacked")
	}
	if a.AttackAt(0.5, 0); a.attacking {
		t.Error("a creature with no attack was put in one")
	}
}

func TestStandingItsPawsAreOnTheGround(t *testing.T) {
	a := Animator{Kind: Cinderhound}
	a.Settle(Motions["stand"])
	for i, y := range feet(&a) {
		if math.Abs(y) > 0.02 {
			t.Errorf("paw %d is %.3f blocks from the ground", i+1, y)
		}
	}
	if _, lift := a.Stance(nil); math.Abs(lift-Cinderhound.Stand) > 1e-9 {
		t.Errorf("standing, its root is at %v", lift)
	}
}

func TestWalkingItsLegsTakeTurns(t *testing.T) {
	a := Animator{Kind: Cinderhound}
	m := Motions["walk"]
	a.Settle(m)
	lo, hi := [4]float64{9, 9, 9, 9}, [4]float64{-9, -9, -9, -9}
	lifted := map[int]bool{}
	for i := 0; i < 400; i++ {
		a.Advance(a.input(m), frame)
		s, _ := a.Stance(nil)
		up := 0
		for j, l := range Cinderhound.Legs {
			angle := s[l.Upper][0].Angle
			lo[j], hi[j] = math.Min(lo[j], angle), math.Max(hi[j], angle)
		}
		for j, y := range feet(&a) {
			if y < -0.12 {
				t.Fatalf("paw %d is %.2f blocks under the ground", j+1, y)
			}
			if y > 0.12 {
				up++
				lifted[j] = true
			}
		}
		if up > 2 {
			t.Fatalf("at a walk %d paws are off the ground at once", up)
		}
	}
	for j := range lo {
		if hi[j]-lo[j] < 0.6 || !lifted[j] {
			t.Errorf("leg %d swings through %.2f radians, lifted: %v", j+1, hi[j]-lo[j], lifted[j])
		}
	}
}

func TestARunIsAGallop(t *testing.T) {
	walk, run := Animator{Kind: Cinderhound}, Animator{Kind: Cinderhound}
	walk.Settle(Motions["walk"])
	run.Settle(Motions["run"])
	if !(walk.run() == 0 && run.run() == 1) {
		t.Fatalf("how much of a run: %v walking, %v running", walk.run(), run.run())
	}
	// At a gallop the two fore legs are nearly together; at a walk they
	// are opposite.
	apart := func(a *Animator) float64 {
		s, _ := a.Stance(nil)
		l := a.Kind.Legs
		return math.Abs(s[l[0].Upper][0].Angle - s[l[1].Upper][0].Angle)
	}
	most := func(a *Animator, m Motion) (out float64) {
		for i := 0; i < 300; i++ {
			a.Advance(a.input(m), frame)
			out = math.Max(out, apart(a))
		}
		return out
	}
	w, r := most(&walk, Motions["walk"]), most(&run, Motions["run"])
	if !(w > 0.7 && r < 0.6) {
		t.Errorf("the fore legs are up to %.2f radians apart walking and %.2f running", w, r)
	}
}

func TestAnAttack(t *testing.T) {
	for _, k := range Kinds {
		if k.Attack == nil {
			continue // the seedling and the ducks
		}
		a := Animator{Kind: k}
		if !a.StartAttack() || a.StartAttack() {
			t.Fatalf("%s: an attack did not start, or a second started over it", k.Name)
		}
		landed, was, forward := 0, 0.0, 0.0
		for i := 0; i < 1000; i++ {
			a.Advance(Input{}, frame)
			act, phase, since := a.Attacking()
			if act == nil {
				break
			}
			if act != k.Act || phase == pose.Idle {
				t.Fatalf("%s attacking: %v, %s", k.Name, act, phase)
			}
			if act.Lands(was, since) {
				landed++
			}
			was = since
			forward = math.Max(forward, a.Shift())
		}
		if landed != 1 {
			t.Errorf("%s: the attack landed %d times", k.Name, landed)
		}
		last := 0.0
		for _, p := range k.Attack.Path {
			last = max(last, p.Forward) // some draw back again: the snake, the vine, the scavenger, the myconid, some of the mountain's
		}
		// A path that goes back may be at its farthest between two frames.
		if forward > last+1e-9 || forward < last-0.02 {
			t.Errorf("%s: it went %.2f blocks forwards, and its path goes %.2f", k.Name, forward, last)
		}
		if act, _, _ := a.Attacking(); act != nil || a.Shift() != 0 || a.Squash() != 1 {
			t.Errorf("%s: the attack did not end", k.Name)
		}
		if !a.StartAttack() {
			t.Errorf("%s cannot attack again", k.Name)
		}
	}
}

// A game puts a creature in its attack by the server's clock, and a leap
// goes as far as the circle is.
func TestAttackAtFollowsTheServer(t *testing.T) {
	a := Animator{Kind: Sproutling}
	a.AttackAt(SeedlingHop.WindUp, 6)
	if act, _, since := a.Attacking(); act == nil || since != SeedlingHop.WindUp || math.Abs(a.Shift()-6) > 1e-9 {
		t.Errorf("at the hit of a 6-block leap: %v at %v s, %v blocks along", act, since, a.Shift())
	}
	a.AttackAt(SeedlingHop.WindUp, -1) // a wrong distance keeps the last
	if math.Abs(a.Shift()-6) > 1e-9 {
		t.Errorf("a wrong distance changed the leap to %v", a.Shift())
	}
	for _, at := range []float64{-0.1, SeedlingHop.RecoverEnd, math.NaN(), math.Inf(1)} {
		a.AttackAt(SeedlingHop.WindUp, 3)
		if a.AttackAt(at, 3); a.attacking {
			t.Errorf("at %v s it still attacks", at)
		}
	}
	// The hound's lunge does not stretch: it goes its path.
	h := Animator{Kind: Cinderhound}
	h.AttackAt(1.5, 20)
	if math.Abs(h.Shift()-4.5) > 1e-9 {
		t.Errorf("the lunge went %v blocks", h.Shift())
	}
}

func TestBadInputIsLeftOut(t *testing.T) {
	a := Animator{Kind: Cinderhound}
	a.Settle(Motions["walk"])
	was := a
	for _, in := range []Input{{Forward: math.NaN()}, {Turn: math.Inf(1)}} {
		a.Advance(in, frame)
	}
	a.Advance(Input{Forward: 3}, math.NaN())
	a.Advance(Input{Forward: 3}, -1)
	if !reflect.DeepEqual(a, was) {
		t.Error("bad input moved the creature")
	}
	// A long stall and a huge speed do not break it.
	a.Advance(Input{Forward: 1e12, Turn: 1e12}, 50)
	s, lift := a.Stance(nil)
	for _, turns := range s {
		for _, turn := range turns {
			if math.IsNaN(turn.Angle) || math.Abs(turn.Angle) > 4 {
				t.Fatalf("a bone is turned %v", turn.Angle)
			}
		}
	}
	if math.IsNaN(lift) || !(a.phase >= 0 && a.phase < 1) {
		t.Errorf("lift %v, phase %v", lift, a.phase)
	}
	var none Animator
	none.Advance(Input{Forward: 1}, frame)
	if none.StartAttack() {
		t.Error("an animator with no kind attacked")
	}
}

func TestStanceUsesTheRoomItIsGiven(t *testing.T) {
	a := Animator{Kind: Cinderhound}
	a.Settle(Motions["turn"])
	room := make(rig.Stance, 0, 64)
	s, _ := a.Stance(room)
	if len(s) != houndBones || &s[0] != &room[:1][0] {
		t.Error("the stance was not written into the room given")
	}
	if s[houndBody][1].Axis != rig.Yaw || !(s[houndBody][1].Angle > 0 && s[houndHead][0].Angle > s[houndBody][1].Angle) {
		t.Errorf("turning right, the body bends %v and the head %v", s[houndBody][1].Angle, s[houndHead][0].Angle)
	}
}

func TestWatchAndPlay(t *testing.T) {
	names := MotionNames()
	if !sort.StringsAreSorted(names) || len(names) != len(Motions) {
		t.Fatalf("names: %v", names)
	}
	for _, name := range names {
		a := Animator{Kind: Cinderhound}
		seen := 0
		a.Watch(Motions[name], 6, 0.05, func(i int) {
			if i != seen {
				t.Fatalf("%s: moment %d came at %d", name, i, seen)
			}
			seen++
		})
		if seen != 6 {
			t.Errorf("%s: %d moments", name, seen)
		}
	}
	// One moment of a watched attack is when the hit lands.
	a := Animator{Kind: Cinderhound}
	hits, was := 0, -1.0
	a.Watch(Motions["attack"], 8, 0.05, func(int) {
		act, _, since := a.Attacking()
		if act == nil {
			t.Fatal("watched, the attack is over")
		}
		if act.Lands(was, since) {
			hits++
			if math.Abs(since-act.HitTime()) > 1e-6 {
				t.Errorf("the hit is shown at %v s, and lands at %v s", since, act.HitTime())
			}
		}
		was = since
	})
	if hits != 1 {
		t.Errorf("%d moments show the hit", hits)
	}
	var b Animator
	b.Kind = Cinderhound
	b.Strike(Motions["attack"])
	if _, phase, since := b.Attacking(); phase != pose.Striking || math.Abs(since-EmberLunge.WindUp) > 1e-6 {
		t.Errorf("struck, the attack is in its %s at %v s", phase, since)
	}
	// Played over and over, it attacks again after a rest.
	c := Animator{Kind: Cinderhound}
	begun, attacking, rest := 0, false, 0.0
	for i := 0; i < int(12/frame); i++ {
		rest = c.Play(Motions["attack"], rest, frame)
		act, _, _ := c.Attacking()
		if act != nil && !attacking {
			begun++
		}
		attacking = act != nil
	}
	if want := 12 / (EmberLunge.RecoverEnd + AttackRest); math.Abs(float64(begun)-want) > 1.01 {
		t.Errorf("in 12 s it attacked %d times, want about %.1f", begun, want)
	}
	d := Animator{Kind: Cinderhound}
	if d.Play(Motions["walk"], 0, frame); d.attacking {
		t.Error("a walk began an attack")
	}
}

// At puts an attack at a moment, the same however often it is asked.
func TestAnAttackAtAMoment(t *testing.T) {
	var a Animator
	a.Kind = Cinderhound
	for _, at := range []float64{0, 0.2, EmberLunge.WindUp, 1.5} {
		a.At(Motions["attack"], at)
		if act, _, since := a.Attacking(); act == nil || math.Abs(since-at) > 1e-9 {
			t.Errorf("at %v s the attack is at %v s", at, since)
		}
	}
	a.At(Motions["attack"], EmberLunge.RecoverEnd+0.01)
	if act, _, _ := a.Attacking(); act != nil {
		t.Error("past its end the attack still goes")
	}
	a.At(Motions["walk"], 0.3)
	if act, _, _ := a.Attacking(); act != nil {
		t.Error("a walk attacks")
	}
}

// At rebuilds a picked moment from the start, so a window snapshot does
// not depend on which moment was picked before it.
func TestAtRebuildsThePickedMoment(t *testing.T) {
	a := Animator{Kind: Cinderhound}
	a.At(Motions["attack"], 0.2)
	want, wantLift := a.Stance(nil)

	// Put all of the animator's carried state somewhere else before asking
	// for the same moment again, as successive -snap -at pictures do.
	for i := 0; i < 37; i++ {
		a.Advance(Input{Forward: Cinderhound.Trot, Turn: 1}, frame)
	}
	a.At(Motions["attack"], 0.2)
	got, gotLift := a.Stance(nil)
	if math.Abs(gotLift-wantLift) > 1e-12 || !reflect.DeepEqual(got, want) {
		t.Errorf("the same picked moment changed after another animation: lift %v, stance %v; want lift %v, stance %v", gotLift, got, wantLift, want)
	}
}
