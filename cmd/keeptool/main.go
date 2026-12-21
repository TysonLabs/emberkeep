// Command keeptool works on the Keep's plan, data/keep/keep.json, without
// the game (docs/keep.md).
//
//	keeptool plan [-file keep.json] -out keep.png
//
// reads the plan with the game's reader and checks it, then draws it from
// above and from the south, one pixel a block, as the game stamps it on
// land at block 192. The plan is on the left: brighter is higher, the gold
// line is the edge of the heart as the game's land has it today
// (worldgen), and the Keep is drawn whole even where the heart does not
// reach yet. The elevation is on the right: the
// brown line is the land, the red mark in the gate is a keeper (3 blocks).
// Ticks on the edges are every 50 blocks (25 m).
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// ground is the land's height the pictures assume: the lowest the land
// at the Heart's middle can be, where the Crag's cliff is highest.
const ground = keep.LowestGround

const usage = `usage:
  keeptool plan [-file keep.json] -out keep.png
  keeptool export -save world.emberkeep -keeper NAME -out data/keep/pieces/NAME.bp`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "plan":
		fs := flag.NewFlagSet("plan", flag.ExitOnError)
		file := fs.String("file", "", "the plan to read; the game's own (data/keep/keep.json) if not given")
		out := fs.String("out", "", "the picture to write, a .png")
		fs.Parse(os.Args[2:])
		if *out == "" || fs.NArg() > 0 {
			fmt.Fprintln(os.Stderr, usage)
			os.Exit(2)
		}
		err = run(*file, *out, os.Stdout)
	case "export":
		fs := flag.NewFlagSet("export", flag.ExitOnError)
		save := fs.String("save", "", "the saved world (world.emberkeep) whose keeper built the piece in their workshop")
		keeper := fs.String("keeper", "", "the name of the keeper whose workshop room holds the piece")
		out := fs.String("out", "", "the piece to write, a .bp in data/keep/pieces")
		fs.Parse(os.Args[2:])
		if *save == "" || *keeper == "" || *out == "" || fs.NArg() > 0 {
			fmt.Fprintln(os.Stderr, usage)
			os.Exit(2)
		}
		err = export(*save, *keeper, *out, os.Stdout)
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "keeptool:", err)
		os.Exit(1)
	}
}

// export writes the room of a keeper's workshop in a saved world as a
// piece of the Keep (docs/keep.md, "How it is built"): the room's chunk as
// a blueprint, in chunk form 3, which the plan's pieces name.
func export(save, keeper, out string, report io.Writer) error {
	s, err := server.LoadFile(save, 0)
	if err != nil {
		return err
	}
	return exportFrom(s, keeper, out, report)
}

func exportFrom(s *server.Server, keeper, out string, report io.Writer) error {
	n := s.KeeperNumber(keeper)
	if n == 0 {
		return fmt.Errorf("no keeper is called %q in this world", keeper)
	}
	w := s.Workshop(n)
	var b []byte
	if w != nil {
		b = build.TakeBlueprint(w, workshop.Chunk)
	}
	if b == nil {
		return fmt.Errorf("%s's workshop room is empty", keeper)
	}
	shape, err := build.ReadBlueprint(b)
	if err != nil {
		return err
	}
	if err := keep.ValidatePiece(shape); err != nil {
		return err
	}
	if err := os.WriteFile(out, b, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(report, "wrote %s: %d blocks in a box %d wide (x), %d high and %d deep (z)\n", out, shape.Blocks,
		shape.Hi[0]-shape.Lo[0], shape.Hi[1]-shape.Lo[1], shape.Hi[2]-shape.Lo[2])
	return nil
}

func run(file, out string, report io.Writer) error {
	var (
		p   *keep.Plan
		err error
	)
	if file == "" {
		p, err = keep.Shipped()
	} else {
		var b []byte
		if b, err = os.ReadFile(file); err == nil {
			p, err = keep.Read(file, b)
		}
	}
	if err != nil {
		return err
	}
	img := draw(p)
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	base := p.Base()
	fmt.Fprintf(report, "Rev %s\n", p.Rev())
	fmt.Fprintf(report, "on the lowest land, at %d: the Crag's top at %d (a cliff of %g m), the highest block at %d (%g m over the land); block %d is the Heartfire's\n",
		ground, base, float64(base-ground)/world.BlocksPerMetre, base+p.Top()-1, float64(base+p.Top()-ground)/world.BlocksPerMetre, keep.Heartfire)
	if n := keepOutside(p); n > 0 {
		fmt.Fprintf(report, "%d columns of its stone are outside the Heart: the game stamps only the part in the Heart\n", n)
	}
	fmt.Fprintf(report, "wrote %s (%dx%d)\n", out, img.Bounds().Dx(), img.Bounds().Dy())
	return nil
}

var (
	background = color.RGBA{0x15, 0x11, 0x0f, 0xff}
	gold       = color.RGBA{0xd8, 0xa8, 0x3c, 0xff}
	land       = color.RGBA{0x6b, 0x4f, 0x34, 0xff}
	keeper     = color.RGBA{0xe0, 0x30, 0x30, 0xff}
	tick       = color.RGBA{0x9a, 0x90, 0x84, 0xff}
)

// draw stamps the plan into an empty world and draws it.
func draw(p *keep.Plan) *image.RGBA {
	const mid = world.WorldSizeX / 2
	w := new(world.World)
	p.Stamp(w, keep.Site{X: mid, Z: mid, Floor: ground - 8})
	base := p.Base()
	r := p.Reach() + 8
	layout := worldgen.New(0, worldgen.MaxPlayers)
	inHeart := func(x, z int) bool { return layout.KindAt(mid+x, mid+z) == worldgen.Heart }
	side := 2 * r
	tall := base + p.Top() - (ground - 20) + 20
	gap := 20
	img := image.NewRGBA(image.Rect(0, 0, 2*side+gap, max(side, tall)))
	for i := range img.Pix {
		img.Pix[i] = background.R
		if i%4 == 1 {
			img.Pix[i] = background.G
		} else if i%4 == 2 {
			img.Pix[i] = background.B
		} else if i%4 == 3 {
			img.Pix[i] = 0xff
		}
	}
	shade := func(y int) color.RGBA {
		// From the land (dark) to the top (pale).
		t := float64(y-ground) / float64(base+p.Top()-ground)
		t = min(1, max(0, t))
		v := uint8(70 + 175*t)
		return color.RGBA{v, uint8(float64(v) * 0.96), uint8(float64(v) * 0.9), 0xff}
	}
	// The plan, from above: north up.
	for z := -r; z < r; z++ {
		for x := -r; x < r; x++ {
			px, py := x+r, z+r
			if inHeart(x, z) != inHeart(x+1, z) || inHeart(x, z) != inHeart(x, z+1) {
				img.Set(px, py, gold)
			}
			for y := world.WorldSizeY - 1; y >= ground-8; y-- {
				if w.At(mid+x, y, mid+z) != world.Air {
					img.Set(px, py, shade(y))
					break
				}
			}
		}
	}
	// The elevation from the south: the nearest block to the south wins,
	// nearer is brighter.
	ox := side + gap
	top := ground - 20 // the lowest y drawn
	at := func(y int) int { return img.Bounds().Dy() - 1 - (y - top) }
	for x := -r; x < r; x++ {
		img.Set(ox+x+r, at(ground-1), land)
		for y := top; y < world.WorldSizeY; y++ {
			py := at(y)
			if py < 0 {
				break
			}
			for z := r - 1; z >= -r; z-- {
				if w.At(mid+x, y, mid+z) != world.Air {
					d := float64(z+r) / float64(side) // 1 nearest
					v := uint8(60 + 170*d)
					img.Set(ox+x+r, py, color.RGBA{v, uint8(float64(v) * 0.96), uint8(float64(v) * 0.9), 0xff})
					break
				}
			}
		}
	}
	// A keeper in the gate's middle, 3 blocks tall.
	for y := base; y < base+3; y++ {
		img.Set(ox+r, at(y), keeper)
		img.Set(ox+r-1, at(y), keeper)
	}
	// Ticks every 50 blocks: along the plan's top and left, and the
	// elevation's bottom and left.
	for k := -r / 50 * 50; k < r; k += 50 {
		for d := 0; d < 6; d++ {
			img.Set(k+r, d, tick)
			img.Set(d, k+r, tick)
			img.Set(ox+k+r, img.Bounds().Dy()-1-d, tick)
		}
	}
	for y := ground; y < world.WorldSizeY; y += 50 {
		for d := 0; d < 6; d++ {
			img.Set(ox+d, at(y), tick)
		}
	}
	return img
}

// keepOutside counts the plan's columns of stone outside the Heart of the
// game's land.
func keepOutside(p *keep.Plan) int {
	const mid = world.WorldSizeX / 2
	land := worldgen.New(0, worldgen.MaxPlayers)
	return p.Outside(func(x, z int) bool { return land.KindAt(mid+x, mid+z) == worldgen.Heart })
}
