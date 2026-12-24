package figure

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// heldClip is the body of one skill, made ahead of its weapon. The clip is
// in data/animation, beside the weapon's stances.
type heldClip struct {
	weapon, skill, clip string // weapon is its id in crossbowToSpear
	hit                 float64
	shown               float64 // the moment that shows the skill's shape best
	hops                bool    // leaves the ground
	planted             float64 // from here on the weapon stands in the ground by itself; 0 is never
}

// crossbowToSpearClips has the clips of each weapon, its basic attack first
// and its mastery last. Times are in milliseconds, from the storyboards.
var crossbowToSpearClips = []heldClip{
	{weapon: "crossbow", skill: "Heavy Bolt", clip: "crossbow-bolt", hit: 300, shown: 270},
	{weapon: "crossbow", skill: "Skewer", clip: "crossbow-skewer", hit: 730, shown: 715},
	{weapon: "crossbow", skill: "Pin Down", clip: "crossbow-pin", hit: 300, shown: 290},
	{weapon: "crossbow", skill: "The Other Boot", clip: "crossbow-boot", hit: 420, shown: 460},
	{weapon: "crossbow", skill: "Big Wind-Up", clip: "crossbow-windup", hit: 600, shown: 1960},
	{weapon: "crossbow", skill: "Everything at Once", clip: "crossbow-cupboard", hit: 400, shown: 560},
	{weapon: "crossbow", skill: "The Lost Boot", clip: "crossbow-lostboot", hit: 400, shown: 2850},
	{weapon: "stone_wand", skill: "Brick", clip: "stone-wand-brick", hit: 300, shown: 300},
	{weapon: "stone_wand", skill: "Up You Go", clip: "stone-wand-up", hit: 420, shown: 440},
	{weapon: "stone_wand", skill: "Little Wall", clip: "stone-wand-wall", hit: 260, shown: 270},
	{weapon: "stone_wand", skill: "Stepping Stones", clip: "stone-wand-steps", hit: 600, shown: 610},
	{weapon: "stone_wand", skill: "Stone Teeth", clip: "stone-wand-teeth", hit: 380, shown: 400},
	{weapon: "stone_wand", skill: "One Brick Short", clip: "stone-wand-tower", hit: 1540, shown: 1160},
	{weapon: "stone_wand", skill: "Domino Day", clip: "stone-wand-dominoes", hit: 1540, shown: 1990, hops: true},
	{weapon: "storm_rod", skill: "Spark", clip: "storm-rod-spark", hit: 180, shown: 180},
	{weapon: "storm_rod", skill: "Leapfrog", clip: "storm-rod-leapfrog", hit: 350, shown: 380, hops: true},
	{weapon: "storm_rod", skill: "Blink", clip: "storm-rod-blink", hit: 160, shown: 125, hops: true},
	{weapon: "storm_rod", skill: "Static Socks", clip: "storm-rod-socks", hit: 840, shown: 860},
	{weapon: "storm_rod", skill: "Weather Vane", clip: "storm-rod-vane", hit: 250, shown: 600, planted: 250},
	{weapon: "storm_rod", skill: "Join the Stars", clip: "storm-rod-join", hit: 780, shown: 800},
	{weapon: "storm_rod", skill: "The Frog Star", clip: "storm-rod-frogstar", hit: 650, shown: 470, hops: true},
	{weapon: "spear", skill: "Jab", clip: "spear-jab", hit: 180, shown: 180},
	{weapon: "spear", skill: "Jab, the second", clip: "spear-jab-2", hit: 180, shown: 180},
	{weapon: "spear", skill: "Jab, the third", clip: "spear-jab-3", hit: 260, shown: 260},
	{weapon: "spear", skill: "Straight Through", clip: "spear-through", hit: 360, shown: 360},
	{weapon: "spear", skill: "Vault Back", clip: "spear-vault", hit: 260, shown: 270, hops: true},
	{weapon: "spear", skill: "Hold the Line", clip: "spear-line", hit: 350, shown: 360},
	{weapon: "spear", skill: "Pinwheel", clip: "spear-pinwheel", hit: 300, shown: 300},
	{weapon: "spear", skill: "Sky Drop", clip: "spear-skydrop", hit: 900, shown: 900, hops: true},
	{weapon: "spear", skill: "First One to Blink", clip: "spear-blink", hit: 1080, shown: 1100},
	{weapon: "spear", skill: "Perch", clip: "spear-perch", hit: 260, shown: 980, planted: 160},
	{weapon: "spear", skill: "Propeller", clip: "spear-propeller", hit: 300, shown: 300, hops: true},
}

// heldClipOf reads a skill's clip.
func heldClipOf(t *testing.T, s heldClip) *pose.Action {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "data", "animation", s.clip+".json"))
	if err != nil {
		t.Fatal(err)
	}
	a, err := pose.ReadClip(s.clip+".json", b)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// acted is a moment of a clip: the body, and the arms in first person.
type acted struct {
	body, eyes pose.Pose
	off        pose.Offsets
}

// acting gives a keeper that is ms into a clip, from the weapon's ready
// stance. The clips move the feet, so they are not planted (Action.Steps
// does that in the game).
func acting(stance, act *pose.Action, ms float64) acted {
	// The animator takes only a stance it knows as a new movement, as long
	// as it is asked for the pose.
	pose.Moves[stance.Name] = stance
	defer delete(pose.Moves, stance.Name)
	a := &pose.Animator{Body: pose.Standard}
	still := pose.Input{Ground: true, Ready: true}
	a.Settle(pose.Motion{Lead: still, Then: still, Still: 30, Stance: stance})
	if act != nil {
		a.Continue(act, math.Min(ms/1000, act.Length()*0.9999), 0)
	}
	q := acted{body: a.Pose()}
	q.eyes, q.off = a.FirstPerson()
	return q
}

// clipActor draws the Wayfarer with one of the weapons.
type clipActor struct {
	m    Model
	body *sculpt
	it   *Item
	g    *grid
	legs map[int][][3]float64 // the corners of the hips and the legs, from each bone
}

func newClipActor(t *testing.T, weapon string) *clipActor {
	t.Helper()
	c := gearSets[0].sculpt()
	for _, w := range crossbowToSpear {
		if w.id == weapon {
			return &clipActor{m: newModel("Wayfarer", "", c, false), body: c, it: w.item(false), g: w.grid()}
		}
	}
	t.Fatalf("no weapon %s", weapon)
	return nil
}

// place gives where each bone is, and the weapon.
func (k *clipActor) place(a acted) (bones []rig.Mat, weapon rig.Mat) {
	f := &Figure{Model: &k.m, Pose: a.body, Main: k.it}
	bones = append(bones, f.place()...)
	return bones, bones[pose.BoneGripR].Then(f.main().at)
}

// lowest is how high the lowest point of the hips and the legs is.
func (k *clipActor) lowest(bones []rig.Mat) float64 {
	if k.legs == nil {
		k.legs = map[int][][3]float64{}
		for bone, g := range k.body.parts() {
			switch bone {
			case pose.BonePelvis, pose.BoneThighR, pose.BoneThighL, pose.BoneShinR, pose.BoneShinL, pose.BoneFootR, pose.BoneFootL, pose.BoneToeR, pose.BoneToeL:
			default:
				continue
			}
			if g == nil {
				continue
			}
			seen := map[[3]float64]bool{}
			pos, _, _ := g.faces()
			for i := 0; i < len(pos); i += 3 {
				at := [3]float64{float64(pos[i]), float64(pos[i+1]), float64(pos[i+2])}
				if !seen[at] {
					seen[at] = true
					k.legs[bone] = append(k.legs[bone], at)
				}
			}
		}
	}
	low := math.Inf(1)
	for bone, at := range k.legs {
		for _, p := range at {
			low = min(low, bones[bone].Apply(p)[1])
		}
	}
	return low
}

func (k *clipActor) paint(p *weaponPainter, bones []rig.Mat, weapon rig.Mat) {
	for bone, part := range k.body.parts() {
		if part != nil {
			p.part(part, bones[bone])
		}
	}
	p.part(k.g, weapon)
}

// at gives the bones and the weapon ms into a skill's clip.
func (k *clipActor) at(t *testing.T, s heldClip, act *pose.Action, ms float64) (bones []rig.Mat, weapon rig.Mat) {
	stance := stanceOf(t, s.weapon, "ready")
	bones, weapon = k.place(acting(stance, act, ms))
	if s.planted > 0 && ms > s.planted {
		_, weapon = k.place(acting(stance, act, s.planted))
	}
	return bones, weapon
}

// shapeOf is a skill's black shape from the right, as on its board: a point
// of the picture is true where something is.
func (k *clipActor) shapeOf(t *testing.T, s heldClip, act *pose.Action) *weaponPainter {
	p := newWeaponPainter()
	p.look([3]float64{0.35, 1.75, 0}, 82, 5, 8.4, 46)
	bones, weapon := k.at(t, s, act, s.shown)
	k.paint(p, bones, weapon)
	return p
}

func TestTheClipsOfTheCrossbowToTheSpear(t *testing.T) {
	seen, count := map[string]bool{}, map[string]int{}
	for _, s := range crossbowToSpearClips {
		act := heldClipOf(t, s)
		count[s.weapon]++
		if err := pose.CheckMoveName(s.clip); err != nil || seen[s.clip] {
			t.Errorf("%s: its name is taken, or cannot be a clip's: %v", s.clip, err)
		}
		seen[s.clip] = true
		if !act.Full || act.NoHit || act.Loop || act.Hold {
			t.Errorf("%s is not a full clip with a hit", s.clip)
		}
		if got := act.Hit * 1000; math.Abs(got-s.hit) > 1e-6 {
			t.Errorf("%s hits at %v ms, want %v", s.clip, got, s.hit)
		}
		if len(act.FP) == 0 {
			t.Errorf("%s has no first-person keys", s.clip)
		}
		if s.shown <= 0 || s.shown >= act.Length()*1000 {
			t.Errorf("%s is shown at %v ms, outside the clip", s.clip, s.shown)
		}
		// It starts from the stance and ends in it.
		k := newClipActor(t, s.weapon)
		stance := stanceOf(t, s.weapon, "ready")
		rest, _ := k.place(acting(stance, nil, 0))
		for _, ms := range []float64{0, act.Length() * 1000} {
			b, _ := k.place(acting(stance, act, ms))
			for bone := range b {
				if d := blocksApart(b[bone].Origin(), rest[bone].Origin()); d > 0.05 {
					t.Errorf("%s: at %v ms bone %d is %.2f blocks from the stance", s.clip, ms, bone, d)
				}
			}
		}
	}
	for _, w := range crossbowToSpear {
		if count[w.id] < 7 { // the basic attack, five skills and the mastery
			t.Errorf("%s has %d clips, want 7 or more", w.id, count[w.id])
		}
	}
}

func blocksApart(a, b [3]float64) float64 {
	return math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2])
}

// The body stands on the ground through each clip: no part of a leg sinks
// in, only a hop floats, and nothing jumps from one place to another.
func TestTheClipsOfTheCrossbowToTheSpearStandOnTheGround(t *testing.T) {
	for _, s := range crossbowToSpearClips {
		act, k := heldClipOf(t, s), newClipActor(t, s.weapon)
		low, high, off, fast := 0.0, 0.0, 0.0, 0.0
		var lowAt, highAt, offAt, fastAt float64
		var last [3]float64
		// The far hand holds the long weapons too when they strike, but for
		// the mastery of the Spear, whose arm flies back.
		if (s.weapon == "crossbow" || s.weapon == "spear") && s.clip != "spear-blink" && s.planted == 0 {
			when := s.hit
			if s.clip == "crossbow-windup" {
				when = s.shown // its hit is the first click; it shoots as it is let go
			}
			b, w := k.at(t, s, act, when)
			at := func(y float64) [3]float64 { return w.Apply([3]float64{0, y, 0}) }
			if d := offLine(b[pose.BoneGripL].Origin(), at(k.it.Lo[1]), at(k.it.Hi[1])); d > 0.35 {
				t.Errorf("%s: the left fist is %.2f blocks from the weapon at the hit", s.clip, d)
			}
		}
		for ms := 0.0; ms < act.Length()*1000; ms += 10 {
			b, w := k.at(t, s, act, ms)
			l := k.lowest(b)
			if l < low {
				low, lowAt = l, ms
			}
			if l > high {
				high, highAt = l, ms
			}
			end := func(y float64) [3]float64 { return w.Apply([3]float64{0, y, 0}) }
			if d := offLine(b[pose.BoneGripL].Origin(), end(k.it.Lo[1]), end(k.it.Hi[1])); d > off {
				off, offAt = d, ms
			}
			head := b[pose.BoneHead].Origin()
			if d := blocksApart(head, last) / 0.01; ms > 0 && d > fast {
				fast, fastAt = d, ms
			}
			last = head
		}
		t.Logf("%-20s sinks %.2f at %v, floats %.2f at %v, the left fist is off by %.2f at %v, the head goes %.0f blocks/s at %v", s.clip, -low, lowAt, high, highAt, off, offAt, fast, fastAt)
		if low < -0.12 {
			t.Errorf("%s: a leg is %.2f blocks in the ground at %v ms", s.clip, -low, lowAt)
		}
		if high > 0.12 && !s.hops {
			t.Errorf("%s: the body floats %.2f blocks up at %v ms", s.clip, high, highAt)
		}
		if fast > 40 {
			t.Errorf("%s: the head jumps, at %.0f blocks a second, at %v ms", s.clip, fast, fastAt)
		}
	}
}

// Each skill can be told from its black shape alone (#469, #478): no two
// shapes of a weapon lie over each other well, wherever they are put.
func TestTheClipsOfTheCrossbowToTheSpearLookDifferent(t *testing.T) {
	for _, w := range crossbowToSpear {
		k := newClipActor(t, w.id)
		var names []string
		var shapes []*weaponPainter
		for _, s := range crossbowToSpearClips {
			if s.weapon == w.id {
				names, shapes = append(names, s.clip), append(shapes, k.shapeOf(t, s, heldClipOf(t, s)))
			}
		}
		for i := range shapes {
			for j := range i {
				same := shapesShare(shapes[i], shapes[j])
				t.Logf("%.2f %s and %s", same, names[i], names[j])
				if same > 0.72 {
					t.Errorf("%s and %s have nearly the same shape: they share %.0f%%", names[i], names[j], 100*same)
				}
			}
		}
	}
}

// shapesShare gives the share of two shapes that they have in common, laid over
// each other as well as they go.
func shapesShare(a, b *weaponPainter) float64 {
	const step, far = 8, 160
	best := 0.0
	for dy := -far / 2; dy <= far/2; dy += 2 * step {
		for dx := -far; dx <= far; dx += 2 * step {
			both, any := 0, 0
			for y := 0; y < paintH; y += step {
				for x := 0; x < paintW; x += step {
					p := a.depth[y*paintW+x] > 0
					q := y+dy >= 0 && y+dy < paintH && x+dx >= 0 && x+dx < paintW && b.depth[(y+dy)*paintW+x+dx] > 0
					if p && q {
						both++
					}
					if p || q {
						any++
					}
				}
			}
			best = max(best, float64(both)/float64(any))
		}
	}
	return best
}

// The sheets are drawn without a window:
//
//	CLIP_SHEETS=dir go test -run TestDrawTheClipsOfTheCrossbowToTheSpear ./cmd/internal/figure
//
// <weapon>-shapes.png has the black shape of each skill, in the order of
// crossbowToSpearClips; <weapon>-clips.png has a row for each skill, from
// its start to its end, with a bar over the hit; <weapon>-first.png is the
// same through the player's own eyes.
func TestDrawTheClipsOfTheCrossbowToTheSpear(t *testing.T) {
	dir := os.Getenv("CLIP_SHEETS")
	if dir == "" {
		t.Skip("CLIP_SHEETS is not set")
	}
	const frames = 12
	for _, w := range crossbowToSpear {
		if o := os.Getenv("CLIP_WEAPON"); o != "" && o != w.id {
			continue
		}
		k := newClipActor(t, w.id)
		var clips []heldClip
		for _, s := range crossbowToSpearClips {
			if s.weapon == w.id {
				clips = append(clips, s)
			}
		}
		const cw, ch = sheetW / 2, sheetH / 2
		shapes := image.NewNRGBA(image.Rect(0, 0, len(clips)*sheetW*2/3, sheetH*2/3))
		film := image.NewNRGBA(image.Rect(0, 0, frames*cw, len(clips)*ch))
		first := image.NewNRGBA(film.Rect)
		for i, s := range clips {
			act := heldClipOf(t, s)
			black := k.shapeOf(t, s, act)
			for n := range black.col {
				black.col[n] = color.NRGBA{16, 14, 20, 255}
				if black.depth[n] == 0 {
					black.col[n], black.depth[n] = color.NRGBA{236, 228, 212, 255}, 1
				}
			}
			putShrunk(shapes, image.Pt(i*sheetW*2/3, 0), black.picture(), 2, 3)
			for j := range frames {
				ms := act.Length() * 1000 * float64(j) / frames
				hit := math.Abs(ms-s.hit) <= act.Length()*1000/frames/2
				if hit {
					ms = s.hit
				}
				p := newWeaponPainter()
				p.look([3]float64{0.3, 1.75, 0}, 62, 10, 8.4, 38)
				p.ground = true
				bones, weapon := k.at(t, s, act, ms)
				k.paint(p, bones, weapon)
				putShrunk(film, image.Pt(j*cw, i*ch), p.picture(), 1, 2)
				putShrunk(first, image.Pt(j*cw, i*ch), k.eyes(acting(stanceOf(t, s.weapon, "ready"), act, ms), s.planted == 0 || ms <= s.planted), 1, 2)
				if hit {
					for _, sheet := range []*image.NRGBA{film, first} {
						draw.Draw(sheet, image.Rect(j*cw, i*ch, (j+1)*cw, i*ch+4), image.Black, image.Point{}, draw.Src)
					}
				}
			}
		}
		for name, img := range map[string]image.Image{"shapes": shapes, "clips": film, "first": first} {
			out, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%s.png", w.id, name)))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(out, img); err != nil {
				t.Fatal(err)
			}
			if err := out.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// eyes draws the arms as the player sees them, 70 degrees high on a wide
// screen that fills the cell from side to side.
func (k *clipActor) eyes(a acted, holds bool) image.Image {
	fp := &FirstPerson{Model: &k.m, Pose: a.eyes, Main: k.it, View: viewmodel.Tuned().Moved(a.off)}
	p := newWeaponPainter()
	wide := math.Tan(35*math.Pi/180) * 16 / 9
	p.ahead, p.right, p.up, p.zoom = [3]float64{1, 0, 0}, [3]float64{0, 0, 1}, [3]float64{0, 1, 0}, sheetW/wide/sheetH
	placed := fp.place()
	for bone, part := range k.body.parts() {
		if part != nil && fp.Drawn(bone) {
			p.part(part, placed[bone])
		}
	}
	if holds {
		p.part(k.g, placed[pose.BoneGripR].Then(fp.main().at))
	}
	img := image.NewNRGBA(image.Rect(0, 0, sheetW, sheetH))
	draw.Draw(img, img.Bounds(), p.picture(), image.Point{}, draw.Src)
	const bar = (sheetH - sheetW*9/16) / 2
	draw.Draw(img, image.Rect(0, 0, sheetW, bar), image.Black, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(0, sheetH-bar, sheetW, sheetH), image.Black, image.Point{}, draw.Src)
	return img
}

// putShrunk puts a picture on a sheet at num/den of its size.
func putShrunk(sheet *image.NRGBA, to image.Point, img image.Image, num, den int) {
	r := img.Bounds()
	for y := range r.Dy() * num / den {
		for x := range r.Dx() * num / den {
			sheet.Set(to.X+x, to.Y+y, img.At(x*den/num, y*den/num))
		}
	}
}
