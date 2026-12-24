package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

const viewW, viewH = 256, 144 // the shape of the game's window

// viewEvery is how far apart the looks at a clip are, in seconds.
const viewEvery = 1.0 / 30

// viewed is what a weapon and its arms cover at one moment.
type viewed struct {
	all, ahead float64 // of the whole view, and of the enemy straight ahead
	aim        bool    // the aim point is hidden
}

// viewer looks through a keeper's eyes at a weapon of a level.
type viewer struct {
	f     progress.Type
	level int
	cov   *figure.Covers
}

func (v viewer) see(a *pose.Animator) viewed {
	own := &models[0]
	main, off := arms(own, v.f)
	made, later := carried(v.f, v.level, a)
	if later {
		main, off = made.main, made.off
	}
	p, moved := a.FirstPerson()
	v.cov.Draw(&figure.FirstPerson{Model: own, Pose: p, Main: main, Off: off, Worn: made.worn, Prop: made.prop,
		View: viewmodel.Tuned().Placed(moved, a.Gait(), false)}, fieldOfView)
	s := viewed{all: v.cov.Share(-1, 1, -1, 1), ahead: v.cov.Share(-aheadWide, aheadWide, aheadLow, aheadHigh)}
	s.aim = v.cov.Share(-aimWide*float64(viewH)/viewW, aimWide*float64(viewH)/viewW, -aimWide, aimWide) > 0.25
	return s
}

// The aim point is the reticule, and the enemy ahead is one as big as a
// sproutling some 8 blocks off, on the level: parts of the view from -1 to 1.
const (
	aimWide             = 0.05
	aheadWide           = 0.07
	aheadLow, aheadHigh = -0.5, 0.0
	aheadHidden         = 0.5 // this much of the enemy hidden is an enemy hidden
)

func (v viewer) body() *pose.Animator {
	a := &pose.Animator{Body: models[0].Body}
	for range 60 {
		a.Advance(v.in(), 1.0/60)
	}
	return a
}

func (v viewer) in() pose.Input {
	return pose.Input{Ground: true, Ready: true, Rest: restOf(&models[0], true, v.f)}
}

// clip plays a movement from the rest, a held one twice round, and gives
// each look at it.
func (v viewer) clip(act *pose.Action, look func(at float64, s viewed)) {
	a := v.body()
	if !a.Start(act) {
		return
	}
	from, to, round := act.Repeats()
	more := 0.0
	if round {
		more = 2 * (to - from)
	}
	for t := 0.0; t < act.Length()+more; t += viewEvery {
		a.Advance(v.in(), viewEvery)
		if at := t; round && t > to {
			if at -= more; at < to {
				at = from + math.Mod(t-from, to-from)
			}
			a.Hold(at)
		}
		look(t, v.see(a))
	}
}

// clipsOf gives every movement of a weapon in play, with its Twists' and its
// mastery's.
func clipsOf(f progress.Type) (acts []*pose.Action) {
	var add func(s *combat.Skill)
	add = func(s *combat.Skill) {
		if s == nil {
			return
		}
		if s.Act != nil && !slices.Contains(acts, s.Act) {
			acts = append(acts, s.Act)
		}
	}
	w := combat.Of(f)
	from := func(w *combat.Weapon) {
		add(&w.Basic)
		for i := range w.Steps {
			add(&w.Steps[i])
		}
		for i := range w.Skills {
			add(&w.Skills[i])
		}
	}
	from(w)
	for at := range progress.Perks {
		for c := range w.Choices(at) {
			var tw progress.Twists
			tw.Picks[at] = uint8(c + 1)
			from(w.Twisted(tw))
		}
	}
	for _, act := range pose.Moves { // a second press's, and an own part's
		dash := strings.ReplaceAll(f.ID(), "_", "-")
		if f >= progress.Basics && strings.HasPrefix(act.Name, dash+"-") && !act.Loop && !slices.Contains(acts, act) {
			acts = append(acts, act)
		}
	}
	slices.SortFunc(acts, func(a, b *pose.Action) int { return strings.Compare(a.Name, b.Name) })
	return acts
}

func withShapes(t *testing.T) {
	was, wasStarters := models, starters
	models, starters = figure.Shapes(), figure.StarterItems(false)
	t.Cleanup(func() { models, starters = was, wasStarters })
}

// The limits of docs/weapons.md, "The view through its keeper's eyes". They
// stand a little above the starters: the sword and shield, the largest of
// them, take 11.0% at rest and 23.2% in Shield Bang.
const (
	restMost    = 0.12 // of the view, at rest
	momentMost  = 0.24 // of the view, at any moment of any movement
	aheadAtRest = 0.10 // of the enemy straight ahead, at rest
	hiddenMost  = 0.2  // seconds in a row the aim point or the enemy is hidden
)

// startersView is what the starters cover, at rest and at most. A change to
// a later weapon does not touch them; change these only with the starters.
var startersView = map[progress.Type][2]float64{
	progress.SwordShield: {0.110, 0.232},
	progress.Bow:         {0.064, 0.135},
	progress.FireStaff:   {0.057, 0.066},
	progress.EmberCenser: {0.066, 0.136},
}

// With WEAPON_VIEWS=dir it also writes a strip of small pictures of each
// movement, 0.1 seconds apart, and ONLY=spear,sling looks at just those.
func TestWeaponsLeaveTheView(t *testing.T) {
	withShapes(t)
	dir := os.Getenv("WEAPON_VIEWS")
	for _, f := range progress.AllBuilt() {
		if o := os.Getenv("ONLY"); o != "" && !strings.Contains(o, f.ID()) {
			continue
		}
		for _, level := range []int{1, 10} {
			if f < progress.Basics && level > 1 {
				continue
			}
			v := viewer{f, level, figure.NewCovers(viewW, viewH)}
			rest := v.see(v.body())
			t.Logf("%-14s %2d rest %4.1f%% ahead %3.0f%%", f.ID(), level, 100*rest.all, 100*rest.ahead)
			if rest.all > restMost {
				t.Errorf("%s at level %d takes %.1f%% of the view at rest, above %.0f%%", f.ID(), level, 100*rest.all, 100*restMost)
			}
			if rest.aim || rest.ahead > aheadAtRest {
				t.Errorf("%s at level %d stands before the aim point (%v) or the enemy ahead (%.0f%% of it) at rest", f.ID(), level, rest.aim, 100*rest.ahead)
			}
			largest := rest.all
			for _, act := range clipsOf(f) {
				var most, mostAt, aim, ahead, aimMost, aheadMost float64
				var strip []*image.NRGBA
				v.clip(act, func(at float64, s viewed) {
					if s.all > most {
						most, mostAt = s.all, at
					}
					if aim += viewEvery; !s.aim {
						aim = 0
					}
					if ahead += viewEvery; s.ahead <= aheadHidden {
						ahead = 0
					}
					aimMost, aheadMost = max(aimMost, aim), max(aheadMost, ahead)
					if dir != "" && at >= 0.1*float64(len(strip)) {
						strip = append(strip, picture(v.cov))
					}
				})
				largest = max(largest, most)
				said := fmt.Sprintf("%-34s level %2d: most %4.1f%% at %4.0f of %4.0f ms, aim point hidden %3.0f ms, enemy ahead %3.0f ms",
					act.Name, level, 100*most, 1000*mostAt, 1000*act.Length(), 1000*aimMost, 1000*aheadMost)
				t.Log("    " + said)
				hidden := max(aimMost, aheadMost)
				if f == progress.Bow {
					hidden = aimMost // a drawn bow is aimed over the hand that draws it (#478)
				}
				if most > momentMost || hidden > hiddenMost+0.001 {
					t.Errorf("above the limits (%.0f%%, %.0f ms): %s", 100*momentMost, 1000*hiddenMost, said)
				}
				if dir != "" && (level == 10 || f < progress.Basics) {
					writeStrip(t, filepath.Join(dir, act.Name+".png"), strip)
				}
			}
			if was, ok := startersView[f]; ok && (math.Abs(rest.all-was[0]) > 0.001 || math.Abs(largest-was[1]) > 0.001) {
				t.Errorf("the starter %s covers %.1f%% at rest and %.1f%% at most, not %.1f%% and %.1f%%", f.ID(), 100*rest.all, 100*largest, 100*was[0], 100*was[1])
			}
		}
	}
}

// Nothing shades a glow, so a large pale one is a blank patch by day and at
// night. A later weapon's pale glows have more than one tone.
func TestPaleGlowsKeepTheirDrawing(t *testing.T) {
	withShapes(t)
	const blankMost = 3 // voxels
	for _, f := range progress.AllBuilt() {
		if f < progress.Basics {
			continue
		}
		for _, level := range []int{1, 5, 10} {
			made, _ := madeFor(f, level)
			check := func(what string, side int) {
				t.Logf("%-14s %2d %-6s %d", f.ID(), level, what, side)
				if side > blankMost {
					t.Errorf("%s at level %d: a square of %d voxels of its %s is one pale glow", f.ID(), level, side, what)
				}
			}
			if made.main != nil {
				check("main", made.main.Blank())
			}
			if made.off != nil {
				check("off", made.off.Blank())
			}
			if made.worn != nil {
				for _, w := range made.worn.Worn {
					check(w.Name, w.Blank())
				}
			}
		}
	}
}

func picture(c *figure.Covers) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, c.W, c.H))
	for i, p := range c.Pix {
		if p.A == 0 {
			p = color.NRGBA{120, 170, 215, 255}
			if i/c.W > c.H/2 {
				p = color.NRGBA{100, 150, 90, 255}
			}
		}
		img.SetNRGBA(i%c.W, i/c.W, p)
	}
	for d := -3; d <= 3; d++ {
		img.SetNRGBA(c.W/2+d, c.H/2, color.NRGBA{255, 0, 0, 255})
		img.SetNRGBA(c.W/2, c.H/2+d, color.NRGBA{255, 0, 0, 255})
	}
	return img
}

func writeStrip(t *testing.T, path string, strip []*image.NRGBA) {
	const across = 6
	rows := (len(strip) + across - 1) / across
	img := image.NewNRGBA(image.Rect(0, 0, across*(viewW+4), rows*(viewH+4)))
	for i, s := range strip {
		ox, oy := i%across*(viewW+4), i/across*(viewH+4)
		for y := range viewH {
			copy(img.Pix[img.PixOffset(ox, oy+y):], s.Pix[s.PixOffset(0, y):s.PixOffset(0, y)+4*viewW])
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
