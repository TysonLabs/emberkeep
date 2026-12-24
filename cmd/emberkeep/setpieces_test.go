package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// everySetPiece is each piece the game stands by itself.
func everySetPiece() []setPiece {
	props := map[int]proto.Prop{}
	add := func(k dungeon.PropKind, state int, yaw float64) {
		n := len(props)
		props[n] = proto.Prop{ID: n, Kind: int(k), State: state, Pos: [3]float64{40.5 + float64(4*n), 11, 40.5}, Yaw: yaw}
	}
	for range 12 {
		add(dungeon.Flower, 0, 0)
	}
	add(dungeon.Glowcap, 0, 0)
	add(dungeon.Lantern, 0, 0)
	add(dungeon.Lantern, 1, 0)
	add(dungeon.Pane, 0, math.Pi/2)
	add(dungeon.Pane, 1, math.Pi/2)
	add(dungeon.Pane, 0, 0) // of a wall: no piece
	return append(dungeonPieces(props), hearthProps{show: true}.pieces()...)
}

func TestTheSetPiecesAreThere(t *testing.T) {
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	all := everySetPiece()
	if len(all) != 19 {
		t.Errorf("%d pieces, want the 12 flowers, the glowcap, two lanterns, two cold frames, the signpost and the anvil", len(all))
	}
	for _, p := range all {
		if lib.Piece(p.name) == nil {
			t.Errorf("%q is not in data/pieces", p.name)
		}
	}
}

// The signpost and the anvil take the light of the place: under a thick
// roof they are darker than in the open. They were drawn as flat boxes of
// one colour, bright at midnight.
func TestSetPiecesTakeTheLight(t *testing.T) {
	keepLitNow.Store(nil)
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	w := new(world.World)
	for x := 90; x < 160; x++ {
		for z := 90; z < 160; z++ {
			w.Set(x, 10, z, world.Stone)
			for y := 30; y < 70; y++ {
				if x >= 120 {
					w.Set(x, y, z, world.Stone)
				}
			}
		}
	}
	s := &setPieces{w: w, lib: lib}
	bright := func(x float64) (sum int) {
		_, col := s.sculpt([]setPiece{{name: "hearth_signpost", at: [3]float64{x, 11, 125.5}}})
		for i := 0; i < len(col); i += 4 {
			sum += int(col[i])
		}
		return sum
	}
	if open, roofed := bright(100.5), bright(145.5); roofed*10 > open*7 || roofed == 0 {
		t.Errorf("the signpost is %d in the open and %d under a roof", open, roofed)
	}
}

// The Keep's light fills the shade by day, not the sun, and is gone by
// night; and only the Keep has it.
func TestTheKeepsLightFillsTheShade(t *testing.T) {
	built := daytime.Built()
	if noon := keepFillAt(built.At(12)); noon[0] < 0.2 || noon[2] > noon[0] {
		t.Errorf("at noon the fill is %v, want a warm fifth of the light or more", noon)
	}
	if night := keepFillAt(built.At(0)); night[0] > 0.01 {
		t.Errorf("at midnight the fill is %v, want none", night)
	}
	defer keepLitNow.Store(nil)
	w := new(world.World)
	for x := 90; x < 140; x++ {
		for z := 90; z < 140; z++ {
			w.Set(x, 10, z, world.Stone)
		}
		for y := 11; y < 60; y++ {
			for z := 112; z < 116; z++ {
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	keepLitNow.Store(nil)
	shade, sun := topLight(w, 110, 10, 111), topLight(w, 110, 10, 130)
	if shade[0] >= sun[0] {
		shade, sun = topLight(w, 110, 10, 116), topLight(w, 110, 10, 95)
	}
	at := func(k keepLight) (a, b [3]uint8) {
		keepLitNow.Store(&k)
		za, zb := 111, 130
		keepLitNow.Store(nil)
		if topLight(w, 110, 10, 111)[0] >= topLight(w, 110, 10, 130)[0] {
			za, zb = 116, 95
		}
		keepLitNow.Store(&k)
		return topLight(w, 110, 10, za), topLight(w, 110, 10, zb)
	}
	in, inSun := at(keepLight{x: 110, z: 110, reach: 60, floor: 5})
	if in[0] < shade[0]+25 || inSun[0] > sun[0]+4 {
		t.Errorf("in the Keep the shade is %v (else %v) and the sun %v (else %v)", in, shade, inSun, sun)
	}
	if out, _ := at(keepLight{x: 500, z: 500, reach: 60, floor: 5}); out != shade {
		t.Errorf("far from the Keep the shade is %v, want %v", out, shade)
	}
}

// A puff is thick in its middle and nothing at its corners.
func TestAPuffIsAHeapOfCubes(t *testing.T) {
	if puffAt(0, 0) != 0 || puffAt(puffSide-1, puffSide-1) != 0 || puffAt(puffSide/2, puffSide/2) < 150 {
		t.Errorf("a puff is %d at its corner and %d in its middle", puffAt(0, 0), puffAt(puffSide/2, puffSide/2))
	}
}
