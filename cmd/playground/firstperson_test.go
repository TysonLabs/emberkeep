package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/physics"
)

func TestTheViewsAreNamed(t *testing.T) {
	for name, want := range map[string]int{"third": thirdView, "First": firstView, " both ": bothView} {
		if got, err := viewNamed(name); err != nil || got != want {
			t.Errorf("-view %q: %v %v, want %v", name, got, err, want)
		}
	}
	if _, err := viewNamed("top"); err == nil {
		t.Error("-view top was taken")
	}
}

// The safe areas lie on the 1280x720 screen, and the fighting bar and the
// travel prompt are where the game lays them out.
func TestTheSafeAreasAreTheGames(t *testing.T) {
	areas := safeAreas()
	bar := ui.FightBand(fightSlots, designW, designH)
	for _, a := range areas {
		if a.r.X < 0 || a.r.Y < 0 || a.r.X+a.r.W > designW || a.r.Y+a.r.H > designH {
			t.Errorf("%s %v is off the screen", a.name, a.r)
		}
	}
	if areas[2].r != bar {
		t.Errorf("the fighting bar is %v, the game's is %v", areas[2].r, bar)
	}
	if p := areas[3].r; p.Y+p.H > bar.Y {
		t.Errorf("the travel prompt %v is not above the bar %v", p, bar)
	}
}

func TestTheFirstPersonBoxIsTheGamesShape(t *testing.T) {
	for _, c := range [][4]float32{{0, 0, 1280, 720}, {0, 0, 1100, 800}, {550, 0, 550, 800}, {0, 0, 2000, 600}} {
		b := fpBox(c[0], c[1], c[2], c[3])
		if math.Abs(float64(b.Width/b.Height)-16.0/9) > 1e-4 {
			t.Errorf("%v: the box %v is not 16:9", c, b)
		}
		if b.X < c[0]-0.01 || b.Y < c[1]-0.01 || b.X+b.Width > c[0]+c[2]+0.01 || b.Y+b.Height > c[1]+c[3]+0.01 {
			t.Errorf("%v: the box %v is outside it", c, b)
		}
	}
}

func TestTheFirstPersonSceneKeepsTheStageLightAndHidesTheBody(t *testing.T) {
	drew := false
	s := firstPersonScene(shown{sun: 0.75, draw: func() { drew = true }})
	if s.sun != 0.75 {
		t.Errorf("first-person stage light is %v, want 0.75", s.sun)
	}
	s.draw()
	if drew {
		t.Error("the body is drawn in the first-person world")
	}
}

// A box's share on screen: whole in the middle, half when it hangs off
// the bottom, none behind the eye.
func TestAShareOfABoxIsOnScreen(t *testing.T) {
	l, _, _ := eyeLens(0, 0)
	box := func(x, y, z, size float64) (c [8][3]float64) {
		for i := range c {
			for k := range 3 {
				c[i][k] = [3]float64{x, y, z}[k] - size/2
				if i&(1<<k) != 0 {
					c[i][k] += size
				}
			}
		}
		return c
	}
	eye := float64(physics.EyeHeight)
	if s := shareOnScreen(box(4, eye, 0, 0.2), l, 1280, 720); math.Abs(s.area-1) > 1e-6 || math.Abs(s.top-1) > 1e-6 {
		t.Errorf("a box in the middle: %+v", s)
	}
	// The bottom edge of the view, 4 blocks ahead, is tan(35°)*4 below the eye.
	bottom := eye - math.Tan(35*math.Pi/180)*4
	s := shareOnScreen(box(4, bottom, 0, 0.2), l, 1280, 720)
	if math.Abs(s.top-0.5) > 0.05 || math.Abs(s.area-0.5) > 0.05 {
		t.Errorf("a box across the bottom edge: %+v, want about half", s)
	}
	if s := shareOnScreen(box(-2, eye, 0, 0.2), l, 1280, 720); !s.behind {
		t.Errorf("a box behind the eye: %+v", s)
	}
}

func TestTheReadoutSaysWhetherTheFistShows(t *testing.T) {
	if got := fistWords(0, 75); got != "fist hidden by the shield" {
		t.Errorf("no points seen: %q", got)
	}
	if got := fistWords(3, 75); got != "FIST SHOWS: 3 of 75 points" {
		t.Errorf("three points seen: %q", got)
	}
}

// Only the points in front of the eye and inside the screen count.
func TestOnlyPointsOnTheScreenCount(t *testing.T) {
	l := rl.Camera3D{Position: rl.NewVector3(0, 0, 0), Target: rl.NewVector3(1, 0, 0), Up: rl.NewVector3(0, 1, 0), Fovy: 70, Projection: rl.CameraPerspective}
	pts := [][3]float64{{4, 0, 0}, {-4, 0, 0}, {4, 40, 0}, {4, 0.5, 0.5}}
	if n := onScreen(pts, l, 1280, 720); n != 2 {
		t.Errorf("%d points on the screen, want 2", n)
	}
}
