package dress

import (
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
)

// TestDrawTheHearthyard draws the yard's things from the mesher's own
// quads, without a window. It is not a check: set EMBERKEEP_YARD_SHOTS to
// a folder and look at what it draws.
func TestDrawTheHearthyard(t *testing.T) {
	dir := os.Getenv("EMBERKEEP_YARD_SHOTS")
	if dir == "" {
		t.Skip("set EMBERKEEP_YARD_SHOTS to a folder to draw the pictures")
	}
	w, in, plan := stampedKeep(t)
	for _, k := range []struct {
		name   string
		lo, hi [3]int // in the plan
		eye    [3]float64
		scale  float64
	}{
		{"stall-bread", [3]int{27, -1, 160}, [3]int{36, 9, 172}, [3]float64{-0.8, 0.25, 0.4}, 90},
		{"stall-herbs", [3]int{30, -1, 146}, [3]int{39, 9, 158}, [3]float64{-0.8, 0.25, 0.4}, 90},
		{"stall-rope", [3]int{27, -1, 132}, [3]int{36, 9, 144}, [3]float64{-0.8, 0.25, 0.4}, 90},
		{"stall-honey", [3]int{-26, -1, 170}, [3]int{-17, 9, 182}, [3]float64{0.8, 0.25, 0.4}, 90},
		{"board", [3]int{9, -1, 126}, [3]int{24, 11, 136}, [3]float64{0.3, 0.2, 0.9}, 80},
		{"board-back", [3]int{9, -1, 126}, [3]int{24, 11, 136}, [3]float64{0.3, 0.2, -0.9}, 80},
		{"fountain", [3]int{-23, -1, 124}, [3]int{23, 7, 170}, [3]float64{0.3, 0.6, 0.7}, 34},
		{"fountain-near", [3]int{-12, -1, 147}, [3]int{12, 7, 166}, [3]float64{0.25, 0.4, 0.9}, 64},
		{"trail", [3]int{-46, -1, 84}, [3]int{-8, 0, 136}, [3]float64{0, 1, 0.3}, 32},
		{"arch-acorn", [3]int{17, -1, 79}, [3]int{39, 28, 92}, [3]float64{0.3, 0.2, 0.9}, 48},
		{"arch-garden", [3]int{45, -1, 79}, [3]int{67, 28, 92}, [3]float64{0.3, 0.2, 0.9}, 48},
		{"arch-doors", [3]int{20, -1, 64}, [3]int{36, 22, 70}, [3]float64{0, 0.1, 0.9}, 60},
		{"bed", [3]int{94, -1, 66}, [3]int{107, 3, 74}, [3]float64{0.3, 0.6, 0.7}, 90},
		{"cart", [3]int{65, -1, 159}, [3]int{75, 5, 169}, [3]float64{-0.7, 0.4, 0.6}, 110},
		{"crates", [3]int{40, -1, 155}, [3]int{50, 4, 175}, [3]float64{-0.7, 0.5, 0.5}, 80},
		{"bench", [3]int{-26, -1, 135}, [3]int{-20, 5, 145}, [3]float64{0.8, 0.4, 0.4}, 110},
		{"bench-lamp", [3]int{17, -1, 143}, [3]int{26, 8, 159}, [3]float64{-0.8, 0.4, 0.4}, 90},
	} {
		lo, hi := k.lo, k.hi
		for a, o := range [3]int{keepMid, plan.Base(), keepMid} {
			lo[a] += o
			hi[a] += o
		}
		var faces []drawn
		for _, cell := range cellsOf(lo, hi) {
			for _, f := range quadsOf(w, in, cell, detail.Full) {
				ok := true
				for a := range 3 {
					m := (f.corners[0][a] + f.corners[2][a]) / 2
					ok = ok && m >= float64(lo[a]) && m <= float64(hi[a])
				}
				if ok {
					faces = append(faces, f)
				}
			}
		}
		mid := [3]float64{float64(lo[0]+hi[0]) / 2, float64(lo[1]+hi[1]) / 2, float64(lo[2]+hi[2]) / 2}
		savePNG(t, dir, k.name, draw(faces, shot{middle: mid, eye: k.eye, scale: k.scale, w: 1500, h: 1200}))
	}
}
