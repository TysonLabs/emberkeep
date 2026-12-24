package figure

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// skillClip is the clip of a skill of the Sling, the Warding Bell, the Twin
// Daggers or the Throwing Axes: in data/animation, as <rest>-<skill>.json.
type skillClip struct {
	skill string
	level int
	shown float64 // the moment that tells it best, in seconds: its hit, but for a slide or the last of three rings
	hop   float64 // how high it leaves the ground, in blocks
}

// slingToAxesSkills lists each weapon's clips: the basic attack, the five
// skills, and the mastery (level 10).
var slingToAxesSkills = map[pose.Rest][]skillClip{
	"sling": {{"scoop", 1, .34, 0}, {"splat-pot", 1, .44, 0}, {"smoke-pot", 2, .16, 0}, {"bouncy-ball", 4, .38, 0},
		{"sticky-jam", 6, .40, 0}, {"giant-marble", 8, .70, 0}, {"help-from-a-friend", 10, .70, .9}},
	"warding-bell": {{"ding", 1, .34, 0}, {"big-bell", 1, .48, 0}, {"my-own-bell", 2, .22, 0}, {"ring-back", 4, .30, 0},
		{"lullaby", 6, .82, 0}, {"evening-song", 8, 1.5, 0}, {"whole-spire-sings", 10, 1.5, 0}},
	"twin-daggers": {{"quick-cuts", 1, .33, 0}, {"behind-you", 1, .28, 0}, {"slip-away", 2, .20, 0}, {"little-boo", 4, .32, 0},
		{"button-toss", 6, .32, 0}, {"burglars-dance", 8, .90, 1.1}, {"whole-gang", 10, .90, 1.1}},
	"throwing-axes": {{"toss", 1, .34, 0}, {"come-back", 1, .40, 0}, {"sidestep-toss", 2, .30, 0}, {"chop-chop", 4, .40, 0},
		{"bouncer", 6, .42, 0}, {"kitchen-storm", 8, .46, 0}, {"and-the-kitchen-sink", 10, .52, 0}},
}

// bodyAt gives the body at a time into one of the clips, over the weapon's
// ready stance. The clips place the hips and feet themselves (#478), so
// nothing plants the feet here.
func (w laterWeapon) bodyAt(t *testing.T, c *pose.Action, at float64) pose.Pose {
	t.Helper()
	p := pose.Pose{Body: voxBody, Hips: voxBody.HipHeight()}
	p = w.clip(t, "ready").Laid(0, p)
	// The ready stance's legs are small shifts of the standing ones.
	return c.Laid(math.Min(at, c.Length()-1e-4), p)
}

// lowestLeg is how high the lowest corner of the hips and legs is.
func lowestLeg(parts []*grid, p *pose.Pose) float64 {
	at := voxBody.Rig().Place(p.Stance(nil), rig.Shift(0, p.Hips, 0), nil)
	low := math.Inf(1)
	for _, b := range []int{pose.BonePelvis, pose.BoneThighR, pose.BoneThighL, pose.BoneShinR, pose.BoneShinL, pose.BoneFootR, pose.BoneFootL, pose.BoneToeR, pose.BoneToeL} {
		pos, _, _ := parts[b].faces()
		for i := 0; i < len(pos); i += 3 {
			low = min(low, at[b].Apply([3]float64{float64(pos[i]), float64(pos[i+1]), float64(pos[i+2])})[1])
		}
	}
	return low
}

// Every skill has its clip: a whole-body one with a hit in its strike, that
// comes from the guard and goes back to it, and that both views show.
func TestSlingToAxesClips(t *testing.T) {
	for _, w := range laterWeapons() {
		skills := slingToAxesSkills[w.rest]
		if len(skills) != 7 {
			t.Errorf("%s has %d clips, want its six skills and its mastery", w.rest, len(skills))
		}
		for _, s := range skills {
			c := w.clip(t, s.skill)
			if !c.Full || c.Loop || c.NoHit || c.Hold {
				t.Errorf("%s: want a full clip that hits once", c.Name)
			}
			if s.shown < c.WindUp || s.shown > c.WindUp+c.Strike {
				t.Errorf("%s is told by %.2f s, outside its strike", c.Name, s.shown)
			}
			for view, keys := range map[string][]pose.Key{"third": c.Keys, "first": c.FP} {
				if len(keys) < 4 {
					t.Fatalf("%s has %d %s-person keys", c.Name, len(keys), view)
				}
				hit := false
				for i, k := range keys {
					set := false
					for j := range pose.Joints {
						_, ok := k.Value(j)
						set = set || ok
					}
					if edge := i == 0 || i == len(keys)-1; edge == set {
						t.Errorf("%s: %s-person key %d (%s) sets joints: %v", c.Name, view, i+1, k.Name, set)
					}
					hit = hit || math.Abs(k.At-c.HitTime()) < 0.011
				}
				if !hit {
					t.Errorf("%s: no %s-person key at its hit", c.Name, view)
				}
			}
		}
	}
}

// The clips place the feet, so none may sink in the floor or float over it.
func TestSlingToAxesClipsStandOnTheGround(t *testing.T) {
	parts := gearSets[0].sculpt().parts()
	const deep, high = 0.12, 0.12
	for _, w := range laterWeapons() {
		for _, s := range slingToAxesSkills[w.rest] {
			c := w.clip(t, s.skill)
			low, top, lowAt, topAt := math.Inf(1), math.Inf(-1), 0.0, 0.0
			for at := 0.0; at < c.Length(); at += 0.02 {
				p := w.bodyAt(t, c, at)
				l := lowestLeg(parts, &p)
				if l < low {
					low, lowAt = l, at
				}
				if l > top {
					top, topAt = l, at
				}
			}
			if low < -deep {
				t.Errorf("%s: a foot is %.2f blocks under the ground at %.0f ms", c.Name, -low, lowAt*1000)
			}
			if top > high+s.hop {
				t.Errorf("%s: the body is %.2f blocks up at %.0f ms", c.Name, top, topAt*1000)
			}
		}
	}
}

// views are where the black shapes are seen from: beside the keeper, half in
// front, and behind the shoulder, as a player sees their own keeper.
var clipViews = []float64{80 * math.Pi / 180, 38 * math.Pi / 180, 205 * math.Pi / 180}

// drawBody draws the keeper with the weapon in a pose; black fills it in.
func (w laterWeapon) drawBody(p *pose.Pose, yaw float64, black bool) *softView {
	c := gearSets[0].sculpt()
	placed := voxBody.Rig().Place(p.Stance(nil), rig.Shift(0, p.Hips, 0), nil)
	s := newSoftView(cellH - 4)
	s.look([3]float64{0.25, 1.9, 0}, yaw, 6*math.Pi/180, 9.2, 35)
	if !black {
		s.floor()
	}
	for bone, g := range c.parts() {
		if g != nil {
			s.grid(g, placed[bone])
		}
	}
	items := w.items(StagePlain)
	for i, g := range w.grids(StagePlain) {
		it := items[i]
		if it.Slot == MainHand {
			it = edged(it, p.BladeEdge)
		}
		s.grid(g, placed[it.Slot.bone()].Then(it.at))
	}
	if black {
		for i := range s.pix {
			s.pix[i] = color.NRGBA{238, 230, 208, 255}
			if !math.IsInf(s.depth[i], 1) {
				s.pix[i] = color.NRGBA{10, 10, 10, 255}
			}
		}
	}
	return s
}

// shapesAlike is how much of two black shapes lies on both: 1 for the same.
func shapesAlike(a, b *softView) float64 {
	both, any := 0, 0
	for i := range a.depth {
		x, y := !math.IsInf(a.depth[i], 1), !math.IsInf(b.depth[i], 1)
		if x && y {
			both++
		}
		if x || y {
			any++
		}
	}
	return float64(both) / float64(any)
}

// Each skill can be told from its black shape alone: no two of a weapon's
// skills fill much the same place, seen from the side.
func TestSlingToAxesSkillsHaveTheirOwnShapes(t *testing.T) {
	const alike = 0.62
	for _, w := range laterWeapons() {
		var shapes []*softView
		skills := slingToAxesSkills[w.rest]
		for i, s := range skills {
			p := w.bodyAt(t, w.clip(t, s.skill), s.shown)
			shapes = append(shapes, w.drawBody(&p, clipViews[0], true))
			for j := range i {
				if v := shapesAlike(shapes[i], shapes[j]); v > alike {
					t.Errorf("%s: %s and %s share %.0f%% of their shape", w.rest, s.skill, skills[j].skill, v*100)
				}
			}
		}
	}
}

// The silhouette sheets, drawn on the processor with no window:
//
//	CLIP_SHEETS=/tmp/sheets go test -run TestDrawSlingToAxesClips ./cmd/internal/figure
//
// <weapon>-shapes.png has a column for each skill, black, from each of
// clipViews; <weapon>-clips.png a row for each skill, its whole clip;
// <weapon>-first.png the same through the player's eyes.
func TestDrawSlingToAxesClips(t *testing.T) {
	dir := os.Getenv("CLIP_SHEETS")
	if dir == "" {
		t.Skip("CLIP_SHEETS is not set")
	}
	const frames, w2, h2 = 9, cellW / 2, cellH / 2
	const e2 = cellW / 2 * 9 / 16
	for _, w := range laterWeapons() {
		skills := slingToAxesSkills[w.rest]
		shapes := image.NewNRGBA(image.Rect(0, 0, w2*len(skills), h2*len(clipViews)))
		clips := image.NewNRGBA(image.Rect(0, 0, w2*frames, h2*len(skills)))
		first := image.NewNRGBA(image.Rect(0, 0, w2*frames, e2*len(skills)))
		put := func(on *image.NRGBA, col, row, tall int, s *softView) {
			img, at := s.image(), image.Pt(col*w2, row*tall)
			for y := range tall - 2 {
				for x := range w2 - 2 {
					on.Set(at.X+x, at.Y+y, img.At(min(2*x, img.Bounds().Dx()-1), min(2*y, img.Bounds().Dy()-1)))
				}
			}
		}
		for i, s := range skills {
			c := w.clip(t, s.skill)
			p := w.bodyAt(t, c, s.shown)
			for row, yaw := range clipViews {
				put(shapes, i, row, h2, w.drawBody(&p, yaw, true))
			}
			for j := range frames {
				at := c.Length() * float64(j) / (frames - 1)
				if math.Abs(at-s.shown) <= c.Length()/(frames-1)/2 {
					at = s.shown
				}
				p := w.bodyAt(t, c, at)
				put(clips, j, i, h2, w.drawBody(&p, 60*math.Pi/180, false))
				put(first, j, i, e2, w.eyesAt(t, c, at))
				if at == s.shown {
					mark := image.Rect(j*w2, i*h2, (j+1)*w2-2, i*h2+4)
					draw.Draw(clips, mark, image.Black, image.Point{}, draw.Src)
				}
			}
		}
		for name, img := range map[string]image.Image{"shapes": shapes, "clips": clips, "first": first} {
			if err := savePNG(filepath.Join(dir, fmt.Sprintf("%s-%s.png", w.rest, name)), img); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// eyesAt draws the arms at a time into a clip as the player sees them.
func (w laterWeapon) eyesAt(t *testing.T, c *pose.Action, at float64) *softView {
	a := w.animator(t, pose.Input{Ground: true, Ready: true, Rest: w.rest})
	a.Start(c)
	for past := 0.0; past < min(at, c.Length()-1e-3)-1e-9; {
		dt := min(1.0/60, at-past)
		a.Advance(pose.Input{Ground: true, Ready: true, Rest: w.rest}, dt)
		past += dt
	}
	return w.eyes(a)
}

// eyes draws an animator's arms, and what they hold, in first person.
func (w laterWeapon) eyes(a *pose.Animator) *softView {
	p, off := a.FirstPerson()
	c := gearSets[0].sculpt()
	m := newModel("keeper", "", c, false)
	f := &FirstPerson{Model: &m, Pose: p, View: viewmodel.Tuned().Moved(off)}
	placed := f.place()
	s := newSoftView((cellW - 4) * 9 / 16) // the shape of the game's window
	s.look([3]float64{1, 0, 0}, math.Pi, 0, 1, 70)
	for bone, g := range c.parts() {
		if g != nil && f.Drawn(bone) {
			s.grid(g, placed[bone])
		}
	}
	items := w.items(StagePlain)
	for i, g := range w.grids(StagePlain) {
		it := items[i]
		if it.Slot == MainHand {
			it = edged(it, p.BladeEdge)
		}
		s.grid(g, placed[it.Slot.bone()].Then(it.at))
	}
	return s
}
