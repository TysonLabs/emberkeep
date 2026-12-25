// Package worldmap draws a picture of a world's land from above, from its
// seed alone: the hills, the water, the roads, the trees and the hearths,
// with the fogged land in mist. The launcher shows it on a world's card.
//
// It draws the land as it was generated. What players built is not in it.
// The same land always gives the same picture on the same machine.
package worldmap

import (
	"image"
	"image/color"
	"math"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Version is the version of the way a picture is drawn. A change to the
// picture changes it, so that pictures kept from before are drawn again.
const Version = 2

// Width and Height are the size of a picture, in pixels.
const (
	Width  = 480
	Height = 270
)

// blocksPerPixel is how much land one pixel of an Old land shows: the picture is 1800
// blocks (900 m) across, the whole width of the world, and about 1010
// blocks high, the Heart and most of the ring of plots round it (#368).
const blocksPerPixel = 3.75

// view is the land a picture shows: the place in its middle, and how many
// blocks one pixel is.
type view struct{ x, z, per float64 }

// homeRim is the least land or mist a picture of the Home layout has beyond
// the land's furthest corners, in blocks.
const homeRim = 24

// viewOf gives the view of a land. The Old layout's is the middle of the
// world at blocksPerPixel. The Home layout is higher than that shows, and has
// Dragon's Mountain Keep far to the north (#549): its view holds the whole of
// every hexagon that is not fogged.
func viewOf(l worldgen.Land) view {
	if l.Layout == hexgrid.Old {
		return view{float64(world.WorldSizeX) / 2, float64(world.WorldSizeZ) / 2, blocksPerPixel}
	}
	g := l.Grid()
	x0, z0, x1, z1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, h := range l.Hexes() {
		if l.Kind(h) == worldgen.Fog {
			continue
		}
		for _, c := range g.Corners(h) {
			x0, z0, x1, z1 = min(x0, c[0]), min(z0, c[1]), max(x1, c[0]), max(z1, c[1])
		}
	}
	return view{(x0 + x1) / 2, (z0 + z1) / 2, max((x1-x0+2*homeRim)/Width, (z1-z0+2*homeRim)/Height)}
}

type rgb struct{ r, g, b float64 }

func (c rgb) scale(s float64) rgb { return rgb{c.r * s, c.g * s, c.b * s} }

func mix(a, b rgb, t float64) rgb {
	t = math.Min(1, math.Max(0, t))
	return rgb{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

// The colours of the land, near the colours of the game's blocks.
var (
	grassLow   = rgb{0.27, 0.44, 0.17}
	grassHigh  = rgb{0.45, 0.50, 0.25}
	sandColour = rgb{0.80, 0.72, 0.50}
	stoneColor = rgb{0.52, 0.51, 0.52}
	dirtColour = rgb{0.52, 0.38, 0.24}
	planks     = rgb{0.62, 0.45, 0.26}
	flags      = rgb{0.50, 0.48, 0.48}
	peat       = rgb{0.22, 0.17, 0.14} // the Bubbling Bog's (#567)
	moss       = rgb{0.29, 0.36, 0.17}
	slate      = rgb{0.25, 0.30, 0.28}
	slime      = rgb{0.52, 0.86, 0.16}
	emerald    = rgb{0.16, 0.52, 0.27} // the Mossy Meadowlands' (#570)
	boardwalk  = rgb{0.58, 0.52, 0.42}
	shallow    = rgb{0.24, 0.52, 0.64}
	deep       = rgb{0.07, 0.22, 0.38}
	leaves     = rgb{0.13, 0.36, 0.11}
	mistColour = rgb{0.42, 0.45, 0.54}
	ember      = rgb{1.00, 0.62, 0.22}
	terracotta = rgb{0.62, 0.43, 0.35}
	quarry     = rgb{0.33, 0.37, 0.45}
	basalt     = rgb{0.27, 0.26, 0.30}
	ash        = rgb{0.42, 0.39, 0.40}
	paving     = rgb{0.50, 0.50, 0.55}
	vent       = rgb{0.88, 0.71, 0.30}
	crystal    = rgb{0.36, 0.80, 0.88}
	fallen     = rgb{0.68, 0.55, 0.24}
	woodMoss   = rgb{0.40, 0.46, 0.22}
	oldStone   = rgb{0.56, 0.56, 0.50}
	dusk       = rgb{0.55, 0.40, 0.30} // a little of the launcher's evening over all
)

// The light comes from the upper left of the picture, low, as late in the
// day.
var light = func() [3]float64 {
	x, y, z := -0.55, 0.62, -0.55
	n := math.Sqrt(x*x + y*y + z*z)
	return [3]float64{x / n, y / n, z / n}
}()

// Draw draws the picture of a land.
func Draw(l worldgen.Land) *image.RGBA {
	g := l.Grid()
	see := viewOf(l)
	cx, cz := see.x, see.z
	at := func(px, py int) (x, z int) {
		return int(math.Floor(cx + (float64(px)-Width/2+0.5)*see.per)),
			int(math.Floor(cz + (float64(py)-Height/2+0.5)*see.per))
	}

	// What each pixel's column is.
	type cell struct {
		height int
		top    world.BlockID
		mist   float64
	}
	cells := make([]cell, Width*Height)
	var trees [][2]int
	for py := 0; py < Height; py++ {
		for px := 0; px < Width; px++ {
			x, z := at(px, py)
			h, top, tree := l.Top(g, x, z)
			cells[py*Width+px] = cell{h, top, l.Mist(float64(x)+0.5, float64(z)+0.5)}
			if tree {
				trees = append(trees, [2]int{px, py})
			}
		}
	}

	// The ground's height, softened, for its light and shade: whole
	// blocks would show as steps.
	soft := make([]float64, Width*Height)
	for py := 0; py < Height; py++ {
		for px := 0; px < Width; px++ {
			sum, n := 0.0, 0.0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					qx, qy := min(max(px+dx, 0), Width-1), min(max(py+dy, 0), Height-1)
					sum += float64(max(cells[qy*Width+qx].height, worldgen.WaterLevel))
					n++
				}
			}
			soft[py*Width+px] = sum / n
		}
	}
	heightAt := func(px, py int) float64 {
		return soft[min(max(py, 0), Height-1)*Width+min(max(px, 0), Width-1)]
	}
	shade := func(px, py int, lift float64) float64 {
		dx := (heightAt(px+1, py) - heightAt(px-1, py)) * lift / (2 * see.per)
		dz := (heightAt(px, py+1) - heightAt(px, py-1)) * lift / (2 * see.per)
		n := math.Sqrt(dx*dx + 1 + dz*dz)
		return (-dx*light[0] + light[1] - dz*light[2]) / n
	}
	flat := light[1]

	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	colours := make([]rgb, Width*Height)
	for py := 0; py < Height; py++ {
		for px := 0; px < Width; px++ {
			c := cells[py*Width+px]
			var col rgb
			under := c.height < worldgen.WaterLevel && c.top != world.Planks
			switch {
			case under:
				depth := float64(worldgen.WaterLevel - c.height)
				col = mix(shallow, deep, depth/9)
			case c.top == world.Sand:
				col = sandColour
			case c.top == world.Stone:
				col = stoneColor
			case c.top == world.Dirt:
				col = dirtColour
			case c.top == world.Planks:
				col = planks
			case c.top == world.Flagstone:
				col = flags
			case c.top == world.Peat:
				col = peat
			case c.top == world.PeatMoss:
				col = moss
			case c.top == world.SwampSlate:
				col = slate
			case c.top == world.BogPool:
				col = slime
			case c.top == world.Water:
				col = shallow
			case c.top == world.Clover:
				col = emerald
			case c.top == world.CragEarth, c.top == world.Terracotta, c.top == world.TerracottaPale, c.top == world.TerracottaDark:
				col = terracotta
			case c.top == world.CragScree, c.top == world.QuarrySlate, c.top == world.QuarrySlateDark:
				col = quarry
			case c.top == world.Basalt, c.top == world.BasaltPale:
				col = basalt
			case c.top == world.AshEarth:
				col = ash
			case c.top == world.CourtPaving, c.top == world.DragonScale, c.top == world.MountainBrick:
				col = paving
			case c.top == world.EmberVent, c.top == world.EmberCrack:
				col = vent
			case c.top == world.CrystalVein:
				col = crystal
			case c.top == world.AmberLitter, c.top == world.AmberEarth:
				col = fallen
			case c.top == world.AmberMoss:
				col = woodMoss
			case c.top == world.BridgeStone, c.top == world.ShrineStone:
				col = oldStone
			case c.top == world.BogPlanks:
				col = boardwalk
			default:
				col = mix(grassLow, grassHigh, float64(c.height-worldgen.WaterLevel-4)/36)
			}
			if !under {
				col = col.scale(0.5 + 0.62*shade(px, py, 1.6)/flat)
			}
			colours[py*Width+px] = col
		}
	}

	// Trees: a crown with its shadow to the lower right.
	const crown = 1.4 // pixels
	for _, t := range trees {
		paintDisc(colours, float64(t[0])+0.8, float64(t[1])+0.8, crown, func(c rgb, _, _ float64) rgb { return c.scale(0.62) })
	}
	for _, t := range trees {
		paintDisc(colours, float64(t[0]), float64(t[1]), crown, func(_ rgb, dx, dy float64) rgb {
			// Lighter towards the light.
			return leaves.scale(1 + 0.35*(-dx-dy)/(2*crown))
		})
	}

	// The hearths: a warm glow at the middle of the Heart and of each
	// player's hexagon.
	for _, p := range l.Hearths() {
		hx := (p[0]-cx)/see.per + Width/2
		hy := (p[1]-cz)/see.per + Height/2
		const glow = 9 // pixels
		paintDisc(colours, hx, hy, glow, func(c rgb, dx, dy float64) rgb {
			d := math.Hypot(dx, dy) / glow
			return mix(c, ember, 0.9*(1-d)*(1-d))
		})
		paintDisc(colours, hx, hy, 1.6, func(rgb, float64, float64) rgb { return rgb{1, 0.88, 0.6} })
	}

	// Mist over fogged land, and a darker edge round the picture.
	for py := 0; py < Height; py++ {
		for px := 0; px < Width; px++ {
			col := mix(colours[py*Width+px], mistColour, cells[py*Width+px].mist*0.85)
			col = mix(col, dusk, 0.12)
			ex, ey := (float64(px)+0.5)/Width-0.5, (float64(py)+0.5)/Height-0.5
			col = col.scale(1 - 0.55*math.Pow(ex*ex*1.6+ey*ey*1.6, 1.4))
			img.SetRGBA(px, py, color.RGBA{channel(col.r), channel(col.g), channel(col.b), 255})
		}
	}
	return img
}

// paintDisc changes the pixels within r of (x, y) by paint, which is given
// the colour there and the pixel's place from the middle.
func paintDisc(colours []rgb, x, y, r float64, paint func(c rgb, dx, dy float64) rgb) {
	for py := int(math.Floor(y - r)); py <= int(math.Ceil(y+r)); py++ {
		for px := int(math.Floor(x - r)); px <= int(math.Ceil(x+r)); px++ {
			if px < 0 || py < 0 || px >= Width || py >= Height {
				continue
			}
			dx, dy := float64(px)+0.5-x, float64(py)+0.5-y
			if dx*dx+dy*dy <= r*r {
				colours[py*Width+px] = paint(colours[py*Width+px], dx, dy)
			}
		}
	}
}

func channel(v float64) uint8 {
	return uint8(math.Min(1, math.Max(0, v))*255 + 0.5)
}
