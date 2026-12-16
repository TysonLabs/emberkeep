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
	if plain := WriteClip(Chop); strings.Contains(string(plain), "first_person") {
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
