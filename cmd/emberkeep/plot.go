package main

import (
	"math"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/smallmap"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The border of the player's own hexagon of land, drawn as a low fence of
// light on the ground. The H key shows and hides it. It is only a picture:
// the rules of the land are in worldgen.

// plot is the border of one hexagon, as line segments that follow the ground.
type plot struct {
	shown  bool
	middle [2]float64   // the middle of the hexagon
	lines  []rl.Vector3 // pairs of points
	posts  []rl.Vector3 // the foot of each post
}

func newPlot() *plot { return &plot{} }

// groundAt returns the height of the top of the ground or water in a column:
// the highest block that is not air, leaves or a trunk. The Map
// skips the same blocks (smallmap.Skipped).
func groundAt(w *world.World, x, z int) float32 {
	for y := w.Ceiling(x, z) - 1; y >= 0; y-- {
		if !smallmap.Skipped(w.At(x, y, z)) {
			return float32(y + 1)
		}
	}
	return 0
}

// toggle shows the border of a hexagon, or hides the border that is shown.
func (p *plot) toggle(w *world.World, g hexgrid.Grid, h hexgrid.Hex) {
	if p.shown {
		p.hide()
		return
	}
	p.show(w, g, h)
}

func (p *plot) hide() {
	p.shown = false
	p.lines, p.posts = p.lines[:0], p.posts[:0]
}

// show works the border out from the ground as it is now. Call it again
// after the ground under the border has changed.
func (p *plot) show(w *world.World, g hexgrid.Grid, h hexgrid.Hex) {
	p.hide()
	p.shown = true
	p.middle[0], p.middle[1] = g.Centre(h)
	corners := g.Corners(h)
	for i, a := range corners {
		b := corners[(i+1)%6]
		length := math.Hypot(b[0]-a[0], b[1]-a[1])
		steps := int(length) + 1
		var last rl.Vector3
		for s := 0; s <= steps; s++ {
			t := float64(s) / float64(steps)
			x, z := a[0]+(b[0]-a[0])*t, a[1]+(b[1]-a[1])*t
			// The ground just inside the border, a block in, whatever the
			// hexagon's size: outside it may be land that is not there.
			d := math.Max(1, math.Hypot(p.middle[0]-x, p.middle[1]-z))
			ix, iz := x+(p.middle[0]-x)/d, z+(p.middle[1]-z)/d
			at := rl.NewVector3(float32(x), groundAt(w, int(math.Floor(ix)), int(math.Floor(iz))), float32(z))
			if s > 0 {
				p.lines = append(p.lines, last, at)
			}
			if s%8 == 0 {
				p.posts = append(p.posts, at)
			}
			last = at
		}
	}
}

// draw renders the border. It must be called inside the 3D view.
func (p *plot) draw() {
	if !p.shown {
		return
	}
	glow, pale := rl.NewColor(255, 190, 70, 255), rl.NewColor(255, 236, 170, 255)
	for i := 0; i+1 < len(p.lines); i += 2 {
		a, b := p.lines[i], p.lines[i+1]
		// Three lines at different heights read as a low fence of light.
		for _, lift := range [3]float32{0.15, 1.5, 3} {
			rl.DrawLine3D(rl.NewVector3(a.X, a.Y+lift, a.Z), rl.NewVector3(b.X, b.Y+lift, b.Z), glow)
		}
	}
	for _, at := range p.posts {
		rl.DrawCubeV(rl.NewVector3(at.X, at.Y+2, at.Z), rl.NewVector3(0.3, 4, 0.3), pale)
	}
}

// whose says whose land a place is, for the overlay. me is the player's
// number.
func whose(l worldgen.Land, me int, x, z float64) string {
	h := l.Grid().At(x, z)
	switch l.Kind(h) {
	case worldgen.Heart:
		if l.Layout == hexgrid.Home {
			return "the Home Hex"
		}
		return "the heart"
	case worldgen.Plot:
		if l.Owner(h) == me {
			return "your own land"
		}
		return "the land of player " + strconv.Itoa(l.Owner(h))
	case worldgen.Bog:
		return "the Bubbling Bog"
	case worldgen.Meadow:
		return "the Mossy Meadowlands"
	case worldgen.Crags:
		return "the Goblin Crags"
	case worldgen.Amberwood:
		return "the Whispering Amberwood"
	case worldgen.Mountain:
		return "Dragon's Mountain Keep"
	case worldgen.Wild:
		return "the wild"
	case worldgen.Fog:
		return "fogged land"
	}
	return "no land"
}
