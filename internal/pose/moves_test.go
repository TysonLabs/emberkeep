package pose

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

// A clip of a new movement that does not hit: a wave, with no phases and
// no hit, whose length is its last key's time.
const waveClip = `{
  "$schema_version": 1,
  "action": "wave",
  "layer": "upper",
  "keys": [
    {"ms": 0, "ease": "in-out", "joints": {}},
    {"ms": 400, "name": "hand up", "ease": "in-out", "joints": {"ArmR": 150, "ElbowR": 40}},
    {"ms": 900, "joints": {}}
  ]
}`

// builtInFiles gives the built-in clip files, by name, to add to.
func builtInFiles(t *testing.T) mapFS {
	t.Helper()
	out := mapFS{}
	for n := range Clips() {
		b, err := data.Animation.ReadFile("animation/" + n + ".json")
		if err != nil {
			t.Fatal(err)
		}
		out[n+".json"] = b
	}
	return out
}

// useMovesFor puts clips in use for a test, and the built-in ones back
// after it.
func useMovesFor(t *testing.T, clips map[string]*Action) {
	t.Helper()
	t.Cleanup(func() {
		builtIn, err := BuiltInClips()
		if err != nil {
			t.Fatal(err)
		}
		UseClips(builtIn)
	})
	UseClips(clips)
}

func TestAClipThatDoesNotHitHasNoPhases(t *testing.T) {
	a, err := ReadClip("wave.json", []byte(waveClip))
	if err != nil {
		t.Fatal(err)
	}
	if !a.NoHit || a.Hold || a.Loop {
		t.Fatalf("NoHit %v, Hold %v, Loop %v", a.NoHit, a.Hold, a.Loop)
	}
	if a.Length() != 0.9 {
		t.Errorf("length %v, want the last key's 0.9 s", a.Length())
	}
	if got := a.PhaseAt(0.5); got != Moving {
		t.Errorf("at 500 ms the phase is %v, want move", got)
	}
	if got := a.PhaseAt(0.9); got != Idle {
		t.Errorf("at the end the phase is %v, want idle", got)
	}
	// It is written without phases and hit, and reads back as written.
	out := WriteClip(a)
	if bytes.Contains(out, []byte("phases")) || bytes.Contains(out, []byte("hit_ms")) {
		t.Errorf("written with phases or a hit:\n%s", out)
	}
	b, err := ReadClip("wave.json", out)
	if err != nil {
		t.Fatalf("written %s\nread back: %v", out, err)
	}
	if again := WriteClip(b); !bytes.Equal(again, out) {
		t.Errorf("written twice differently:\n%s\n%s", out, again)
	}
	// With hold.
	held, err := ReadClip("wave.json", []byte(strings.Replace(waveClip, `"layer": "upper",`, `"layer": "upper", "hold": true,`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if !held.Hold || !bytes.Contains(WriteClip(held), []byte(`"hold": true`)) {
		t.Errorf("hold %v, written:\n%s", held.Hold, WriteClip(held))
	}
}

func TestANewClipIsReadStrictly(t *testing.T) {
	swap := func(from, to string) string {
		if !strings.Contains(waveClip, from) {
			t.Fatalf("the wave has no %q", from)
		}
		return strings.Replace(waveClip, from, to, 1)
	}
	for _, c := range []struct{ what, file, want string }{
		{"phases without a hit", swap(`"layer": "upper",`, `"layer": "upper", "phases": {"windup_ms": 300, "strike_ms": 300, "recover_ms": 300},`), "no hit_ms"},
		{"a hit without phases", swap(`"layer": "upper",`, `"layer": "upper", "hit_ms": 300,`), "no phases"},
		{"hold false", swap(`"layer": "upper",`, `"layer": "upper", "hold": false,`), "hold is written only"},
		{"hold on a loop", swap(`"layer": "upper",`, `"layer": "upper", "loop": true, "blend_ms": 100, "hold": true,`), "no hold"},
		{"the last key at 0", swap(`{"ms": 900, "joints": {}}`, `{"ms": 0, "joints": {}}`), "after 0 ms"},
		{"one key", swap(`{"ms": 0, "ease": "in-out", "joints": {}},`, ``), "first key is at 0"},
		{"a joint misspelled", swap(`"ArmR": 150`, `"ArmRR": 150`), "no joint called"},
	} {
		_, err := ReadClip("animation/wave.json", []byte(c.file))
		if err == nil || !strings.Contains(err.Error(), c.want) || !strings.HasPrefix(err.Error(), "animation/wave.json: ") {
			t.Errorf("%s: %v, want the file and %q", c.what, err, c.want)
		}
	}
}

func TestBuiltInActionsKeepTheirRules(t *testing.T) {
	slash, _ := data.Animation.ReadFile("animation/slash.json")
	noHit := string(slash)
	start, end := strings.Index(noHit, `  "phases"`), strings.Index(noHit, `  "keys"`)
	noHit = noHit[:start] + noHit[end:]
	for _, c := range []struct{ what, file, want string }{
		{"no phases and no hit", noHit, "slash is a built-in action: it has phases and a hit_ms"},
		{"a hold", strings.Replace(string(slash), `"hit_ms": 332,`, `"hit_ms": 332, "hold": true,`, 1), "slash is a built-in action: it has no hold"},
	} {
		files := builtInFiles(t)
		files["slash.json"] = []byte(c.file)
		if _, err := LoadClips(files); err == nil || !strings.Contains(err.Error(), "slash.json: "+c.want) {
			t.Errorf("%s: %v, want %q", c.what, err, c.want)
		}
	}
}

func TestANewMovementsName(t *testing.T) {
	for name, want := range map[string]string{
		"run":  "run is a movement of the code",
		"Wave": "small letters",
		"9up":  "small letters",
	} {
		files := builtInFiles(t)
		files[name+".json"] = []byte(strings.Replace(waveClip, `"wave"`, `"`+name+`"`, 1))
		if _, err := LoadClips(files); err == nil || !strings.Contains(err.Error(), name+".json: ") || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", name, err, want)
		}
	}
	files := builtInFiles(t)
	files["cheer-2.json"] = []byte(strings.Replace(waveClip, `"wave"`, `"cheer-2"`, 1))
	if _, err := LoadClips(files); err != nil {
		t.Errorf("cheer-2: %v", err)
	}
}

func TestANewClipFileIsANewMovement(t *testing.T) {
	files := builtInFiles(t)
	files["wave.json"] = []byte(waveClip)
	clips, err := LoadClips(files)
	if err != nil {
		t.Fatal(err)
	}
	useMovesFor(t, clips)
	wave := Moves["wave"]
	m, listed := Motions["wave"]
	if wave == nil || !listed || m.Act != wave {
		t.Fatalf("wave: move %v, listed %v", wave, listed)
	}
	if m.Lead.Ready {
		t.Error("a clip that does not hit is played from standing, not from Ready")
	}
	if AllClips()["wave"] != wave || Clips()["wave"] != nil {
		t.Error("the wave is in AllClips and not in the built-in Clips")
	}
	if wave.ShowsHit() || Slash.ShowsHit() != true || Block.ShowsHit() {
		t.Error("ShowsHit: the wave and the block show no hit; the slash does")
	}
	// Read again, the wave keeps its *Action and takes the new keys.
	files["wave.json"] = []byte(strings.Replace(waveClip, `"ms": 900`, `"ms": 1200`, 1))
	if clips, err = LoadClips(files); err != nil {
		t.Fatal(err)
	}
	UseClips(clips)
	if Moves["wave"] != wave || wave.Length() != 1.2 {
		t.Errorf("read again: the same action %v, length %v", Moves["wave"] == wave, wave.Length())
	}
	// Taken away, it is no longer a movement.
	delete(files, "wave.json")
	if clips, err = LoadClips(files); err != nil {
		t.Fatal(err)
	}
	UseClips(clips)
	if _, listed := Motions["wave"]; listed || Moves["wave"] != nil {
		t.Error("the wave is still a movement after its file went")
	}
	if _, ok := Motions["slash"]; !ok {
		t.Error("the slash went too")
	}
}

func TestANewClipWithAHitIsAnAttack(t *testing.T) {
	cast, _ := data.Animation.ReadFile("animation/cast.json")
	files := builtInFiles(t)
	files["jab.json"] = []byte(strings.Replace(string(cast), `"action": "cast"`, `"action": "jab"`, 1))
	clips, err := LoadClips(files)
	if err != nil {
		t.Fatal(err)
	}
	useMovesFor(t, clips)
	jab := Moves["jab"]
	if jab == nil || jab.NoHit || !Motions["jab"].Lead.Ready {
		t.Fatalf("jab: %+v, from Ready %v", jab, Motions["jab"].Lead.Ready)
	}
	if !jab.ShowsHit() || jab.Reach != 0 {
		t.Errorf("a new attack shows its hit (%v) but reaches nothing (%v): its shape is code", jab.ShowsHit(), jab.Reach)
	}
	var a Animator
	a.Start(jab)
	if a.act.Lands(0, jab.Length()) {
		t.Error("a new movement's hit lands: it has no reach in the code")
	}
}

func TestAClipThatHoldsStaysAtItsLastPose(t *testing.T) {
	src := strings.Replace(waveClip, `"layer": "upper",`, `"layer": "upper", "hold": true,`, 1)
	src = strings.Replace(src, `{"ms": 900, "joints": {}}`, `{"ms": 900, "joints": {"ArmR": 100}}`, 1)
	for _, hold := range []bool{false, true} {
		s := src
		if !hold {
			s = strings.Replace(s, `"hold": true,`, ``, 1)
		}
		files := builtInFiles(t)
		files["wave.json"] = []byte(s)
		clips, err := LoadClips(files)
		if err != nil {
			t.Fatal(err)
		}
		useMovesFor(t, clips)
		wave := Moves["wave"]
		stand := Input{Ground: true}
		var a Animator
		settle(&a, stand, 1)
		under := a.Pose()
		if !a.Start(wave) {
			t.Fatal("the wave does not start")
		}
		settle(&a, stand, 0.4)
		if got := deg(a.Pose(), "ArmR"); math.Abs(got-150) > 1e-6 {
			t.Errorf("hold %v: ArmR at the key is %v, want 150", hold, got)
		}
		settle(&a, stand, 1)
		act, _, _, _ := a.Acting()
		got := deg(a.Pose(), "ArmR")
		switch {
		case hold && (act != wave || !a.Held() || math.Abs(got-100) > 1e-6):
			t.Errorf("held: act %v, held %v, ArmR %v, want the last key's 100", act, a.Held(), got)
		case !hold && (act != nil || math.Abs(got-deg(under, "ArmR")) > 1e-6):
			t.Errorf("not held: act %v, ArmR %v, want the stand's %v", act, got, deg(under, "ArmR"))
		}
		if hold {
			if a.Start(wave) {
				t.Error("a held clip is started over without a Stop")
			}
			a.Stop()
			if !a.Start(wave) {
				t.Error("the wave does not start after Stop")
			}
		}
	}
}

func TestAClipThatHoldsUsesTheLastKeyAfterHoldEasing(t *testing.T) {
	a := NewMove("wave", 0.9)
	a.Hold = true
	a.Keys[0].Ease = Hold
	a.Keys[0].Set(JointNamed("ArmR"), 20)
	a.Keys[1].Set(JointNamed("ArmR"), 100)

	var anim Animator
	if !anim.Start(a) {
		t.Fatal("the wave does not start")
	}
	settle(&anim, Input{Ground: true}, 1)
	if got := deg(anim.Pose(), "ArmR"); !anim.Held() || math.Abs(got-100) > 1e-6 {
		t.Errorf("held %v, ArmR %v; want the last key's 100 after the hold easing", anim.Held(), got)
	}
}

func TestANewLoopIsHeldAsAStance(t *testing.T) {
	loop := strings.Replace(waveClip, `"layer": "upper",`, `"layer": "upper", "loop": true, "blend_ms": 100,`, 1)
	files := builtInFiles(t)
	files["wave.json"] = []byte(loop)
	clips, err := LoadClips(files)
	if err != nil {
		t.Fatal(err)
	}
	useMovesFor(t, clips)
	m := Motions["wave"]
	if m.Stance != Moves["wave"] || m.Act != nil {
		t.Fatalf("the loop is shown as %+v", m)
	}
	var a Animator
	a.Settle(m)
	a.pass(m.Then, 0.4)
	if got := deg(a.Pose(), "ArmR"); math.Abs(got-150) > 1e-6 {
		t.Errorf("ArmR at the loop's key is %v, want 150", got)
	}
	// The game's own animator still takes the body into Ready.
	var b Animator
	b.Settle(Motions["ready"])
	if got, want := deg(b.Pose(), "ArmR"), readyValue(t, "ArmR"); math.Abs(got-want) > 1e-6 {
		t.Errorf("Ready's ArmR %v, want %v", got, want)
	}
}

func TestARemovedNewLoopDoesNotStayInAnAnimator(t *testing.T) {
	loop := strings.Replace(waveClip, `"layer": "upper",`, `"layer": "upper", "loop": true, "blend_ms": 100,`, 1)
	files := builtInFiles(t)
	files["wave.json"] = []byte(loop)
	clips, err := LoadClips(files)
	if err != nil {
		t.Fatal(err)
	}
	useMovesFor(t, clips)

	var a Animator
	a.Settle(Motions["wave"])
	if a.stanceClip() != Moves["wave"] {
		t.Fatal("the animator did not settle into the wave loop")
	}
	builtIn, err := BuiltInClips()
	if err != nil {
		t.Fatal(err)
	}
	UseClips(builtIn) // as a successful -data reload after wave.json is removed
	if a.stanceClip() != Ready {
		t.Error("the animator keeps the removed wave loop instead of Ready")
	}
}

func TestEditingAClipThatDoesNotHit(t *testing.T) {
	files := builtInFiles(t)
	files["wave.json"] = []byte(waveClip)
	clips, err := LoadClips(files)
	if err != nil {
		t.Fatal(err)
	}
	useMovesFor(t, clips)
	wave := Moves["wave"]
	for what, err := range map[string]error{"hit": wave.SetHit(0.3), "wind-up": wave.EndWindUp(0.3), "strike": wave.EndStrike(0.3)} {
		if err == nil || !strings.Contains(err.Error(), "does not hit") {
			t.Errorf("moving the %s: %v", what, err)
		}
	}
	if err := wave.EndAt(0.3); err == nil {
		t.Error("the wave ends before its last key but one")
	}
	if err := wave.EndAt(0.7); err != nil || wave.Length() != 0.7 || wave.Keys[2].At != 0.7 {
		t.Errorf("ending at 700 ms: %v, length %v", err, wave.Length())
	}
	if err := wave.SetHold(true); err != nil || !wave.Hold {
		t.Errorf("hold: %v", err)
	}
	if err := Slash.SetHold(true); err == nil || Slash.Hold {
		t.Error("the slash holds")
	}
	if err := Ready.SetHold(true); err == nil || Ready.Hold {
		t.Error("Ready holds")
	}
	// Undo brings hold back too.
	s := wave.State()
	_ = wave.SetHold(false)
	wave.SetState(s)
	if !wave.Hold {
		t.Error("SetState does not bring the hold back")
	}
}
