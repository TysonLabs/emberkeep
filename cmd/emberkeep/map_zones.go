package main

import (
	"cmp"
	"image/color"
	"math"
	"os"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/homekeep"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/mountain"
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

// mapZones gives the zones of a land: the game's, with each that
// has land where this world has it, or nowhere in a world made before there
// was one.
func mapZones(l worldgen.Land) *zones.Set {
	if pictureZones != nil {
		return pictureZones
	}
	return zones.Built().With(bog.ZoneID, l.BogHexes()).With(meadow.ZoneID, l.MeadowHexes()).
		With(crags.ZoneID, l.CragsHexes()).With(amberwood.ZoneID, l.AmberwoodHexes()).
		With(mountain.ZoneID, l.MountainHexes())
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
	at         [][2]float32 // where their middle may be, in design units, the best first
	w          float32
	text, more string // more is a smaller line under them, or ""
	ink        color.RGBA
	zone       bool // a zone's name
	yields     bool // it gives way to a zone's (fitLand)
}

const mapLabelH = float32(ui.Body) + 4

func (l mapLabel) rect(at [2]float32) ui.Rect {
	h := mapLabelH
	if l.more != "" {
		h += float32(ui.Small) + 2
	}
	return ui.Rect{X: at[0] - l.w/2 - 4, Y: at[1] - h/2, W: l.w + 8, H: h}
}

// fitLabels gives the labels there is room for, the first ones first, each
// with the one place it has: whole, in the picture, and over no mark and no
// other label.
func fitLabels(want []mapLabel, taken []ui.Rect, pic ui.Rect) (out []mapLabel) {
	for _, l := range want {
		for _, at := range l.at {
			r := l.rect(at)
			if r.X < pic.X || r.Y < pic.Y || r.X+r.W > pic.X+pic.W || r.Y+r.H > pic.Y+pic.H ||
				slices.ContainsFunc(taken, func(t ui.Rect) bool { return overlaps(r, t) }) {
				continue
			}
			l.at = [][2]float32{at}
			out, taken = append(out, l), append(taken, r)
			break
		}
	}
	return out
}

// fitLand is fitLabels for the land's words: where a zone would have no name
// because of a label that yields, that label comes after the zones.
func fitLand(want []mapLabel, taken []ui.Rect, pic ui.Rect) []mapLabel {
	named := func(ls []mapLabel) (n int) {
		for _, l := range ls {
			if l.zone {
				n++
			}
		}
		return n
	}
	out := fitLabels(want, taken, pic)
	if named(out) == named(want) {
		return out
	}
	var later, first []mapLabel
	last := 0 // how many of first are up to the last zone
	for _, l := range want {
		if l.yields {
			later = append(later, l)
			continue
		}
		if first = append(first, l); l.zone {
			last = len(first)
		}
	}
	if after := fitLabels(slices.Insert(first, last, later...), taken, pic); named(after) > named(out) {
		return after
	}
	return out
}

func overlaps(a, b ui.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// landLabels gives the words of the land itself, the most needed first: the
// keeper's own land, the Home Keep, the zones, the Keep, whose each other plot
// is, and the wild.
func (g *game) landLabels(level mapLevel) (out []landLabel) {
	grid, home := g.land.Grid(), !g.land.HasKeep()
	// Hexagons with a name lie one under the other in a Home land: a name under
	// or over its own would be on somebody else's.
	fits := func(l landLabel) landLabel {
		if home {
			taken := func(dz float64) bool {
				return g.land.Kind(grid.At(l.at[0][0], l.at[0][1]+dz*grid.Side)) != worldgen.Wild
			}
			l.notUnder, l.notOver = taken(math.Sqrt(3)-mapAside), taken(-math.Sqrt(3)-mapAside)
			h := grid.At(l.at[0][0], l.at[0][1])
			l.noLeft = g.land.Owner(hexgrid.Hex{Q: h.Q - 1, R: h.R + 1}) != 0 || g.land.Owner(hexgrid.Hex{Q: h.Q - 1, R: h.R}) != 0
			l.noRight = g.land.Owner(hexgrid.Hex{Q: h.Q + 1, R: h.R - 1}) != 0 || g.land.Owner(hexgrid.Hex{Q: h.Q + 1, R: h.R}) != 0
		}
		return l
	}
	if home { // its marks leave it few places, so it comes before the zones
		x, z := grid.Centre(hexgrid.Hex{})
		out = append(out, fits(landLabel{at: [][2]float64{{x, z + grid.Side*mapAside}}, text: "The Home Keep", more: homeKeepStage(g.land.KeepStage), ink: ui.Gold, plot: true, beside: true, yields: true}))
	}
	for _, z := range mapZones(g.land).All() {
		if !z.Placed() {
			continue
		}
		// Its words are on one of its hexagons: the nearest to its middle
		// that has room for them.
		var mx, mz float64
		var at [][2]float64
		for _, h := range z.Hexes {
			x, y := grid.Centre(h)
			at = append(at, [2]float64{x, y})
			mx, mz = mx+x/float64(len(z.Hexes)), mz+y/float64(len(z.Hexes))
		}
		slices.SortStableFunc(at, func(a, b [2]float64) int {
			return cmp.Compare(math.Hypot(a[0]-mx, a[1]-mz), math.Hypot(b[0]-mx, b[1]-mz))
		})
		// Else lower or higher in one of them.
		for _, c := range slices.Clone(at) {
			at = append(at, [2]float64{c[0], c[1] + grid.Side*mapAside}, [2]float64{c[0], c[1] - grid.Side*mapAside})
		}
		out = append(out, landLabel{at: at, text: z.Name, more: z.Band(), ink: ui.Cream, zone: true})
	}
	if x, z, _, whole, ok := g.land.KeepFar(); ok && level != mapLocal {
		// North of its walls, where nothing of it is.
		out = append(out, landLabel{at: [][2]float64{{x, z - float64(whole)}}, text: "The Keep", ink: ui.Gold})
	}
	for _, h := range g.land.Hexes() {
		n := g.land.Owner(h)
		if n == 0 {
			continue
		}
		x, z := grid.Centre(h)
		l := landLabel{at: [][2]float64{{x, z + grid.Side*mapAside}}, text: g.plotName(n), ink: ui.Text, plot: true}
		if n == me {
			l.ink, l.beside = ui.Gold, home
			out = slices.Insert(out, 0, fits(l))
			continue
		}
		out = append(out, fits(l))
	}
	// The wild is one word, where there is room for it.
	wild := landLabel{text: "The wild", ink: ui.TextDim}
	for _, h := range g.land.Hexes() {
		if g.land.Kind(h) == worldgen.Wild {
			x, z := grid.Centre(h)
			wild.at = append(wild.at, [2]float64{x, z})
		}
	}
	if len(wild.at) > 0 {
		out = append(out, wild)
	}
	return out
}

// homeKeepStage is the name of a stage of the Home Keep, which says how far it
// is rebuilt.
func homeKeepStage(stage uint8) string {
	return homekeep.Built().Stages[min(stage, worldgen.MaxKeepStage)].Name
}

// landLabel is words at a place of the land, in blocks.
type landLabel struct {
	at         [][2]float64 // where its middle may be, the best first
	text, more string
	ink        color.RGBA
	plot       bool // it keeps inside its hexagon, or goes right under or over it

	notUnder, notOver bool // a plot's that may not go there
	beside            bool // a plot's that may go beside it too, when all else is taken
	noLeft, noRight   bool // a keeper owns land on that side
	zone, yields      bool // as a mapLabel's
}

// under gives the label's second line, wide wide: a land's that may go beside
// it says it only where both lines are inside, for out there a long one would
// be on the next land.
func (l landLabel) under(side float64, wide float32, v *mapView) string {
	if l.beside && wide+8 > float32(side*1.5*v.per) {
		return ""
	}
	return l.more
}

// places gives where the middle of a label w wide may be, from the middle of
// the picture in design units. side is a hexagon's.
func (l landLabel) places(side float64, w float32, v *mapView) (out [][2]float32) {
	for _, p := range l.at {
		x, y := v.at(p[0], p[1])
		inside := w+8 <= float32(side*1.5*v.per)
		if !l.plot || inside {
			out = append(out, [2]float32{float32(x), float32(y)})
		}
		if l.plot && inside { // as far over its middle
			_, up := v.at(p[0], p[1]-side*2*mapAside)
			out = append(out, [2]float32{float32(x), float32(up)})
		}
		if l.plot {
			h := (mapLabel{more: l.more}).rect([2]float32{}).H
			_, under := v.at(p[0], p[1]+side*(0.87-mapAside))
			_, over := v.at(p[0], p[1]-side*(0.87+mapAside))
			if !l.notUnder {
				out = append(out, [2]float32{float32(x), float32(under) + h/2 + 2})
			}
			if !l.notOver {
				out = append(out, [2]float32{float32(x), float32(over) - h/2 - 2})
			}
		}
		if l.beside {
			_, mid := v.at(p[0], p[1]-side*mapAside)
			off := float32(side*v.per) + w/2 + 6
			if !l.noRight {
				out = append(out, [2]float32{float32(x) + off, float32(mid)})
			}
			if !l.noLeft {
				out = append(out, [2]float32{float32(x) - off, float32(mid)})
			}
		}
	}
	return out
}

// mapAside is how far under or over a hexagon's middle its words may be, in
// sides of it.
const mapAside = 0.45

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
	set := mapZones(g.land)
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
			case g.land.Layout.InHeart(h) && !g.land.Layout.InHeart(n):
				side(h, n, 2, fadedBy(ui.Gold, 0.8))
			case own != 0 && own != me:
				side(h, n, 1.5, fadedBy(ui.Cream, 0.6))
			}
		}
	}
	for _, n := range g.land.Layout.Place(me).Neighbours() {
		if g.land.Owner(g.land.Layout.Place(me)) == me {
			side(g.land.Layout.Place(me), n, 2.5, ui.Gold)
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
