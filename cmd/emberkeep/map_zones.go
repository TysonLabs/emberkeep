package main

import (
	"image/color"
	"math"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// The land's hexagons and its leveling zones on the Map (#546, #549). The
// zones are the game's own data (internal/zones); one with no hexagons yet is
// not drawn.

// pictureZones is the -map-zones flag: a picture's zones, read from a data
// folder in place of the game's. Play never has it.
var pictureZones *zones.Set

// readPictureZones takes the -map-zones flag.
func readPictureZones(dir string) error {
	set, errs := zones.Load(os.DirFS(dir))
	if len(errs) > 0 {
		return errs[0]
	}
	pictureZones = set
	return nil
}

func mapZones() *zones.Set {
	if pictureZones != nil {
		return pictureZones
	}
	return zones.Built()
}

// mapEdge gives the two ends of the side between a hexagon and a neighbour,
// in blocks: the corners nearest to the middle between them.
func mapEdge(g hexgrid.Grid, in, out hexgrid.Hex) (a, b [2]float64) {
	ax, az := g.Centre(in)
	bx, bz := g.Centre(out)
	mx, mz := (ax+bx)/2, (az+bz)/2
	da, db := math.Inf(1), math.Inf(1)
	for _, c := range g.Corners(in) {
		switch d := math.Hypot(c[0]-mx, c[1]-mz); {
		case d < da:
			a, b, da, db = c, a, d, da
		case d < db:
			b, db = c, d
		}
	}
	return a, b
}

// mapLabel is words on the Map, under the marks.
type mapLabel struct {
	x, y       float32 // their middle, in design units
	w          float32
	text, more string // more is a smaller line under them, or ""
	ink        color.RGBA
	wide       float32 // the room they may take, 0 for any
}

const mapLabelH = float32(ui.Body) + 4

func (l mapLabel) rect() ui.Rect {
	h := mapLabelH
	if l.more != "" {
		h += float32(ui.Small) + 2
	}
	return ui.Rect{X: l.x - l.w/2 - 4, Y: l.y - h/2, W: l.w + 8, H: h}
}

// fitLabels gives the labels there is room for, the first ones first: whole,
// in the picture, in their own room, and over no mark and no other label.
func fitLabels(want []mapLabel, taken []ui.Rect, pic ui.Rect) (out []mapLabel) {
	for _, l := range want {
		r := l.rect()
		if l.wide > 0 && r.W > l.wide || r.X < pic.X || r.Y < pic.Y || r.X+r.W > pic.X+pic.W || r.Y+r.H > pic.Y+pic.H {
			continue
		}
		free := true
		for _, t := range taken {
			free = free && !overlaps(r, t)
		}
		if free {
			out, taken = append(out, l), append(taken, r)
		}
	}
	return out
}

func overlaps(a, b ui.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// landLabels gives the words of the land itself, the most needed first: the
// zones, the Keep, and whose each plot is.
func (g *game) landLabels(level mapLevel) (out []landLabel) {
	grid := g.land.Grid()
	for _, z := range mapZones().All() {
		if !z.Placed() {
			continue
		}
		// The hexagon nearest to the zone's middle holds its words, so they
		// are on the zone whatever its shape.
		var mx, mz float64
		for _, h := range z.Hexes {
			x, y := grid.Centre(h)
			mx, mz = mx+x/float64(len(z.Hexes)), mz+y/float64(len(z.Hexes))
		}
		best, bx, bz := math.Inf(1), 0.0, 0.0
		for _, h := range z.Hexes {
			x, y := grid.Centre(h)
			if d := math.Hypot(x-mx, y-mz); d < best {
				best, bx, bz = d, x, y
			}
		}
		out = append(out, landLabel{x: bx, z: bz, text: z.Name, more: z.Band(), ink: ui.Cream})
	}
	if x, z, _, _, ok := g.land.KeepFar(); ok && level != mapLocal {
		out = append(out, landLabel{x: x, z: z, text: "The Keep", ink: ui.Gold})
	}
	for _, h := range g.land.Hexes() {
		n := g.land.Owner(h)
		if n == 0 {
			continue
		}
		x, z := grid.Centre(h)
		l := landLabel{x: x, z: z + grid.Side*0.45, text: g.plotName(n), ink: ui.Text, plot: true}
		if n == me {
			l.ink = ui.Gold
		}
		out = append(out, l)
	}
	return out
}

// landLabel is words at a place of the land, in blocks.
type landLabel struct {
	x, z       float64
	text, more string
	ink        color.RGBA
	plot       bool // it keeps inside its hexagon
}

// plotName says whose a plot is, by its keeper's number.
func (g *game) plotName(n int) string {
	if n == me {
		return "Your land"
	}
	if o := g.others[n]; o != nil && o.name != "" {
		return o.name + "'s land"
	}
	return "A friend's land"
}

// drawMapLand draws the hexagons' borders and the zones. at gives a place's
// point on the screen, in pixels.
func (s *scene) drawMapLand(g *game, level mapLevel, at func(x, z float64) rl.Vector2) {
	grid, sc := g.land.Grid(), s.hud.Scale()
	side := func(a, b hexgrid.Hex, wide float32, c color.RGBA) {
		p, q := mapEdge(grid, a, b)
		rl.DrawLineEx(at(p[0], p[1]), at(q[0], q[1]), wide*sc, c)
	}
	set := mapZones()
	for _, z := range set.All() {
		tint := z.Tint
		tint.A = 0x48
		for _, h := range z.Hexes {
			c := grid.Corners(h)
			for i := 1; i < 5; i++ {
				fillTri(at(c[0][0], c[0][1]), at(c[i][0], c[i][1]), at(c[i+1][0], c[i+1][1]), tint)
			}
		}
	}
	faint := fadedBy(ui.Cream, 0.16)
	if level != mapWorld {
		faint = fadedBy(ui.Cream, 0.26)
	}
	hexes := g.land.Hexes()
	for _, h := range hexes {
		for _, n := range h.Neighbours() {
			if g.land.Kind(n) == worldgen.Beyond || h.Q < n.Q || h.Q == n.Q && h.R < n.R {
				side(h, n, 1, faint)
			}
		}
	}
	for _, h := range hexes {
		own := g.land.Owner(h)
		for _, n := range h.Neighbours() {
			switch {
			case h.InHeart() && !n.InHeart():
				side(h, n, 2, fadedBy(ui.Gold, 0.8))
			case own != 0 && own != me:
				side(h, n, 1.5, fadedBy(ui.Cream, 0.6))
			}
		}
	}
	for _, n := range hexgrid.Place(me).Neighbours() {
		if g.land.Owner(hexgrid.Place(me)) == me {
			side(hexgrid.Place(me), n, 2.5, ui.Gold)
		}
	}
	for _, z := range set.All() {
		for _, e := range set.Borders(z) {
			tint := z.Tint
			tint.A = 0xFF
			side(e[0], e[1], 5, ui.Ground)
			side(e[0], e[1], 2.5, tint)
		}
	}
}

// fillTri fills a triangle whichever way round it is given.
func fillTri(a, b, c rl.Vector2, ink color.RGBA) {
	if (b.X-a.X)*(c.Y-a.Y)-(b.Y-a.Y)*(c.X-a.X) > 0 {
		b, c = c, b
	}
	rl.DrawTriangle(a, b, c, ink)
}
