package pose

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

// clipWithFP reads a built-in clip file with a first-person block added.
func clipWithFP(t *testing.T, name, block string) (*Action, error) {
	t.Helper()
	b, err := data.Animation.ReadFile("animation/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := ReadClip(name+".json", b)
	if err != nil {
		t.Fatal(err)
	}
	st := plain.State()
	st.FP = nil
	plain.SetState(st)
	s := strings.TrimRight(string(WriteClip(plain)), "\n")
	s = strings.TrimSuffix(s, "}") + ",\n  \"first_person\": " + block + "\n}\n"
	return ReadClip(name+".json", []byte(s))
}

// useFP gives a clip in play a first-person block for one test.
func useFP(t *testing.T, a *Action, block string) {
	t.Helper()
	c, err := clipWithFP(t, a.Name, block)
	if err != nil {
		t.Fatal(err)
	}
	was := a.State()
	t.Cleanup(func() { a.SetState(was) })
	s := a.State()
	s.FP = c.FP
	a.SetState(s)
}

const slashFP = `{"keys": [
	{"ms": 0, "ease": "linear", "joints": {"ElbowR": 10}, "right": {"forward": 0}},
	{"ms": 300, "name": "turn the blade", "ease": "linear", "joints": {"ElbowR": 10, "Wrist": -20}, "right": {"forward": 0.6, "scale": 1.2}, "left": {"yaw": -15}},
	{"ms": 660, "joints": {"ElbowR": 10}, "right": {"forward": 0}}
]}`

func TestAFirstPersonBlockReadsAndWritesBackTheSame(t *testing.T) {
	a, err := clipWithFP(t, "slash", slashFP)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.FP) != 3 || a.FP[1].Name != "turn the blade" {
		t.Fatalf("read %d first-person keys: %+v", len(a.FP), a.FP)
	}
	if v, ok := a.FP[1].Place(0, PlaceChannel("scale")); !ok || v != 1.2 {
		t.Errorf("right scale at the second key: %v %v", v, ok)
	}
	if _, ok := a.FP[1].Place(1, PlaceChannel("forward")); ok {
		t.Error("the left arm's forward is set, but the file leaves it out")
	}
	once := WriteClip(a)
	b, err := ReadClip("slash.json", once)
	if err != nil {
		t.Fatalf("written and read again: %v\n%s", err, once)
	}
	if twice := WriteClip(b); string(twice) != string(once) {
		t.Errorf("written twice differs:\n%s\n---\n%s", once, twice)
	}
	if plain := WriteClip(Cast); strings.Contains(string(plain), "first_person") {
		t.Error("a clip with no block writes one")
	}
}

func TestAWrongFirstPersonBlockIsRefused(t *testing.T) {
	for _, c := range []struct{ name, block, says string }{
		{"one key", `{"keys": [{"ms": 0, "joints": {}}]}`, "at least two keys"},
		{"a leg", `{"keys": [{"ms": 0, "ease": "linear", "joints": {"KneeR": 5}}, {"ms": 660, "joints": {}}]}`, "not the legs"},
		{"an unknown placement", `{"keys": [{"ms": 0, "ease": "linear", "joints": {}, "right": {"fov": 1}}, {"ms": 660, "joints": {}}]}`, `no placement called "fov"`},
		{"a scale too small", `{"keys": [{"ms": 0, "ease": "linear", "joints": {}, "left": {"scale": 0.1}}, {"ms": 660, "joints": {}}]}`, "left scale is 0.1"},
		{"a late first key", `{"keys": [{"ms": 10, "ease": "linear", "joints": {}}, {"ms": 660, "joints": {}}]}`, "first key is at 0 ms"},
		{"an early last key", `{"keys": [{"ms": 0, "ease": "linear", "joints": {}}, {"ms": 600, "joints": {}}]}`, "last key is at the end, 660 ms"},
		{"keys out of order", `{"keys": [{"ms": 0, "ease": "linear", "joints": {}}, {"ms": 400, "ease": "linear", "joints": {}}, {"ms": 300, "ease": "linear", "joints": {}}, {"ms": 660, "joints": {}}]}`, "not after the key before"},
		{"an unknown field", `{"keys": [{"ms": 0, "ease": "linear", "joints": {}}, {"ms": 660, "joints": {}}], "hit_ms": 300}`, "hit_ms"},
	} {
		if _, err := clipWithFP(t, "slash", c.block); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error saying %q", c.name, err, c.says)
		}
	}
}

func TestFirstPersonKeysChangeOnlyTheFirstPersonView(t *testing.T) {
	fight := Input{Ground: true, Ready: true}
	var plain Animator
	settle(&plain, fight, 1)
	plain.Start(Slash)
	settle(&plain, fight, 0.15)
	before := plain.Pose()

	useFP(t, Slash, slashFP)
	var a Animator
	settle(&a, fight, 1)
	a.Start(Slash)
	settle(&a, fight, 0.15)
	third := a.Pose()
	first, off := a.FirstPerson()
	if deg(third, "ElbowR") != deg(before, "ElbowR") {
		t.Errorf("third person changed: ElbowR %v, was %v", deg(third, "ElbowR"), deg(before, "ElbowR"))
	}
	if got := deg(first, "ElbowR"); math.Abs(got-10) > 1e-6 {
		t.Errorf("first person ElbowR is %v, want the block's 10", got)
	}
	_, _, _, since := a.Acting()
	share := since / 0.3
	if got, want := off[0][PlaceChannel("forward")], 0.6*share; math.Abs(got-want) > 1e-6 {
		t.Errorf("right forward at %v s is %v, want %v", since, got, want)
	}
	if got, want := off[0][PlaceChannel("scale")], 1+0.2*share; math.Abs(got-want) > 1e-6 {
		t.Errorf("right scale is %v, want %v", got, want)
	}
	if got := off[1][PlaceChannel("forward")]; got != 0 {
		t.Errorf("left forward is %v, but no key sets it", got)
	}
	if p2, off2 := a.FirstPerson(); p2 != first || off2 != off {
		t.Error("asking twice changes the answer")
	}
}

func TestReadysFirstPersonBlockFadesWithReady(t *testing.T) {
	end := Ready.Length() * 1000
	useFP(t, Ready, fmt.Sprintf(`{"keys": [
		{"ms": 0, "ease": "linear", "joints": {"ElbowL": 40}, "left": {"up": -0.3}},
		{"ms": %v, "joints": {"ElbowL": 40}, "left": {"up": -0.3}}
	]}`, end))
	var a, calm Animator
	settle(&a, Input{Ground: true, Ready: true}, 2)
	settle(&calm, Input{Ground: true}, 2)
	p, off := a.FirstPerson()
	if got := off[1][PlaceChannel("up")]; math.Abs(got+0.3) > 1e-6 {
		t.Errorf("in Ready the left arm's up is %v, want -0.3", got)
	}
	if got := deg(p, "ElbowL"); math.Abs(got-40) > 1e-6 {
		t.Errorf("in Ready first person ElbowL is %v, want 40", got)
	}
	if _, off := calm.FirstPerson(); off != NoOffsets {
		t.Errorf("out of Ready the placement moved: %v", off)
	}
	half := Animator{}
	settle(&half, Input{Ground: true}, 2)
	settle(&half, Input{Ground: true, Ready: true}, Ready.Blend/2)
	w, _ := half.Stance()
	if _, off := half.FirstPerson(); math.Abs(off[1][PlaceChannel("up")]+0.3*ease(w)) > 1e-6 {
		t.Errorf("halfway into Ready the left up is %v, want %v", off[1][PlaceChannel("up")], -0.3*ease(w))
	}
}

func TestEndingAClipMovesItsFirstPersonEnd(t *testing.T) {
	a, err := clipWithFP(t, "slash", slashFP)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.EndAt(0.31); err == nil {
		t.Error("the clip ended before its first-person block's last key but one")
	}
	if err := a.EndAt(0.7); err != nil {
		t.Fatal(err)
	}
	if got := a.FP[len(a.FP)-1].At; got != a.Length() {
		t.Errorf("the first-person end is at %v, the clip's at %v", got, a.Length())
	}
	if _, err := ReadClip("slash.json", WriteClip(a)); err != nil {
		t.Errorf("after ending later: %v", err)
	}
}

func TestAddingAFirstPersonKeyKeepsTheView(t *testing.T) {
	a, err := clipWithFP(t, "slash", slashFP)
	if err != nil {
		t.Fatal(err)
	}
	tr := a.Track(true)
	keys := len(a.Keys)
	var under Pose
	at := 0.15
	before, beforeOff := under, NoOffsets
	layFP(a.FP, at, &before, &beforeOff)
	i, err := tr.AddKey(at, under, NoOffsets)
	if err != nil {
		t.Fatal(err)
	}
	after, afterOff := under, NoOffsets
	layFP(a.FP, at, &after, &afterOff)
	if after != before || afterOff != beforeOff {
		t.Errorf("adding a key changed the view: %v %v, was %v %v", after, afterOff, before, beforeOff)
	}
	if _, ok := a.FP[i].Place(0, PlaceChannel("forward")); !ok {
		t.Error("the new key does not hold the right forward the keys either side set")
	}
	if _, ok := a.FP[i].Place(1, PlaceChannel("forward")); ok {
		t.Error("the new key holds the left forward, which no key sets")
	}
	if len(a.Keys) != keys {
		t.Errorf("the clip's own keys changed: %d", len(a.Keys))
	}
}

func TestTheFirstPersonTrackKeepsItsRules(t *testing.T) {
	a, err := clipWithFP(t, "slash", slashFP)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Track(true).KeyJoint(1, JointNamed("KneeR"), 10, Pose{}); err == nil || !strings.Contains(err.Error(), "not the legs") {
		t.Errorf("a leg keyed in first person: %v", err)
	}
	if err := a.Track(false).KeyPlace(1, 0, 0, 0.3); err == nil {
		t.Error("a placement keyed in the clip's own keys")
	}
	if err := a.Track(true).KeyPlace(1, 0, PlaceChannel("scale"), 9); err != nil {
		t.Fatal(err)
	} else if v, _ := a.FP[1].Place(0, PlaceChannel("scale")); v != 3 {
		t.Errorf("a scale of 9 is kept as %v, want its most, 3", v)
	}
	if err := a.Track(true).MoveKey(1, 0.25); err != nil || a.FP[1].At != 0.25 {
		t.Errorf("moving a first-person key: %v, at %v", err, a.FP[1].At)
	}
	if err := a.Track(true).DeleteKey(1); err != nil || len(a.FP) != 2 {
		t.Errorf("deleting a first-person key: %v, %d left", err, len(a.FP))
	}
	var none Action
	none = *Chop
	none.FP = nil
	none.Track(true).Ensure()
	if len(none.FP) != 2 || none.FP[1].At != none.Length() {
		t.Errorf("Ensure made %+v", none.FP)
	}
}

func TestUnderFirstPersonLeavesOutTheBlockKeyed(t *testing.T) {
	useFP(t, Slash, slashFP)
	fight := Input{Ground: true, Ready: true}
	var a Animator
	settle(&a, fight, 1)
	a.Start(Slash)
	settle(&a, fight, 0.15)
	p, off := a.UnderFirstPerson(Slash)
	if off[0][PlaceChannel("forward")] != 0 {
		t.Errorf("under the slash's block the right forward is %v", off[0][PlaceChannel("forward")])
	}
	if math.Abs(deg(p, "ElbowR")-10) < 1e-6 {
		t.Error("under the slash's block the elbow is the block's")
	}
	if p2, _ := a.FirstPerson(); math.Abs(deg(p2, "ElbowR")-10) > 1e-6 {
		t.Error("UnderFirstPerson changed the animator")
	}
}

func TestTheGaitLetsTheBobBackInOverTheRecovery(t *testing.T) {
	fight := Input{Ground: true, Ready: true}
	var a Animator
	settle(&a, fight, 1)
	before := a.Gait().Clock
	if g := a.Gait(); g.Settled != 1 || before < 0.99 {
		t.Fatalf("at rest: %+v", g)
	}
	a.Start(Slash)
	settle(&a, fight, Slash.WindUp+Slash.Strike/2)
	if g := a.Gait(); g.Settled != 0 {
		t.Errorf("in the strike the bob is %v back", g.Settled)
	}
	settle(&a, fight, Slash.Strike/2+Slash.Recover/2)
	if g := a.Gait(); math.Abs(g.Settled-0.5) > 0.05 {
		t.Errorf("halfway through the recovery the bob is %v back, want about 0.5", g.Settled)
	}
	var w Animator
	settle(&w, Input{Ground: true, Forward: 4.3}, 1)
	if g := w.Gait(); g.Moving < 0.9 || math.Abs(g.Speed-4.3) > 0.3 {
		t.Errorf("walking: %+v", g)
	}
}

func TestReducedTravelMovesAnActionPartOfTheWay(t *testing.T) {
	fight := Input{Ground: true, Ready: true}
	var a Animator
	settle(&a, fight, 1)
	rest, _ := a.FirstPerson()
	a.Start(Slash)
	settle(&a, fight, Slash.WindUp)
	full, _ := a.FirstPerson()
	part, _ := a.FirstPersonTravel(0.6)
	for _, j := range []string{"ArmR", "ArmOutR", "Wrist"} {
		if d := deg(full, j) - deg(rest, j); math.Abs(d) > 1 {
			if got, want := deg(part, j)-deg(rest, j), 0.6*d; math.Abs(got-want) > 0.6*math.Abs(d)*0.05+0.5 {
				t.Errorf("%s moves %v with Reduced motion, want about %v of %v", j, got, want, d)
			}
		}
	}
	third := a.Pose()
	a.FirstPersonTravel(0.6)
	if a.Pose() != third {
		t.Error("FirstPersonTravel changed the third-person pose")
	}
}

func TestAFirstPersonLeanReplacesTheBodysLean(t *testing.T) {
	fight := Input{Ground: true, Ready: true}
	act := *Slam
	act.Keys = append([]Key(nil), Slam.Keys...)
	act.FP = append([]Key(nil), Slam.FP...)
	slam := &act
	var a Animator
	settle(&a, fight, 1)
	a.Start(slam)
	settle(&a, fight, slam.HitTime())
	body := deg(a.Pose(), "Lean")
	if math.Abs(body) < 5 {
		t.Fatalf("the slam's body lean is %v: the test needs one", body)
	}
	fp := slam.Track(true)
	i := fp.KeyAt(slam.HitTime())
	if i < 0 {
		var err error
		if i, err = fp.AddKey(slam.HitTime(), a.Under(), NoOffsets); err != nil {
			t.Fatal(err)
		}
	}
	for k := range fp.Keys() { // as design keys it: Lean 0 on every key
		if err := fp.KeyJoint(k, JointNamed("Lean"), 0, a.Pose()); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := fp.Keys()[i].Value(JointNamed("Lean")); got != 0 {
		t.Errorf("the key holds %v, want the 0 shown", got)
	}
	f, _ := a.FirstPerson()
	if got := deg(f, "Lean"); math.Abs(got) > 0.01 {
		t.Errorf("a first-person Lean of 0 shows %v: the body's %v was added", got, body)
	}
	if got := deg(a.Pose(), "Lean"); math.Abs(got-body) > 1e-9 {
		t.Errorf("the third-person lean went from %v to %v", body, got)
	}
}
