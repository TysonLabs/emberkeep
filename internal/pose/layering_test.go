package pose

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// The layer mask and the crossfades of issue #202.

// swingClip is an upper-layer attack in the shape of design's swing v2:
// shifts of the legs and the hips on top of the movement, and the arm and
// the turn of the body set. Its "end" key sets the arm, so the swing does
// not end where Ready is: a crossfade has something to blend.
func swingClip(t testing.TB) *Action {
	t.Helper()
	a, err := ReadClip("swing.json", []byte(`{
  "$schema_version": 1,
  "action": "swing",
  "layer": "upper",
  "phases": {"windup_ms": 200, "strike_ms": 100, "recover_ms": 200},
  "hit_ms": 250,
  "keys": [
    {"ms": 0, "ease": "in-out", "joints": {}},
    {"ms": 150, "ease": "hold", "joints": {"Twist": 45, "HipTwist": 10, "ArmR": 110, "ElbowR": 70, "HipR": -5, "KneeR": 12, "KneeL": 6}},
    {"ms": 300, "ease": "in-out", "joints": {"Twist": -12, "ArmR": 72, "ElbowR": 10}},
    {"ms": 500, "joints": {"ArmR": 100}}
  ]
}`))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// useBlending puts a blending file in use for a test, and the built-in
// one back after it.
func useBlending(t *testing.T, b *Blending) {
	t.Helper()
	was := blending
	UseBlending(b)
	t.Cleanup(func() { UseBlending(was) })
}

// blendingOf reads a blending file for a test, with the swing as a clip
// it may name.
func blendingOf(t *testing.T, s string) *Blending {
	t.Helper()
	clips := AllClips()
	clips["swing"] = swingClip(t)
	b, err := ReadBlending("blending.json", []byte(s), clips)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// defaultMask is a default mask with every bone at 1 but those given.
func defaultMask(set map[string]float64) string {
	var parts []string
	for _, n := range BoneNames {
		w := 1.0
		if v, ok := set[n]; ok {
			w = v
		}
		parts = append(parts, fmt.Sprintf("%q: %v", n, w))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

var legBones = map[string]float64{"root": 0, "pelvis": 0, "thigh_r": 0, "shin_r": 0, "thigh_l": 0, "shin_l": 0}

// legs gives the joints of the legs and the hips' turn.
func legs(p *Pose) []float64 {
	return []float64{p.HipTwist, p.Hip[0], p.Hip[1], p.HipOut[0], p.HipOut[1], p.Knee[0], p.Knee[1]}
}

// upper gives the joints of the upper body.
func upper(p *Pose) []float64 {
	out := []float64{p.Twist, p.Lean, p.Roll, p.HeadYaw, p.HeadPitch, p.Wrist}
	for _, a := range [][2]float64{p.Arm, p.ArmOut, p.Elbow} {
		out = append(out, a[0], a[1])
	}
	return out
}

func same(a, b []float64, tol float64) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > tol {
			return false
		}
	}
	return true
}

// The shipped blending file changes nothing while the body stands: every
// shipped clip, watched and played over and over (through the crossfade
// after each playing), in third and first person, gives exactly the pose
// it gives with no masks and no crossfades.
func TestTheShippedBlendingChangesNothingStanding(t *testing.T) {
	shipped := blending
	if len(shipped.fades) == 0 || shipped.masks[maskDefault] == nil {
		t.Fatal("the shipped blending file has no crossfades or no default mask")
	}
	record := func(b *Blending) map[string][]float64 {
		UseBlending(b)
		defer UseBlending(shipped)
		out := map[string][]float64{}
		keep := func(name string, a *Animator) {
			p := a.Pose()
			fp, off := a.FirstPerson()
			out[name] = append(append(v1Fields(&p), v2Fields(&p)...), append(v1Fields(&fp), append(off[0][:], off[1][:]...)...)...)
		}
		n := 0
		for name, m := range Motions {
			if (m.Act == nil && m.Stance == nil) || m.Then.Forward != 0 || m.Then.Right != 0 {
				continue
			}
			n++
			var a Animator
			a.Watch(m, 9, 0.1, func(i int, _ Pose) { keep(fmt.Sprintf("%s watch %d", name, i), &a) })
			var c Animator
			c.Settle(m)
			clock := 0.0
			for i := 1; i <= 200; i++ {
				c.Play(m, clock, 1.0/60)
				clock += 1.0 / 60
				keep(fmt.Sprintf("%s play %d", name, i), &c)
			}
		}
		if n < len(Clips()) {
			t.Fatalf("%d clips played, want %d", n, len(Clips()))
		}
		return out
	}
	want := record(&Blending{})
	got := record(shipped)
	for name, w := range want {
		if g := got[name]; !same(g, w, 0) {
			t.Errorf("%s: the pose differs with the shipped blending file", name)
		}
	}
}

// settled gives an animator moving with an input for a second, in the
// Ready stance.
func settled(in Input) *Animator {
	var a Animator
	in.Ready = true
	for range 60 {
		a.Advance(in, 1.0/60)
	}
	return &a
}

// While the body walks, runs or sprints, an attack takes the upper body
// and the legs keep the stride: the default mask gives the legs and the
// hips 0, so the swing's shifts of the legs give way to the movement's
// own. The upper body is the swing as keyed. Standing, the shifts are
// laid as before.
func TestAnAttackWhileMovingKeepsTheStride(t *testing.T) {
	swing := swingClip(t)
	useBlending(t, blendingOf(t, `{"$schema_version": 1, "masks": {"default": `+defaultMask(legBones)+`}, "crossfades": []}`))
	none := &Blending{}
	for _, speed := range []float64{3, 9, 14} {
		in := Input{Forward: speed, Ground: true, Ready: true}
		a := settled(in)
		a.Start(swing)
		for range 12 { // into the held key, 150 ms to 300 ms
			a.Advance(in, 1.0/60)
		}
		p, under := a.Pose(), a.UnderStance()
		if !same(legs(&p), legs(&under), 1e-12) {
			t.Errorf("at %v blocks a second the legs are %v, the stride's are %v", speed, legs(&p), legs(&under))
		}
		UseBlending(none)
		keyed := a.Pose()
		UseBlending(blendingOf(t, `{"$schema_version": 1, "masks": {"default": `+defaultMask(legBones)+`}, "crossfades": []}`))
		if !same(upper(&p), upper(&keyed), 1e-12) {
			t.Errorf("at %v blocks a second the upper body is %v, the swing's is %v", speed, upper(&p), upper(&keyed))
		}
		if same(legs(&keyed), legs(&under), 1e-6) {
			t.Fatalf("at %v blocks a second the swing shifts no legs: the test shows nothing", speed)
		}
	}
	// Standing, the swing's shifts are laid on top of the stance.
	in := Input{Ground: true, Ready: true}
	a := settled(in)
	a.Start(swing)
	for range 12 {
		a.Advance(in, 1.0/60)
	}
	// Before the planted feet (#202) move the legs to keep the feet down.
	p, under := a.poseFK(), a.UnderStance()
	if got, want := p.Knee[Right]-under.Knee[Right], (12+10)*math.Pi/180; math.Abs(got-want) > 1e-9 {
		t.Errorf("standing, the right knee is %v over the movement, want the swing's and Ready's shifts, %v", got, want)
	}
}

// A clip's own mask changes the bones it names for that clip only, and a
// weight between 0 and 1 keeps that share of the clip while moving.
func TestAClipsOwnMaskWeighsItsBones(t *testing.T) {
	swing := swingClip(t)
	b := blendingOf(t, `{"$schema_version": 1, "masks": {"default": `+defaultMask(legBones)+`, "swing": {"torso": 0.5}}, "crossfades": []}`)
	if w := b.mask("swing"); w[boneNamed("torso")] != 0.5 || w[boneNamed("thigh_r")] != 0 || w[boneNamed("chest")] != 1 {
		t.Fatalf("the swing's mask is %v", w)
	}
	if w := b.mask("slash"); w[boneNamed("torso")] != 1 {
		t.Fatalf("the slash takes the swing's mask: %v", w)
	}
	in := Input{Forward: 9, Ground: true}
	var a Animator
	for range 60 {
		a.Advance(in, 1.0/60)
	}
	a.Start(swing)
	for range 12 {
		a.Advance(in, 1.0/60)
	}
	useBlending(t, &Blending{})
	keyed, under := a.Pose(), a.Under()
	UseBlending(b)
	p := a.Pose()
	if want := under.Twist + (keyed.Twist-under.Twist)*0.5; math.Abs(p.Twist-want) > 1e-12 {
		t.Errorf("the torso's twist is %v, want half the swing's, %v", p.Twist, want)
	}
	if p.Arm[Right] != keyed.Arm[Right] {
		t.Errorf("the arm is %v, want the swing's %v", p.Arm[Right], keyed.Arm[Right])
	}
}

// A dodge roll takes the whole body (issue #202): with no crossfade into
// the roll the attack snaps out, and the arms tuck into the ball with
// the legs. The attack goes on, unseen.
func TestADodgeTucksTheArmsOfAnAttack(t *testing.T) {
	swing := swingClip(t)
	useBlending(t, blendingOf(t, `{"$schema_version": 1, "masks": {"default": `+defaultMask(legBones)+`}, "crossfades": []}`))
	in := Input{Forward: 9, Ground: true}
	a := settled(in)
	a.Start(swing)
	for range 12 {
		a.Advance(in, 1.0/60)
	}
	in.Roll = 0.5 // the middle of the roll: fully tucked
	a.Advance(in, 1.0/60)
	p := a.Pose()
	if math.Abs(p.Arm[Right]-0.9) > 1e-9 {
		t.Errorf("in the roll the arm is %v, want the ball's 0.9", p.Arm[Right])
	}
	if act, _, _, _ := a.Acting(); act != swing {
		t.Errorf("in the roll the action is %v, want the swing going on", act)
	}
	if math.Abs(p.Hip[Right]-1.45) > 1e-9 || math.Abs(p.Knee[Left]-2.1) > 1e-9 {
		t.Errorf("in the roll the legs are %v, %v: they do not tuck", p.Hip[Right], p.Knee[Left])
	}
	// With no action the arms tuck too, as before.
	var b Animator
	b.Advance(Input{Ground: true, Roll: 0.5}, 1.0/60)
	if q := b.Pose(); math.Abs(q.Arm[Right]-0.9) > 1e-9 {
		t.Errorf("a roll with no action leaves the arm at %v, want the ball's 0.9", q.Arm[Right])
	}
}

// When an action ends, the body blends from its last key to what is under
// it over the crossfade time: half way through the time it is part of the
// way, and after it, all the way. With no time for the pair it snaps, as
// before.
func TestAnActionFadesOutOverTheCrossfade(t *testing.T) {
	swing := swingClip(t)
	end := func(b *Blending) *Animator {
		useBlending(t, b)
		var a Animator
		a.Start(swing)
		for i := 0; i < 40 && a.act != nil; i++ { // 500 ms: the end
			a.Advance(Input{Ground: true}, 1.0/60)
		}
		if a.act != nil {
			t.Fatal("the swing did not end")
		}
		return &a
	}
	last := 100 * math.Pi / 180
	a := end(&Blending{})
	if p, u := a.Pose(), a.Under(); p.Arm[Right] != u.Arm[Right] {
		t.Errorf("with no crossfade the arm is %v, want a snap to %v", p.Arm[Right], u.Arm[Right])
	}
	a = end(blendingOf(t, `{"$schema_version": 1, "masks": {"default": `+defaultMask(nil)+`}, "crossfades": [{"from": "swing", "to": "stand", "ms": 100}]}`))
	under := a.Under().Arm[Right]
	if p := a.Pose(); math.Abs(p.Arm[Right]-last) > 1e-9 {
		t.Errorf("as the swing ends the arm is %v, want its last key's %v", p.Arm[Right], last)
	}
	for range 3 { // 50 ms: half way, eased
		a.Advance(Input{Ground: true}, 1.0/60)
	}
	if p := a.Pose(); math.Abs(p.Arm[Right]-(last+under)/2) > 1e-9 {
		t.Errorf("half way through the crossfade the arm is %v, want %v", p.Arm[Right], (last+under)/2)
	}
	if from, share := a.Fading(); from != "swing" || math.Abs(share-0.5) > 1e-9 {
		t.Errorf("Fading gives %q, %v", from, share)
	}
	for range 4 {
		a.Advance(Input{Ground: true}, 1.0/60)
	}
	if p := a.Pose(); p.Arm[Right] != under {
		t.Errorf("after the crossfade the arm is %v, want %v", p.Arm[Right], under)
	}
}

// A swing that starts as the last ends fades from where the last left the
// body, over the time the file gives the pair, not the time into the
// stance.
func TestTheNextSwingFadesFromTheLast(t *testing.T) {
	swing := swingClip(t)
	useBlending(t, blendingOf(t, `{"$schema_version": 1, "masks": {"default": `+defaultMask(nil)+`}, "crossfades": [
		{"from": "swing", "to": "stand", "ms": 30}, {"from": "swing", "to": "swing", "ms": 100}]}`))
	var a Animator
	a.Start(swing)
	for a.act != nil {
		a.Advance(Input{Ground: true}, 1.0/60)
	}
	if !a.Start(swing) {
		t.Fatal("the next swing did not start")
	}
	if a.fade.length != 0.1 || !a.fade.on {
		t.Fatalf("the fade is %+v, want 100 ms from the last swing", a.fade)
	}
	a.Advance(Input{Ground: true}, 0.05-a.fade.since)
	// The new swing at 50 ms against the last swing's end, half way.
	var fresh Animator
	fresh.Start(swing)
	fresh.Advance(Input{Ground: true}, 0.05)
	UseBlending(&Blending{})
	b := fresh.Pose()
	UseBlending(blendingOf(t, `{"$schema_version": 1, "masks": {"default": `+defaultMask(nil)+`}, "crossfades": [
		{"from": "swing", "to": "stand", "ms": 30}, {"from": "swing", "to": "swing", "ms": 100}]}`))
	want := 100*math.Pi/180 + (b.Arm[Right]-100*math.Pi/180)*0.5
	if p := a.Pose(); math.Abs(p.Arm[Right]-want) > 1e-9 {
		t.Errorf("half way into the next swing the arm is %v, want %v", p.Arm[Right], want)
	}
}

// Starting an action partway through the last action's fade begins the
// new pair's whole crossfade. The elapsed time belonged to the fade back
// to standing, not to this newly started transition.
func TestANewActionTakesThePairsCrossfadeTime(t *testing.T) {
	swing := swingClip(t)
	useBlending(t, blendingOf(t, `{"$schema_version": 1, "masks": {"default": `+defaultMask(nil)+`}, "crossfades": [
		{"from": "swing", "to": "stand", "ms": 200}, {"from": "swing", "to": "swing", "ms": 100}]}`))
	var a Animator
	a.Start(swing)
	for a.act != nil {
		a.Advance(Input{Ground: true}, 1.0/60)
	}
	a.Advance(Input{Ground: true}, 0.075)
	if from, share := a.Fading(); from != "swing" || math.Abs(share-0.375) > 1e-9 {
		t.Fatalf("before the new action the fade is from %q at %v", from, share)
	}
	before := a.Pose()
	if !a.Start(swing) {
		t.Fatal("the new swing did not start")
	}
	// The same share of the way, now of the pair's 100 ms: no jump back.
	if from, share := a.Fading(); from != "swing" || math.Abs(share-0.375) > 1e-9 || math.Abs(a.fade.length-0.1) > 1e-12 {
		t.Fatalf("the new pair is from %q at %v over %v s", from, share, a.fade.length)
	}
	if after := a.Pose(); math.Abs(after.Arm[Right]-before.Arm[Right]) > 1e-12 {
		t.Errorf("the arm jumps from %v to %v as the next swing starts", before.Arm[Right], after.Arm[Right])
	}
	a.Advance(Input{Ground: true}, 0.05)
	if _, share := a.Fading(); math.Abs(share-0.875) > 1e-9 {
		t.Errorf("50 ms on in the pair's 100 ms fade the share is %v, want 0.875", share)
	}
}

// Each side of an action-to-action crossfade keeps its own layer mask.
// In particular, beginning the new action at share zero must not make the
// old held pose adopt the new action's mask.
func TestACrossfadeKeepsEachClipsOwnMask(t *testing.T) {
	swing := swingClip(t)
	b := blendingOf(t, `{"$schema_version": 1, "masks": {"default": `+defaultMask(nil)+`,
		"swing": {"upper_arm_r": 1}, "slash": {"upper_arm_r": 0}}, "crossfades": [
		{"from": "swing", "to": "walk", "ms": 200}, {"from": "swing", "to": "slash", "ms": 100}]}`)
	useBlending(t, b)
	in := Input{Forward: 9, Ground: true}
	a := settled(in)
	a.Start(swing)
	for a.act != nil {
		a.Advance(in, 1.0/60)
	}
	before := a.Pose()
	if math.Abs(before.Arm[Right]-a.Under().Arm[Right]) < 1e-6 {
		t.Fatal("the old clip does not differ from the movement: the test shows nothing")
	}
	if !a.Start(Slash) {
		t.Fatal("the slash did not start")
	}
	after := a.Pose()
	if math.Abs(after.Arm[Right]-before.Arm[Right]) > 1e-12 {
		t.Errorf("at the start of the fade the old arm changed from %v to %v under the new clip's mask", before.Arm[Right], after.Arm[Right])
	}
}

// From standing in Ready to walking, the stance's shifts of the legs give
// way to the stride over the crossfade time, and back the other way over
// its own time.
func TestReadyToWalkTakesTheCrossfadeTime(t *testing.T) {
	useBlending(t, blendingOf(t, `{"$schema_version": 1, "masks": {"default": `+defaultMask(legBones)+`}, "crossfades": [
		{"from": "ready", "to": "walk", "ms": 150}, {"from": "walk", "to": "ready", "ms": 300}]}`))
	a := settled(Input{Ground: true})
	walk := Input{Forward: 9, Ground: true, Ready: true}
	a.Advance(walk, 0.075)
	if math.Abs(a.layerMove-0.5) > 1e-9 {
		t.Errorf("75 ms into a 150 ms crossfade the legs are %v of the way to the stride", a.layerMove)
	}
	a.Advance(walk, 0.075)
	if a.layerMove != 1 {
		t.Errorf("after the crossfade the legs are %v of the way", a.layerMove)
	}
	a.Advance(Input{Ground: true, Ready: true}, 0.1)
	if math.Abs(a.layerMove-2.0/3) > 1e-9 {
		t.Errorf("100 ms into a 300 ms crossfade back the legs are %v of the way", a.layerMove)
	}
}

// A crossfade's time comes from the most exact entry.
func TestTheMostExactCrossfadeWins(t *testing.T) {
	b := blendingOf(t, `{"$schema_version": 1, "masks": {"default": `+defaultMask(nil)+`}, "crossfades": [
		{"from": "*", "to": "*", "ms": 10}, {"from": "*", "to": "ready", "ms": 20},
		{"from": "slash", "to": "*", "ms": 30}, {"from": "slash", "to": "ready", "ms": 40}]}`)
	for _, c := range []struct {
		from, to string
		want     float64
	}{{"slash", "ready", 0.04}, {"slash", "chop", 0.03}, {"chop", "ready", 0.02}, {"chop", "stand", 0.01}} {
		if got := b.crossfade(c.from, c.to); got != c.want {
			t.Errorf("%s to %s: %v, want %v", c.from, c.to, got, c.want)
		}
	}
	if got := (&Blending{}).crossfade("slash", "ready"); got != 0 {
		t.Errorf("with no file a crossfade takes %v", got)
	}
}

// A blending file is read strictly.
func TestABlendingFileIsReadStrictly(t *testing.T) {
	def := defaultMask(nil)
	clips := AllClips()
	for _, c := range []struct{ file, want string }{
		{`{"masks": {"default": ` + def + `}, "crossfades": []}`, `no $schema_version: this game reads version 1`},
		{`{"$schema_version": 2, "masks": {"default": ` + def + `}, "crossfades": []}`, "version 2"},
		{`{"$schema_version": 1, "masks": {}, "crossfades": []}`, `no "default"`},
		{`{"$schema_version": 1, "masks": {"default": {"head": 1}}, "crossfades": []}`, "names every bone"},
		{`{"$schema_version": 1, "masks": {"default": ` + def + `, "slash": {"tail": 1}}, "crossfades": []}`, `no bone called "tail"`},
		{`{"$schema_version": 1, "masks": {"default": ` + def + `, "slash": {"head": -0.5}}, "crossfades": []}`, "from 0 to 1"},
		{`{"$schema_version": 1, "masks": {"default": ` + def + `, "wave": {"head": 1}}, "crossfades": []}`, `"wave" is not a clip`},
		{`{"$schema_version": 1, "masks": {"default": ` + def + `}, "crossfades": [{"from": "wave", "to": "ready", "ms": 1}]}`, `from "wave"`},
		{`{"$schema_version": 1, "masks": {"default": ` + def + `}, "crossfades": [{"from": "ready", "to": "run", "ms": 1}]}`, `to "run"`},
		{`{"$schema_version": 1, "masks": {"default": ` + def + `}, "crossfades": [{"from": "walk", "to": "walk", "ms": 1}]}`, "no change"},
		{`{"$schema_version": 1, "masks": {"default": ` + def + `}, "crossfades": [{"from": "roll", "to": "ready", "ms": 1}]}`, `from "roll"`},
		{`{"$schema_version": 1, "masks": {"default": ` + def + `}, "crossfades": [{"from": "slash", "to": "ready"}]}`, `no "ms"`},
		{`{"$schema_version": 1, "masks": {"default": ` + def + `}, "crossfades": [{"from": "slash", "to": "ready", "ms": 2001}]}`, "from 0 to 2000"},
		{`{"$schema_version": 1, "masks": {"default": ` + def + `}, "crossfades": [{"from": "slash", "to": "ready", "ms": 1}, {"from": "slash", "to": "ready", "ms": 2}]}`, "twice"},
		{`{"$schema_version": 1, "masks": {"default": ` + def + `}, "crossfades": [], "extra": 1}`, "unknown field"},
	} {
		_, err := ReadBlending("blending.json", []byte(c.file), clips)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error with %q", c.file, err, c.want)
		}
	}
}

// -base lays a clip over a movement, and the legs walk under it; -then
// plays the next clip when the first ends, with its own crossfade time.
func TestABaseAndAChainPlay(t *testing.T) {
	m := Motions["slash"].OnBase(Motions["walk"])
	if m.Lead.Forward != 3 || !m.Lead.Ready || !m.Then.Ready || m.Act != Slash {
		t.Fatalf("slash on walk is %+v", m)
	}
	var a Animator
	a.Watch(m, 5, 0.1, func(i int, p Pose) {
		if u := a.UnderStance(); !same(legs(&p), legs(&u), 1e-12) {
			t.Errorf("moment %d: the legs are not the walk's", i)
		}
	})
	c := Motions["slash"].Chain(Motions["chop"], 0.08)
	if c.Period() != Slash.Length()+Chop.Length()+ActionRest || !c.OwnFade || c.Fade != 0.08 {
		t.Fatalf("slash then chop: period %v, fade %v %v", c.Period(), c.OwnFade, c.Fade)
	}
	var b Animator
	seen := 0
	b.Watch(c, 7, 0.1, func(i int, _ Pose) {
		seen++
		act, _, _, _ := b.Acting()
		if i == 6 && act != Chop {
			t.Errorf("at the end the action is %v, want the chop", act)
		}
	})
	if seen != 7 || b.crossfade("slash", "chop") != 0.08 {
		t.Errorf("%d moments, crossfade %v", seen, b.crossfade("slash", "chop"))
	}
	// The window's loop: the chop's input carries on after the slash.
	if in := c.Loop(Slash.Length() + 0.01); !in.Ready {
		t.Errorf("after the slash the body is %+v", in)
	}
	// Over a dodge roll the roll starts as the strike does.
	r := Motions["slash"].OnBase(Motions["roll"])
	if in := r.Loop(Slash.WindUp + RollTime/2); math.Abs(in.Roll-0.5) > 1e-9 {
		t.Errorf("half way through the roll the roll is %v", in.Roll)
	}
}

// The next part of a chain may be a loop/stance from a -data folder, not
// only an action. At the handoff it becomes the stance the animator lays,
// from the start of its own loop.
func TestAChainStartsItsNextStance(t *testing.T) {
	st := NewMove("chain-stance", 0.2)
	st.Loop, st.Blend = true, 0.1
	st.Keys[0].Set(JointNamed("ArmR"), 20)
	st.Keys[1].Set(JointNamed("ArmR"), 100)
	Moves[st.Name] = st
	t.Cleanup(func() { delete(Moves, st.Name) })

	m := Motions["slash"].Chain(moveMotion(st), 0)
	var a Animator
	var last Pose
	a.Watch(m, 3, 0.1, func(_ int, p Pose) { last = p })
	if a.stanceClip() != st {
		t.Fatalf("after the slash the stance is %s, want %s", a.stanceClip().Name, st.Name)
	}
	if got := last.Arm[Right] * 180 / math.Pi; got < 90 {
		t.Errorf("the next stance's arm is at %v degrees, want its ending pose", got)
	}
}

// When an action is followed by a movement rather than another action,
// its fade uses that movement's name. At the instant the action ends the
// animator has only seen the first part's input and cannot infer it.
func TestAChainFadesToTheMovementThatFollows(t *testing.T) {
	useBlending(t, blendingOf(t, `{"$schema_version": 1, "masks": {"default": `+defaultMask(nil)+`}, "crossfades": [
		{"from": "slash", "to": "walk", "ms": 80}]}`))
	m := Motions["slash"].Chain(Motions["walk"], -1)
	var a Animator
	a.Settle(m)
	a.Start(Slash)
	for a.act != nil {
		a.Advance(m.Then, StrikeFrame)
	}
	if from, _ := a.Fading(); from != "" {
		t.Fatalf("before the handoff an unconfigured fade from %q is running", from)
	}
	a.StartNext(m)
	if from, share := a.Fading(); from != "slash" || share != 0 || a.fade.length != 0.08 {
		t.Errorf("the fade to walk is from %q at %v and takes %v", from, share, a.fade.length)
	}
}
