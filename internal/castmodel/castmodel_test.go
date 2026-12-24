package castmodel

import (
	"fmt"
	"io/fs"
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
)

func shipped(t *testing.T) *Cast {
	t.Helper()
	c, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Everyone of the issue is there, the giants about 24 blocks tall, the
// Giant Child about half that, and Pip as big as a hand.
func TestTheWholeCastIsThere(t *testing.T) {
	c := shipped(t)
	tall := map[string][2]float64{
		"pip": {0.4, 0.9}, "old_keeper": {23, 26}, "gardener": {22, 28}, "librarian": {22, 28}, "smith": {21, 26},
		"captain": {22, 28}, "giant_child": {11, 15}, "bell_ringer": {22, 28}, "cook": {22, 28}, "quartermaster": {21, 26},
		"mason": {21, 26}, "stargazer": {23, 30}, "gate_guardian": {21, 26}, "ghost": {2.8, 4}, "burglar": {2.8, 3.6},
		"polite_weed": {0.9, 1.4}, "rude_weed": {0.9, 1.4}, // #468
		"onion": {0.9, 1.5}, "lamplighter": {2.8, 4}, "gate_guardian_beard": {21, 26}, // #471
	}
	if len(c.Figures) != len(tall) {
		t.Errorf("%d figures, want %d", len(c.Figures), len(tall))
	}
	for id, want := range tall {
		f := c.Figure(id)
		if f == nil {
			t.Errorf("no %s", id)
			continue
		}
		if f.Top < want[0] || f.Top > want[1] {
			t.Errorf("%s is %.1f blocks tall, want %v", id, f.Top, want)
		}
	}
	// He is really there; the household are memories.
	if !c.Figure("old_keeper").Solid || c.Figure("gardener").Solid {
		t.Error("the Old Keeper is solid and the Gardener is light")
	}
}

// The two statues at the gate have their eyes shut whatever they do, and
// never move their lips (#471): what they show is one face.
func TestTheStatuesNeverOpenTheirEyes(t *testing.T) {
	for _, id := range []string{"gate_guardian", "gate_guardian_beard"} {
		var by = map[string][]Shape{}
		for _, s := range shipped(t).Figure(id).Shapes {
			by[s.Show] = append(by[s.Show], s)
		}
		for _, p := range [][2]string{{EyesOpen, EyesShut}, {MouthOpen, MouthShut}} {
			if a, b := by[p[0]], by[p[1]]; len(a) == 0 || len(a) != len(b) {
				t.Errorf("%s: %d shapes of %s and %d of %s", id, len(a), p[0], len(b), p[1])
			} else {
				for i := range a {
					if a[i].At != b[i].At || a[i].Colour != b[i].Colour {
						t.Errorf("%s: %s is not %s", id, p[0], p[1])
					}
				}
			}
		}
	}
}

// Orange and red are for danger only: the giants of light are cream and
// gold (#463).
func TestTheMemoriesAreCreamAndGold(t *testing.T) {
	for _, f := range shipped(t).Figures {
		if f.Solid || f.ID == "ghost" {
			continue
		}
		for n, h := range f.Palette {
			c := RGB(h)
			r, g, b := float64(c[0]), float64(c[1]), float64(c[2])
			hue := math.Atan2(math.Sqrt(3)*(g-b), 2*r-g-b) * 180 / math.Pi
			if r-b > 60 && hue < 28 {
				t.Errorf("%s: %s %s is orange or red (hue %.0f)", f.ID, n, h, hue)
			}
		}
	}
}

// In every posture and clip the figure rests on the ground, its bones are
// numbers, and it has one pair of eyes and one mouth.
func TestEveryoneCanDoEverything(t *testing.T) {
	c := shipped(t)
	for _, f := range c.Figures {
		m := c.Movements[f.Skeleton]
		for _, p := range m.Postures {
			for _, k := range m.Clips {
				a := c.New(f.ID, 7)
				a.Look = &[3]float64{3, 2.7, 10}
				if !a.Rest(p.ID, true) || !a.Play(k.ID) {
					t.Fatalf("%s: %s %s is refused", f.ID, p.ID, k.ID)
				}
				for range 40 {
					a.Update(0.11)
					q := a.Pose()
					if q.Eyes != EyesOpen && q.Eyes != EyesShut || q.Mouth != MouthShut && q.Mouth != MouthOpen {
						t.Fatalf("%s %s: face %q %q", f.ID, k.ID, q.Eyes, q.Mouth)
					}
					for i, b := range q.Bones {
						for x := range 3 {
							if math.IsNaN(b.At[x]) || math.Abs(b.At[x]) > 2.5*f.Top+1 {
								t.Fatalf("%s %s %s: bone %d is at %v", f.ID, p.ID, k.ID, i, b.At)
							}
						}
					}
				}
			}
		}
	}
}

// A giant kneels so that its face comes down to a keeper, and looks at them.
func TestAKneelingGiantBringsItsFaceDown(t *testing.T) {
	c := shipped(t)
	for _, f := range c.Figures {
		if f.Skeleton != "giant" || f.Top < 10 {
			continue
		}
		a := c.New(f.ID, 1)
		stand := a.Pose().Eye[1]
		a.Rest(Kneel, true)
		keeper := [3]float64{0, 2.7, f.Top * 0.62}
		a.Look = &keeper
		a.Settle()
		p := a.Pose()
		if p.Eye[1] > 0.66*stand {
			t.Errorf("%s: the eyes are %.1f up when kneeling and %.1f standing", f.ID, p.Eye[1], stand)
		}
		// The way the face points, and the way to the keeper.
		ahead := p.Bones[f.Bones.index[f.Bones.Gaze]].Turn[2]
		var dot, la, lb float64
		for x := range 3 {
			d := keeper[x] - p.Eye[x]
			dot += ahead[x] * d
			la += ahead[x] * ahead[x]
			lb += d * d
		}
		if deg := math.Acos(dot/math.Sqrt(la*lb)) * 180 / math.Pi; deg > 25 {
			t.Errorf("%s: the face is %.0f degrees off the keeper", f.ID, deg)
		}
	}
}

// The lowest contact is on the ground when standing, kneeling and sitting.
func TestAFigureRestsOnTheGround(t *testing.T) {
	c := shipped(t)
	for _, f := range c.Figures {
		for _, r := range []string{Stand, Kneel, Sit} {
			a := c.New(f.ID, 1)
			a.Rest(r, true)
			p := a.Pose()
			low := math.Inf(1)
			for _, k := range f.Bones.Contacts {
				low = min(low, p.Bones[f.Bones.index[k.Bone]].To([3]float64{k.From[0] / f.PerBlock, k.From[1] / f.PerBlock, k.From[2] / f.PerBlock})[1]-k.R/f.PerBlock)
			}
			if math.Abs(low) > 0.02+0.02*f.Top {
				t.Errorf("%s: %s is %.2f blocks off the ground", f.ID, r, low)
			}
		}
	}
}

// Nobody is so detailed that six in the Great Hall cost much.
func TestTheFiguresHoldTheirBudget(t *testing.T) {
	for _, f := range shipped(t).Figures {
		n, parts := 0, f.Sculpt()
		for _, p := range parts {
			n += len(p.Quads)
		}
		t.Logf("%-14s %5d quads %2d parts, %.1f blocks", f.ID, n, len(parts), f.Top)
		if n > 13000 || len(parts) > 45 {
			t.Errorf("%s has %d quads in %d parts; want 13000 in 45 at most", f.ID, n, len(parts))
		}
	}
}

// Every face looks out: its corners go round its normal.
func TestTheFacesLookOut(t *testing.T) {
	for _, p := range shipped(t).Figure("pip").Sculpt() {
		for _, q := range p.Quads {
			var u, v, n [3]float32
			for a := range 3 {
				u[a], v[a] = q.At[1][a]-q.At[0][a], q.At[2][a]-q.At[1][a]
			}
			dot := float32(0)
			for a := range 3 {
				n[a] = u[(a+1)%3]*v[(a+2)%3] - u[(a+2)%3]*v[(a+1)%3]
				dot += n[a] * q.Normal[a]
			}
			if dot <= 0 {
				t.Fatalf("a face of bone %d looks in: %+v", p.Bone, q)
			}
		}
	}
}

// A clip that loops has no jump where it begins again.
func TestLoopsAreSeamless(t *testing.T) {
	for id, m := range shipped(t).Movements {
		for _, c := range m.Clips {
			if !c.Loop {
				continue
			}
			for _, k := range c.tracks {
				a, b := k.at(0, c.Seconds, true), k.at(c.Seconds-1e-6, c.Seconds, true)
				for x := range 3 {
					if math.Abs(a[x]-b[x]) > 0.05 {
						t.Errorf("%s %s: a track of bone %d jumps from %v to %v", id, c.ID, k.bone, b, a)
						break
					}
				}
			}
		}
	}
}

// One clip gives way to the next without a jump.
func TestClipsBlend(t *testing.T) {
	c := shipped(t)
	a := c.New("gardener", 1)
	hand := a.Figure.Bones.index["hand_l"]
	was := a.Pose().Bones[hand].At
	for i, clip := range []string{"wave", "talk", "think", "laugh", "", "point"} {
		a.Play(clip)
		a.Rest([]string{Stand, Kneel, Sit}[i%3], false)
		for range 50 {
			a.Update(1.0 / 60)
			p := a.Pose().Bones[hand].At
			if d := math.Hypot(math.Hypot(p[0]-was[0], p[1]-was[1]), p[2]-was[2]); d > 1.5 {
				t.Fatalf("the hand jumps %.1f blocks in a frame of %q", d, clip)
			}
			was = p
		}
	}
}

func TestMistakesAreRefused(t *testing.T) {
	for _, c := range []struct{ file, old, to, want string }{
		{"figures/pip.json", `"bone": "tip"`, `"bone": "tail"`, "no such bone"},
		{"figures/pip.json", `"colour": "soot"`, `"colour": "mud"`, "not in the palette"},
		{"figures/pip.json", `"id": "pip"`, `"id": "pop"`, "as the file's name"},
		{"figures/pip.json", `"show": "mouth_open"`, `"show": "mouth_smile"`, `no shape shows "mouth_open"`},
		{"clips/spark.json", `"id": "laugh"`, `"id": "giggle"`, `no "laugh"`},
		{"clips/spark.json", `"id": "kneel"`, `"id": "bow"`, `no "kneel"`},
		{"skeletons.json", `"gaze": "head"`, `"gaze": "nose"`, "gaze"},
	} {
		files := fstest.MapFS{}
		if err := fs.WalkDir(data.CastModels, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := fs.ReadFile(data.CastModels, p)
			if p == Dir+"/"+c.file {
				s := strings.ReplaceAll(string(b), c.old, c.to)
				if s == string(b) {
					return fmt.Errorf("%s has no %s", p, c.old)
				}
				b = []byte(s)
			}
			files[p] = &fstest.MapFile{Data: b}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(files); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s with %s: %v, want %q", c.file, c.to, err, c.want)
		}
	}
}

// What one of the cast takes of a frame, on the processor.
func BenchmarkActor(b *testing.B) {
	c, err := Shipped()
	if err != nil {
		b.Fatal(err)
	}
	a := c.New("cook", 1)
	a.Look = &[3]float64{3, 2.7, 10}
	a.Play("talk")
	for b.Loop() {
		a.Update(1.0 / 60)
		_ = a.Pose()
	}
}

// Who leans back at ease has put by what they carry, and their hands lie on
// their knees; on their feet again they have it with them (#472).
func TestNobodyDrumsAtEase(t *testing.T) {
	c := shipped(t)
	f := c.Figure("captain")
	drum := 0
	for _, p := range f.Sculpt() {
		if p.Show == "drum" {
			drum++
		}
	}
	if drum != 3 {
		t.Fatalf("the drum and its two sticks are %d parts", drum)
	}
	a := c.New("captain", 1)
	for _, r := range []string{Stand, Sit, Ease, Stand} {
		a.Rest(r, false)
		for range 100 {
			a.Update(0.1)
		}
		p := a.Pose()
		if p.Shows("drum") != (r != Ease) {
			t.Errorf("%s: the drum shows: %v", r, p.Shows("drum"))
		}
		if r != Ease {
			continue
		}
		for _, side := range []string{"_l", "_r"} {
			hand, knee := p.Bones[f.Bones.index["hand"+side]], p.Bones[f.Bones.index["shin"+side]]
			palm := hand.To([3]float64{0, -4 / f.PerBlock, 0})
			if d := math.Hypot(palm[0]-knee.At[0], palm[2]-knee.At[2]); d > 2 || palm[1] < knee.At[1] || palm[1] > knee.At[1]+3 {
				t.Errorf("hand%s is at %.1f, and the knee at %.1f", side, palm, knee.At)
			}
		}
	}
}
