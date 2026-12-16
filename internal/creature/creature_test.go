package creature

import (
	"math"
	"reflect"
	"sort"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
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
		if k.Bite != nil && !(k.Bite.HitTime() > k.Bite.WindUp && k.Bite.WindUp >= 0.15 && k.Bite.Reach > 0 && k.Bite.Arc > 0) {
			t.Errorf("%s: its bite cannot be seen coming, or hits nothing", k.Name)
		}
	}
	if len(Cinderhound.Rig.Bones) != HoundBones || len(Cinderhound.Legs) != 4 {
		t.Errorf("the hound has %d bones and %d legs", len(Cinderhound.Rig.Bones), len(Cinderhound.Legs))
	}
}

func TestCheckFindsAWrongKind(t *testing.T) {
	for name, spoil := range map[string]func(k *Kind){
		"no skeleton":       func(k *Kind) { k.Rig = nil },
		"body out of range": func(k *Kind) { k.Body = 99 },
		"head out of range": func(k *Kind) { k.Head = -2 },
		"jaw out of range":  func(k *Kind) { k.Jaw = HoundBones },
		"tail out of range": func(k *Kind) { k.Tail = []int{-1} },
		"leg out of range":  func(k *Kind) { k.Legs = []Leg{{Upper: 1, Lower: 50, Fold: 1}} },
		"leg with no fold":  func(k *Kind) { k.Legs = []Leg{{Upper: 1, Lower: 2}} },
		"leg out of time":   func(k *Kind) { k.Legs = []Leg{{Upper: 1, Lower: 2, Fold: 1, Walk: 1.5}} },
		"leg bent too far":  func(k *Kind) { k.Legs = []Leg{{Upper: 1, Lower: 2, Fold: 1, Rest: [2]float64{math.NaN(), 0}}} },
		"no height":         func(k *Kind) { k.Stand = 0 },
		"no speed":          func(k *Kind) { k.Trot = math.NaN() },
		"a bite of no time": func(k *Kind) { k.Bite = &pose.Action{WindUp: 0.2, Recover: 0.2} },
	} {
		k := *Cinderhound
		spoil(&k)
		if k.Check() == nil {
			t.Errorf("%s: not found", name)
		}
	}
	k := *Cinderhound
	k.Head, k.Jaw, k.Tail, k.Bite = -1, -1, nil, nil
	if err := k.Check(); err != nil {
		t.Errorf("a creature with no head, jaw, tail or bite: %v", err)
	}
	a := Animator{Kind: &k}
	a.Settle(Motions["walk"])
	if s, _ := a.Stance(nil); len(s) != HoundBones || a.StartBite() {
		t.Error("a creature with no head moved wrongly, or bit")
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

func TestABite(t *testing.T) {
	a := Animator{Kind: Cinderhound}
	bite := Cinderhound.Bite
	if !a.StartBite() || a.StartBite() {
		t.Fatal("a bite did not start, or a second started over it")
	}
	landed, was := 0, 0.0
	var back, forward, open float64
	for i := 0; i < 200; i++ {
		a.Advance(Input{}, frame)
		act, phase, since := a.Biting()
		if act == nil {
			break
		}
		if act != bite || phase == pose.Idle {
			t.Fatalf("biting: %v, %s", act, phase)
		}
		if bite.Lands(was, since) {
			landed++
			if a.Shift() < 0.15 {
				t.Errorf("at the hit it is thrown forwards by %.2f blocks", a.Shift())
			}
		}
		was = since
		back, forward = math.Min(back, a.Shift()), math.Max(forward, a.Shift())
		s, _ := a.Stance(nil)
		open = math.Max(open, -s[HoundJaw][0].Angle)
	}
	if landed != 1 {
		t.Errorf("the bite landed %d times", landed)
	}
	if !(back < -0.1 && forward > 0.3 && open > 0.6) {
		t.Errorf("it drew back %.2f, went forwards %.2f, and opened its jaw %.2f", back, forward, open)
	}
	if act, _, _ := a.Biting(); act != nil || a.Shift() != 0 {
		t.Error("the bite did not end")
	}
	if !a.StartBite() {
		t.Error("it cannot bite again")
	}
	// What the bite reaches is judged as a sword's hit is.
	if !bite.Hits(bite.ReachWith(0), 2, 0) || bite.Hits(bite.ReachWith(0), 3, 0) || bite.Hits(bite.ReachWith(0), 0, 2) || bite.Hits(bite.ReachWith(0), -1, 0) {
		t.Error("the bite reaches the wrong places")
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
	if a != was {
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
	if none.StartBite() {
		t.Error("an animator with no kind bit")
	}
}

func TestStanceUsesTheRoomItIsGiven(t *testing.T) {
	a := Animator{Kind: Cinderhound}
	a.Settle(Motions["turn"])
	room := make(rig.Stance, 0, 64)
	s, _ := a.Stance(room)
	if len(s) != HoundBones || &s[0] != &room[:1][0] {
		t.Error("the stance was not written into the room given")
	}
	if s[HoundBody][1].Axis != rig.Yaw || !(s[HoundBody][1].Angle > 0 && s[HoundHead][0].Angle > s[HoundBody][1].Angle) {
		t.Errorf("turning right, the body bends %v and the head %v", s[HoundBody][1].Angle, s[HoundHead][0].Angle)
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
	// One moment of a watched bite is when the hit lands.
	a := Animator{Kind: Cinderhound}
	hits, was := 0, -1.0
	a.Watch(Motions["bite"], 8, 0.05, func(int) {
		act, _, since := a.Biting()
		if act == nil {
			t.Fatal("watched, the bite is over")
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
	b.Strike(Motions["bite"])
	if _, phase, since := b.Biting(); phase != pose.Striking || math.Abs(since-Cinderhound.Bite.HitTime()) > 1e-6 {
		t.Errorf("struck, the bite is in its %s at %v s", phase, since)
	}
	// Played over and over, it bites again after a rest.
	c := Animator{Kind: Cinderhound}
	begun, biting, rest := 0, false, 0.0
	for i := 0; i < int(6/frame); i++ {
		rest = c.Play(Motions["bite"], rest, frame)
		act, _, _ := c.Biting()
		if act != nil && !biting {
			begun++
		}
		biting = act != nil
	}
	if want := 6 / (Cinderhound.Bite.Length() + biteRest); math.Abs(float64(begun)-want) > 1.01 {
		t.Errorf("in 6 s it bit %d times, want about %.1f", begun, want)
	}
	d := Animator{Kind: Cinderhound}
	if d.Play(Motions["walk"], 0, frame); d.biting {
		t.Error("a walk began a bite")
	}
}

// At puts a bite at a moment, the same however often it is asked.
func TestABiteAtAMoment(t *testing.T) {
	var a Animator
	a.Kind = Cinderhound
	for _, at := range []float64{0, 0.2, Cinderhound.Bite.HitTime(), 0.5} {
		a.At(Motions["bite"], at)
		if bite, _, since := a.Biting(); bite == nil || math.Abs(since-at) > 1e-9 {
			t.Errorf("at %v s the bite is at %v s", at, since)
		}
	}
	a.At(Motions["bite"], Cinderhound.Bite.Length()+0.01)
	if bite, _, _ := a.Biting(); bite != nil {
		t.Error("past its end the bite still goes")
	}
	a.At(Motions["walk"], 0.3)
	if bite, _, _ := a.Biting(); bite != nil {
		t.Error("a walk bites")
	}
}

// At rebuilds a picked moment from the start, so a window snapshot does
// not depend on which moment was picked before it.
func TestAtRebuildsThePickedMoment(t *testing.T) {
	a := Animator{Kind: Cinderhound}
	a.At(Motions["bite"], 0.2)
	want, wantLift := a.Stance(nil)

	// Put all of the animator's carried state somewhere else before asking
	// for the same moment again, as successive -snap -at pictures do.
	for i := 0; i < 37; i++ {
		a.Advance(Input{Forward: Cinderhound.Trot, Turn: 1}, frame)
	}
	a.At(Motions["bite"], 0.2)
	got, gotLift := a.Stance(nil)
	if math.Abs(gotLift-wantLift) > 1e-12 || !reflect.DeepEqual(got, want) {
		t.Errorf("the same picked moment changed after another animation: lift %v, stance %v; want lift %v, stance %v", gotLift, got, wantLift, want)
	}
}
