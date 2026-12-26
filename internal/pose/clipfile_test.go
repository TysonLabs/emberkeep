package pose

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
)

var update = flag.Bool("update", false, "write today's actions to data/animation as clip files")

// legacyGrip and legacyAction are the actions as the code held them before
// clip files (issue #131), with the code that laid them over a pose. They
// are kept to prove the clip files play exactly as the game did. When
// design re-poses an action in the playground, take it out of legacy: its
// file is then the only truth.
type legacyGrip struct {
	Arm, ArmOut, Elbow [2]float64
	Wrist, Twist, Lean float64
}

type legacyAction struct {
	WindUp, Strike, Recover, HitAt float64
	Wound, Struck                  legacyGrip
	Arms                           [2]bool
}

var legacy = map[string]legacyAction{
	"slash": {WindUp: 0.22, Strike: 0.14, Recover: 0.30, HitAt: 0.8, Arms: [2]bool{true, false},
		Wound:  legacyGrip{Arm: [2]float64{0.5, 0}, ArmOut: [2]float64{1.3, 0}, Elbow: [2]float64{1.3, 0}, Wrist: 0.2, Twist: 0.75},
		Struck: legacyGrip{Arm: [2]float64{1.25, 0}, ArmOut: [2]float64{0.1, 0}, Elbow: [2]float64{0.25, 0}, Wrist: -1.5, Twist: -0.45, Lean: 0.12}},
	"chop": {WindUp: 0.30, Strike: 0.13, Recover: 0.38, HitAt: 0.9, Arms: [2]bool{true, false},
		Wound:  legacyGrip{Arm: [2]float64{2.6, 0}, ArmOut: [2]float64{0.15, 0}, Elbow: [2]float64{1.1, 0}, Wrist: 0.5, Twist: 0.15, Lean: -0.12},
		Struck: legacyGrip{Arm: [2]float64{0.95, 0}, ArmOut: [2]float64{0.05, 0}, Elbow: [2]float64{0.2, 0}, Wrist: -1.25, Twist: -0.1, Lean: 0.28}},
	"thrust": {WindUp: 0.20, Strike: 0.10, Recover: 0.28, HitAt: 0.9, Arms: [2]bool{true, false},
		Wound:  legacyGrip{Arm: [2]float64{-0.55, 0}, ArmOut: [2]float64{0.25, 0}, Elbow: [2]float64{1.9, 0}, Wrist: 0.4, Twist: 0.45},
		Struck: legacyGrip{Arm: [2]float64{1.4, 0}, ArmOut: [2]float64{0.05, 0}, Elbow: [2]float64{0.05, 0}, Wrist: -1.75, Twist: -0.35, Lean: 0.22}},
	"block": {WindUp: 0.12, Strike: 0.50, Recover: 0.20, Arms: [2]bool{false, true},
		Wound:  legacyGrip{Arm: [2]float64{0, 1.05}, ArmOut: [2]float64{0, 0.1}, Elbow: [2]float64{0, 1.35}, Twist: 0.3, Lean: 0.08},
		Struck: legacyGrip{Arm: [2]float64{0, 1.05}, ArmOut: [2]float64{0, 0.1}, Elbow: [2]float64{0, 1.35}, Twist: 0.3, Lean: 0.08}},
	"slam": {WindUp: 0.26, Strike: 0.12, Recover: 0.42, HitAt: 0.85, Arms: [2]bool{false, true},
		Wound:  legacyGrip{Arm: [2]float64{0, 0.35}, ArmOut: [2]float64{0, 0.3}, Elbow: [2]float64{0, 2.0}, Twist: -0.55, Lean: -0.08},
		Struck: legacyGrip{Arm: [2]float64{0, 1.45}, ArmOut: [2]float64{0, 0.05}, Elbow: [2]float64{0, 0.2}, Twist: 0.5, Lean: 0.3}},
	"cast": {WindUp: 0.35, Strike: 0.16, Recover: 0.40, HitAt: 0.6, Arms: [2]bool{true, true},
		Wound:  legacyGrip{Arm: [2]float64{0.45, 0.45}, ArmOut: [2]float64{0.35, 0.35}, Elbow: [2]float64{2.0, 2.0}, Wrist: -0.6, Lean: -0.08},
		Struck: legacyGrip{Arm: [2]float64{1.5, 1.5}, ArmOut: [2]float64{0.12, 0.12}, Elbow: [2]float64{0.15, 0.15}, Wrist: -1.2, Lean: 0.14}},
}

func (g legacyGrip) toward(h legacyGrip, k float64) legacyGrip {
	mid := func(a, b float64) float64 { return a + (b-a)*k }
	out := legacyGrip{Wrist: mid(g.Wrist, h.Wrist), Twist: mid(g.Twist, h.Twist), Lean: mid(g.Lean, h.Lean)}
	for i := range g.Arm {
		out.Arm[i], out.ArmOut[i], out.Elbow[i] = mid(g.Arm[i], h.Arm[i]), mid(g.ArmOut[i], h.ArmOut[i]), mid(g.Elbow[i], h.Elbow[i])
	}
	return out
}

// lay is the code that laid an action over a pose before clip files.
func (a legacyAction) lay(t float64, p *Pose) {
	var g legacyGrip
	var w float64
	switch {
	case t < 0 || t >= a.WindUp+a.Strike+a.Recover:
		return
	case t < a.WindUp:
		g, w = a.Wound, ease(t/a.WindUp)
	case t < a.WindUp+a.Strike:
		g, w = a.Wound.toward(a.Struck, ease((t-a.WindUp)/a.Strike)), 1
	default:
		g, w = a.Struck, 1-ease(clamp((t-a.WindUp-a.Strike)/a.Recover, 0, 1))
	}
	if w <= 0 {
		return
	}
	for i, taken := range a.Arms {
		if taken {
			p.Arm[i] += (g.Arm[i] - p.Arm[i]) * w
			p.ArmOut[i] += (math.Max(0, g.ArmOut[i]) - p.ArmOut[i]) * w
			p.Elbow[i] += (math.Max(0, g.Elbow[i]) - p.Elbow[i]) * w
		}
	}
	p.Wrist = g.Wrist * w
	p.Twist += (g.Twist - p.Twist) * w
	p.Lean += g.Lean * w
}

// clip turns a legacy action into its clip: no joints at the start and the
// end, the wind-up's grip at the end of the wind-up, the strike's at the
// end of the strike, all eased as the game eased them. The twist is always
// set, as the old code always took it over; the wrist and the lean only
// when the action moves them, as the movement leaves the wrist at 0 and
// the lean was added.
func (a legacyAction) clip(name string) *Action {
	out := &Action{Name: name, WindUp: a.WindUp, Strike: a.Strike, Recover: a.Recover, Arms: a.Arms}
	out.Hit = math.Round((a.WindUp+a.Strike*a.HitAt)*1e6) / 1e6
	grip := func(at float64, label string, g legacyGrip) Key {
		k := Key{At: at, Name: label}
		for side, taken := range a.Arms {
			if taken {
				for i, v := range []float64{g.Arm[side], g.ArmOut[side], g.Elbow[side]} {
					j := JointNamed([2][3]string{{"ArmR", "ArmOutR", "ElbowR"}, {"ArmL", "ArmOutL", "ElbowL"}}[side][i])
					k.Set(j, Joints[j].FromInner(v))
				}
			}
		}
		// Through degrees, as a file holds them: not every angle in radians
		// can be read back from a number of degrees.
		set := func(name string, v float64) { j := JointNamed(name); k.Set(j, Joints[j].FromInner(v)) }
		set("Twist", g.Twist)
		if a.Wound.Wrist != 0 || a.Struck.Wrist != 0 {
			set("Wrist", g.Wrist)
		}
		if a.Wound.Lean != 0 || a.Struck.Lean != 0 {
			set("Lean", g.Lean)
		}
		return k
	}
	// Times as a person writes them: 0.2 + 0.1 is a hair above 0.3.
	whole := func(s float64) float64 { return math.Round(s*1e6) / 1e6 }
	out.Keys = []Key{
		{At: 0, Name: "start"},
		grip(whole(a.WindUp), "wind-up ends", a.Wound),
		grip(whole(a.WindUp+a.Strike), "strike ends", a.Struck),
		{At: out.Length(), Name: "end"},
	}
	return out
}

// TestWriteTodaysClips writes the legacy actions as clip files, with
// -update. Without it, it checks the files are what it would write.
func TestWriteTodaysClips(t *testing.T) {
	dir := filepath.Join("..", "..", "data", "animation")
	// The first-person block (design's own, with no code before it) is not
	// compared, and -update keeps it.
	for name, a := range legacy {
		if got := thirdPersonPrint(t, name); got != converted[name] {
			// Design's now: neither compared nor written over by -update.
			t.Logf("%s: re-posed since it was converted (%s), so left as it is", name, got)
			continue
		}
		file := filepath.Join(dir, name+".json")
		was, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		inFile, err := ReadClip(name+".json", was)
		if err != nil {
			t.Fatal(err)
		}
		today := a.clip(name)
		b := WriteClip(today)
		if *update {
			today.FP = inFile.FP
			if err := os.WriteFile(file, WriteClip(today), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		inFile.FP = nil
		if got := WriteClip(inFile); !bytes.Equal(got, b) {
			t.Errorf("%s is not today's %s; run go test ./internal/pose -run TestWriteTodaysClips -update", file, name)
		}
	}
}

// underPoses are bodies an action is laid over: standing, and in the
// middle of a walk and a run, so the joints under it are not all 0.
func underPoses() []Pose {
	var out []Pose
	for _, in := range []Input{{}, {Forward: 4.3, Ground: true}, {Forward: 8, Ground: true, Right: 2}} {
		a := Animator{Body: Standard}
		for range 77 {
			a.Advance(in, 1.0/60)
		}
		out = append(out, a.Pose())
	}
	return out
}

// The clip files play every action exactly as the code before them did:
// the same timing, the same hit moment, and at every moment over every
// body, the same pose.
// converted are fingerprints of the clip files as they were converted
// from the code, leaving out the first-person block: a file that still
// matches is compared with the code below; one that does not was re-posed
// by design, and is not (#131: re-posing a clip failed this test).
var converted = map[string]string{
	"slash":  "b42e12db32a47fc3",
	"chop":   "a1db2a465e4f29fb",
	"thrust": "ee89ec0bdbdc76f9",
	"block":  "6550d39a37cf7b82",
	"slam":   "7dba9fbb14c18ada",
	"cast":   "6c902d26e7f0c419",
}

// thirdPersonPrint is the fingerprint of a clip file without its
// first-person block.
func thirdPersonPrint(t *testing.T, name string) string {
	b, err := data.Animation.ReadFile("animation/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var f map[string]json.RawMessage
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	delete(f, "first_person")
	b, _ = json.Marshal(f) // keys in order, spaces gone
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}

func TestTheClipFilesPlayAsTheGameDid(t *testing.T) {
	for name, l := range legacy {
		if got := thirdPersonPrint(t, name); got != converted[name] {
			t.Logf("%s: re-posed since it was converted (%s), so not compared with the old code", name, got)
			continue
		}
		a := Actions[name]
		if a.WindUp != l.WindUp || a.Strike != l.Strike || a.Recover != l.Recover {
			t.Errorf("%s: timing %v %v %v, want %v %v %v", name, a.WindUp, a.Strike, a.Recover, l.WindUp, l.Strike, l.Recover)
		}
		if hit := l.WindUp + l.Strike*l.HitAt; math.Abs(a.HitTime()-hit) > 1e-12 || a.Arms != l.Arms {
			t.Errorf("%s: the hit at %v s, arms %v; the game had %v s, %v", name, a.HitTime(), a.Arms, hit, l.Arms)
		}
		for _, under := range underPoses() {
			for i := 0; i <= 1000; i++ {
				at := a.Length() * float64(i) / 1000
				want, got := under, under
				l.lay(at, &want)
				lay(a.Keys, at, &got, a.Full, false)
				for j := range Joints {
					w, g := *Joints[j].Field(&want), *Joints[j].Field(&got)
					if math.Abs(w-g) > 1e-12 {
						t.Fatalf("%s at %.4f s: %s is %v, the game had %v", name, at, Joints[j].Name, g, w)
					}
				}
			}
		}
	}
}

// designOrder are the clip files copied byte for byte from design's
// final review (#232). They keep design's joint order and have no
// newline at the end, so a Save writes them in the writer's order; what
// they hold reads back the same.
//
// combo.json and combo-broken.json are design's approved combo clips
// (#243), copied the same way, with their "action" changed to the game's
// names.
var designOrder = map[string]bool{"slash.json": true, "ready.json": true, "combo.json": true, "combo-broken.json": true}

// Each built-in clip file reads and writes back to the same bytes, so the
// playground's Save changes only what was changed. A file in design's own
// order writes the same clip, and that writes back to the same bytes.
func TestClipFilesWriteBackTheSame(t *testing.T) {
	names, _ := filepathGlob()
	builtIn := 0
	for _, n := range names {
		if Clips()[strings.TrimSuffix(n, ".json")] != nil {
			builtIn++
		}
	}
	if builtIn != len(Clips()) {
		t.Fatalf("%d clip files for %d actions and stances", builtIn, len(Clips()))
	}
	for _, n := range names {
		b, err := data.Animation.ReadFile("animation/" + n)
		if err != nil {
			t.Fatal(err)
		}
		a, err := ReadClip(n, b)
		if err != nil {
			t.Fatal(err)
		}
		got := WriteClip(a)
		if designOrder[n] {
			again, err := ReadClip(n, got)
			if err != nil {
				t.Fatalf("%s as written: %v", n, err)
			}
			if !bytes.Equal(WriteClip(again), got) || !reflect.DeepEqual(again, a) {
				t.Errorf("%s does not read back the same clip from what Save writes", n)
			}
			continue
		}
		if !bytes.Equal(got, b) {
			t.Errorf("%s does not write back the same:\n%s", n, got)
		}
	}
}

func filepathGlob() ([]string, error) {
	es, err := data.Animation.ReadDir("animation")
	var out []string
	for _, e := range es {
		if !e.IsDir() { // a creature's clips are in a folder of their own
			out = append(out, e.Name())
		}
	}
	return out, err
}

// A clip file that is wrong in any way is refused, with a message that
// says what is wrong, and nothing of it is used.
func TestAWrongClipFileIsRefused(t *testing.T) {
	good, err := data.Animation.ReadFile("animation/slash.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ReadClip("slash.json", good); err != nil {
		t.Fatalf("the slash is refused: %v", err)
	}
	s := string(good)
	swap := func(old, new string) string {
		if !strings.Contains(s, old) {
			t.Fatalf("slash.json has no %q", old)
		}
		return strings.Replace(s, old, new, 1)
	}
	for _, c := range []struct{ name, file, says string }{
		{"no version", swap(`"$schema_version": 1,`, ""), "$schema_version"},
		{"a later version", swap(`"$schema_version": 1,`, `"$schema_version": 2,`), "version 2"},
		{"another action's name", swap(`"action": "slash"`, `"action": "chop"`), "named after"},
		{"no layer", swap(`"layer": "upper",`, ""), "no layer"},
		{"an unknown layer", swap(`"layer": "upper"`, `"layer": "lower"`), "upper or full"},
		{"a field nobody reads", swap(`"layer": "upper",`, `"layer": "upper", "speed": 2,`), "unknown field"},
		{"a root field with the wrong case", swap(`"action": "slash"`, `"Action": "slash"`), "unknown field"},
		{"a differently cased alias of a field", swap(`"hit_ms": 332,`, `"hit_ms": 332, "Hit_ms": 350,`), "unknown field"},
		{"a phase field with the wrong case", swap(`"windup_ms": 220`, `"Windup_ms": 220`), "unknown field"},
		{"a key field with the wrong case", swap(`"ms": 0`, `"MS": 0`), "unknown field"},
		{"a field twice", swap(`"layer": "upper",`, `"layer": "upper", "layer": "upper",`), "twice"},
		{"a joint twice", swap(`"Twist":`, `"Twist": 1, "Twist":`), "twice"},
		{"a misspelled joint", swap(`"Twist":`, `"Twsit":`), "no joint"},
		{"a leg shift past its range in an upper layer", swap(`"joints": {}`, `"joints": {"KneeR": -190}`), "added to the movement"},
		{"an arm across the body too far", swap(`"joints": {}`, `"joints": {"ArmOutL": -95}`), "from -90"},
		{"an elbow bent back", swap(`"joints": {}`, `"joints": {"ElbowR": -5}`), "from 0 to 180"},
		{"no wind-up", swap(`"windup_ms": 220,`, ``), "windup_ms"},
		{"a wind-up of 0", swap(`"windup_ms": 220`, `"windup_ms": 0`), "above 0"},
		{"the hit after the strike", swap(`"hit_ms": 332`, `"hit_ms": 400`), "not in the strike"},
		{"no hit", swap(`"hit_ms": 332,`, ``), "no hit_ms"},
		{"no ease", swap(`"ease": "in-out",`, ``), "no ease"},
		{"an unknown ease", swap(`"ease": "in-out"`, `"ease": "bouncy"`), "one of"},
		{"a key without joints", swap(`"in-out",
      "joints": {}`, `"in-out"`), "no joints"},
		{"keys out of order", swap(`"ms": 220,`, `"ms": 500,`), "not after"},
		{"no key at the end", swap(`"ms": 660,`, `"ms": 650,`), "at the end"},
		{"more after the clip", s + "{}", "more after"},
	} {
		_, err := ReadClip("slash.json", []byte(c.file))
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error saying %q", c.name, err, c.says)
		} else if !strings.HasPrefix(err.Error(), "slash.json: ") {
			t.Errorf("%s: the error %q does not name the file", c.name, err)
		}
	}
}

func TestAKeyNameCanBeLeftOut(t *testing.T) {
	good, err := data.Animation.ReadFile("animation/slash.json")
	if err != nil {
		t.Fatal(err)
	}
	without := bytes.Replace(good, []byte("      \"name\": \"Ready\",\n"), nil, 1)
	if bytes.Equal(without, good) {
		t.Fatal("slash.json has no Ready key name")
	}
	a, err := ReadClip("slash.json", without)
	if err != nil {
		t.Fatalf("an optional key name was refused: %v", err)
	}
	if a.Keys[0].Name != "" {
		t.Errorf("the unnamed key is named %q", a.Keys[0].Name)
	}
}

// LoadClips wants one file for each action, and none named for a
// movement of the code.
func TestEveryActionHasAClipFile(t *testing.T) {
	sub := map[string][]byte{}
	for _, n := range []string{"slash", "combo", "combo-broken", "chop", "thrust", "block", "slam", "ready", "bow-shot", "volley", "bow-idle", "bow-ready", "staff-bolt", "staff-cast", "staff-ring", "staff-nova", "staff-line", "staff-fireball", "staff-meteor", "staff-idle", "staff-run", "staff-ready", "censer-swing", "blessing", "censer-idle", "censer-ready", "spin", "shield-bang", "shield-charge", "bow-leap", "censer-hug", "censer-spin", "censer-blow", "censer-set", "censer-mend", "censer-pulse", "bow-triple", "bow-pierce", "bow-snare", "bow-volley",
		"herb-satchel-idle", "herb-satchel-ready", "herb-satchel-seed-toss", "herb-satchel-tea-time", "herb-satchel-quick-sip", "herb-satchel-stinky-cloud", "herb-satchel-vine-hug", "herb-satchel-big-bloom", "herb-satchel-whole-garden"} {
		b, _ := data.Animation.ReadFile("animation/" + n + ".json")
		sub[n+".json"] = b
	}
	if _, err := LoadClips(mapFS(sub)); err == nil || !strings.Contains(err.Error(), "cast.json") {
		t.Errorf("without cast.json: %v", err)
	}
	b, _ := data.Animation.ReadFile("animation/cast.json")
	sub["cast.json"] = b
	if _, err := LoadClips(mapFS(sub)); err != nil {
		t.Errorf("with every file: %v", err)
	}
	// A file with a name of its own is a new movement, not a mistake
	// (moves_test.go); one named for a movement of the code is.
	sub["walk.json"] = []byte(strings.Replace(string(b), `"action": "cast"`, `"action": "walk"`, 1))
	if _, err := LoadClips(mapFS(sub)); err == nil || !strings.Contains(err.Error(), "walk.json: walk is a movement of the code") {
		t.Errorf("with walk.json: %v", err)
	}
}

// Each easing moves from the first key to the next as it says.
func TestEachEasing(t *testing.T) {
	for e, want := range map[Ease][3]float64{
		InOut: {0, 0.5, 1}, Linear: {0, 0.5, 1}, In: {0, 0.25, 1}, Out: {0, 0.75, 1}, Hold: {0, 0, 0},
	} {
		for i, x := range []float64{0, 0.5, 1} {
			if got := e.share(x); math.Abs(got-want[i]) > 1e-12 {
				t.Errorf("%v at %v gives %v, want %v", e, x, got, want[i])
			}
		}
	}
	if got := In.share(0.25); got >= Linear.share(0.25) {
		t.Error("in is not slow at the start")
	}
}

// mapFS is a folder of files held in memory.
type mapFS map[string][]byte

func (m mapFS) Open(name string) (fs.File, error) {
	return fstest.MapFS(m.toMap()).Open(name)
}

func (m mapFS) toMap() fstest.MapFS {
	out := fstest.MapFS{}
	for n, b := range m {
		out[n] = &fstest.MapFile{Data: b}
	}
	return out
}
