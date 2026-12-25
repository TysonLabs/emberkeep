package creature

import (
	"math"
	"testing"
)

// apart is how far two moments of a creature are from each other: the
// most any bone's turn, or its place, differs.
func apart(a, b *Animator) float64 {
	sa, la := a.Stance(nil)
	sb, lb := b.Stance(nil)
	most := math.Max(math.Abs(la-lb), math.Max(math.Abs(a.Shift()-b.Shift()), math.Abs(a.Side()-b.Side())))
	most = math.Max(most, math.Abs(a.Squash()-b.Squash()))
	for i := range sa {
		for j := range sa[i] {
			most = math.Max(most, math.Abs(sa[i][j].Angle-sb[i][j].Angle))
		}
	}
	return most
}

// Every movement of every creature comes round to where it began: the step
// over the join is no larger than the steps inside the loop.
func TestLoopJoinsItsStart(t *testing.T) {
	slow := *Cinderhound // its walk is below the full stride's speed
	slow.Name, slow.Trot = "slow hound", 1
	for _, k := range append([]*Kind{&slow}, Kinds...) {
		for name, m := range Motions {
			if m.Attack {
				continue
			}
			l := NewLoop(k, m, nil, 0)
			if !(l.Length() > 0) || l.Length() > loopMost+1e-9 {
				t.Fatalf("%s %s: a loop of %v s", k.Name, name, l.Length())
			}
			n := int(math.Ceil(l.Length() * 60))
			step := l.Length() / float64(n)
			most := 0.0
			for i := 1; i < n; i++ {
				most = math.Max(most, apart(l.At(float64(i-1)*step), l.At(float64(i)*step)))
			}
			if join := apart(l.At(float64(n-1)*step), l.At(0)); join > most*1.05+1e-9 {
				t.Errorf("%s %s: the join steps %v; the largest step inside is %v", k.Name, name, join, most)
			}
			if off := apart(l.At(l.Length()*(1-1e-9)), l.At(0)); off > 1e-5 {
				t.Errorf("%s %s: the end is %v from the start", k.Name, name, off)
			}
		}
	}
}

// The loop moves as the game does: its stride covers the ground at the
// gait's own pace, whatever the breath was changed by.
func TestLoopKeepsTheGaitsPace(t *testing.T) {
	k := Cinderhound
	for _, name := range []string{"walk", "run", "turn"} {
		m := Motions[name]
		l := NewLoop(k, m, nil, 0)
		a := Animator{Kind: k}
		a.Settle(m)
		was := a.phase
		a.Advance(a.input(m), 0.01)
		game := math.Mod(a.phase-was+1, 1) / 0.01
		if got := l.strides / l.Length(); math.Abs(got-game) > 1e-3*game {
			t.Errorf("%s: %v strides a second; the game has %v", name, got, game)
		}
		own := breathRate * (1 + 1.5*a.run()) / (2 * math.Pi)
		if got := l.breaths / l.Length(); math.Abs(got/own-1) > 0.1 {
			t.Errorf("%s: %v breaths a second; its own pace is %v", name, got, own)
		}
	}
}

// An action plays whole, at its own length, and its last moment is held.
func TestLoopOfAnAction(t *testing.T) {
	k := Cinderhound
	c := k.AttackClip
	l := NewLoop(k, Motions["attack"], c, AttackRest)
	if want := c.Length() + AttackRest; l.Length() != want {
		t.Fatalf("the loop is %v s, want %v", l.Length(), want)
	}
	if got := l.At(c.Hit); math.Abs(got.attackAt-c.Hit) > 1e-12 {
		t.Fatalf("at the hit it is at %v", got.attackAt)
	}
	end, held := l.At(c.Length()), l.At(c.Length()+AttackRest/2)
	if end.Shift() != held.Shift() || !(held.Shift() > 1) {
		t.Fatalf("the rest is at %v, the end at %v", held.Shift(), end.Shift())
	}
	if l.At(0).Shift() != 0 {
		t.Fatal("it does not start where it stands")
	}
}

// A looping clip goes round a whole number of times.
func TestLoopOfALoopingClip(t *testing.T) {
	k := *Cinderhound
	b := []byte(`{"$schema_version":1,"action":"idle","layer":"full","loop":true,"blend_ms":100,"keys":[
		{"ms":0,"ease":"linear","joints":{"head.pitch":0}},
		{"ms":333,"ease":"linear","joints":{"head.pitch":12}},
		{"ms":1237,"joints":{"head.pitch":0}}]}`)
	c, err := k.ReadClip("idle.json", b)
	if err != nil {
		t.Fatal(err)
	}
	l := NewLoop(&k, Motion{}, c, AttackRest)
	rounds := l.Length() / c.Length()
	if math.Abs(rounds-math.Round(rounds)) > 1e-9 || rounds < 1 {
		t.Fatalf("%v rounds of the clip", rounds)
	}
	if off := apart(l.At(l.Length()*(1-1e-9)), l.At(0)); off > 1e-5 {
		t.Fatalf("the end is %v from the start", off)
	}
}
