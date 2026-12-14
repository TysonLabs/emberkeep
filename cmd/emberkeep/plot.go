package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A preview of a player's hexagon of land: its border, drawn on the ground of
// today's valley, to judge the size on foot. The H key steps through sizes.
// Nothing is owned yet, and the border stops nobody.

// plotSizes are the sizes the preview steps through, in acres. The first is
// the size the game uses.
var plotSizes = [...]float64{hexgrid.PlotAcres, 2, 10}

// plot is the border of one hexagon, as line segments that follow the ground.
type plot struct {
	grid   hexgrid.Grid
	choice int          // which of plotSizes, or -1 for none
	lines  []rl.Vector3 // pairs of points
	posts  []rl.Vector3 // the foot of each post
}

func newPlot() *plot { return &plot{choice: -1} }

// groundAt returns the height of the top of the ground or water in a column:
// the highest block that is not air, leaves or a trunk.
func groundAt(w *world.World, x, z int) float32 {
	for y := world.WorldSizeY - 1; y >= 0; y-- {
		switch w.At(x, y, z) {
		case world.Air, world.Leaves, world.Log:
		default:
			return float32(y + 1)
		}
	}
	return 0
}

// next steps to the next size, and after the last to none.
func (p *plot) next(w *world.World) {
	p.choice++
	p.lines, p.posts = p.lines[:0], p.posts[:0]
	if p.choice >= len(plotSizes) {
		p.choice = -1
		return
	}
	grid, ok := hexgrid.ForAcres(plotSizes[p.choice], world.WorldSizeX/2, world.WorldSizeZ/2)
	if !ok {
		p.choice = -1
		return
	}
	p.grid = grid
	corners := grid.Corners(hexgrid.Hex{})
	for i, a := range corners {
		b := corners[(i+1)%6]
		length := math.Hypot(b[0]-a[0], b[1]-a[1])
		steps := int(length) + 1
		var last rl.Vector3
		for s := 0; s <= steps; s++ {
			t := float64(s) / float64(steps)
			x, z := a[0]+(b[0]-a[0])*t, a[1]+(b[1]-a[1])*t
			at := rl.NewVector3(float32(x), groundAt(w, int(math.Floor(x)), int(math.Floor(z))), float32(z))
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
	if p.choice < 0 {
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
	cx, cz := p.grid.Centre(hexgrid.Hex{})
	// A tall marker at the middle, where the roads will meet.
	rl.DrawCubeV(rl.NewVector3(float32(cx), 64, float32(cz)), rl.NewVector3(0.5, 128, 0.5), pale)
}

// label describes the preview for the overlay. (x, z) is the player's place
// on the ground.
func (p *plot) label(x, z float64) string {
	if p.choice < 0 {
		return "H show a player's hexagon of land"
	}
	inside := "outside it"
	if p.grid.At(x, z) == (hexgrid.Hex{}) {
		inside = "inside it"
	}
	return fmt.Sprintf("H next size   a hexagon of %.0f acres, %.0f m from side to side: you are %s",
		plotSizes[p.choice], p.grid.Across()/world.BlocksPerMetre, inside)
}
