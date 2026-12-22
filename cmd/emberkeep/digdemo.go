package main

import (
	"cmp"
	"slices"
	"time"

	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The -dig flag (with -screenshot) checks flowing water (#388): before the
// game joins its own server, a trench is dug from the pond nearest the
// start into its bank, level with the pond for 4 blocks, then 3 deep for
// 4 more, and the picture waits digWait for the water to run in. Without
// -dig the same place shows the pond before the digging.
var (
	digDemo bool
	// secretsDemo opens every hidden door of the Keep and pulls every
	// lever before the picture (-secrets open, #444).
	secretsDemo bool
	springDemo  bool       // -spring: a spring on a pillar at the -face column
	digFrom     [2]float64 // -face, or the start
	digTo       [2]float64 // the start: the trench runs this way if it can
	dugAt       time.Time  // when the trench was dug
)

// digWait is how long the -dig picture waits for the water: enough for
// it to fill the trench and stop.
const digWait = 6 * time.Second

// digging reports whether a -dig or -spring picture is still waiting for
// the water.
func digging() bool { return (digDemo || springDemo) && time.Since(dugAt) < digWait }

// springOnPillar puts a spring for -spring: still water on a pillar of
// stone 2 blocks high on the ground at (x, z), in the server's world w
// before anyone joins (as digBesidePond). The water runs off the pillar
// every way, falls, and runs on over the ground, shallower each block:
// flowing water to look at.
func springOnPillar(w *world.World, l worldgen.Land, x, z int) {
	g := l.Ground(x, z)
	w.Set(x, g, z, world.Stone)
	w.Set(x, g+1, z, world.Stone)
	w.Set(x, g+2, z, world.Water)
	dugAt = time.Now()
	glog.Printf("-spring: a spring at (%d, %d, %d)", x, g+2, z)
}

// digBesidePond digs the -dig trench in the server's world w, from the pond
// nearest (x, z) on the land. It is called before anyone joins, so the
// server has not started using w; the server's water sees the blocks
// change and starts to run. It reports whether it found a pond.
func digBesidePond(w *world.World, l worldgen.Land, x, z float64) bool {
	surface := worldgen.WaterLevel - 1
	sides := [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	ground := func(x, z int) bool {
		return l.KindAt(x, z) != worldgen.Beyond && w.At(x, surface, z).Opaque()
	}
	for r := 0; r < 160; r++ {
		for dx := -r; dx <= r; dx++ {
			for _, dz := range [2]int{-r + abs(dx), r - abs(dx)} {
				px, pz := int(x)+dx, int(z)+dz
				if w.At(px, surface, pz) != world.Water {
					continue
				}
				// The sides towards the start first, so the trench is seen.
				slices.SortStableFunc(sides[:], func(a, b [2]int) int {
					ta := float64(a[0])*(digTo[0]-float64(px)) + float64(a[1])*(digTo[1]-float64(pz))
					tb := float64(b[0])*(digTo[0]-float64(px)) + float64(b[1])*(digTo[1]-float64(pz))
					return cmp.Compare(tb, ta)
				})
				for _, s := range sides {
					// A bank 3 wide and 8 long, all ground, beside the pond.
					bank := true
					for k := 1; k <= 8 && bank; k++ {
						for a := -1; a <= 1; a++ {
							bank = bank && ground(px+s[0]*k-s[1]*a, pz+s[1]*k+s[0]*a)
						}
					}
					if !bank {
						continue
					}
					for k := 1; k <= 8; k++ {
						for a := -1; a <= 1; a++ {
							cx, cz := px+s[0]*k-s[1]*a, pz+s[1]*k+s[0]*a
							low := surface
							if k > 4 {
								low = surface - 2
							}
							for y := low; y < l.Ground(cx, cz)+8; y++ {
								w.Set(cx, y, cz, world.Air)
							}
						}
					}
					dugAt = time.Now()
					glog.Printf("-dig: a trench from the pond at (%d, %d) towards (%d, %d)", px, pz, s[0], s[1])
					return true
				}
			}
		}
	}
	return false
}
