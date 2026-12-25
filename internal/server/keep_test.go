package server

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// heartMiddle is the column at the heart's middle.
func heartMiddle(s *Server) (x, z int) {
	cx, cz := s.land.Grid().Centre(hexgrid.Hex{})
	return int(cx), int(cz)
}

// saved writes a server's world in a form, with a Keep Rev, and loads it.
func saved(t *testing.T, s *Server, form uint64, rev string) *Server {
	t.Helper()
	n := s.Snapshot()
	if rev != "" {
		n.keepRev = rev
	}
	n.form = form
	var buf bytes.Buffer
	if _, err := n.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(buf.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}

// A world saved before the Keep (#383) gets it when it is loaded: the heart
// is made again with the Keep, what players built on their own land stays,
// and a keeper who stood in the heart is moved to the Hearthyard, on the
// way in south of the hearth (#429).
func TestASaveFromBeforeTheKeepGetsIt(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	want := newServer(t, 1).world // the world with the Keep
	// The world as it was before the Keep: the heart's land with no Crag.
	hx, hz := heartMiddle(s)
	ground := s.land.Ground(hx, hz)
	for x := hx - 40; x < hx+40; x++ {
		for z := hz - 40; z < hz+40; z++ {
			for y := ground; y < world.WorldSizeY; y++ {
				s.world.Set(x, y, z, world.Air)
			}
		}
	}
	// Ann built on her own land, then walked into the heart.
	p := s.at(ann.who)
	bx, bz := int(p.pos[0])+4, int(p.pos[2])+4
	by := s.land.Ground(bx, bz)
	s.world.Set(bx, by+2, bz, world.Brick)
	want.Set(bx, by+2, bz, world.Brick)
	p.pos = [3]float64{float64(hx) + 0.5, float64(ground), float64(hz) + 0.5}

	loaded := saved(t, s, saveForm, "no Keep")
	if !loaded.world.Same(want) {
		t.Error("the loaded world is not the world with the Keep and Ann's brick")
	}
	lx, lz, ok := s.land.KeepLanding()
	hearthX, hearthY, _, _ := s.land.KeepHearth()
	got := loaded.players[0].pos
	if !ok || got[0] != lx || got[2] != lz || got[1] != float64(hearthY) {
		t.Errorf("Ann stands at %v, want the Hearthyard at %v, %d, %v", got, lx, hearthY, lz)
	}
	if int(got[0]) != hearthX || loaded.land.KindAt(int(got[0]), int(got[2])) != worldgen.Heart {
		t.Errorf("Ann's landing at %v is not in the Hearthyard", got)
	}
	if !loaded.Changed() {
		t.Error("a world given the Keep is not saved again")
	}
}

// The Keep is made again only when the saved world's Keep Rev is not the
// game's: a world with the game's Keep is loaded as it was saved.
func TestTheKeepIsMadeAgainOnlyWhenItsRevDiffers(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	hx, hz := heartMiddle(s)
	// A block that is not the Keep's, high in the Great Hall.
	y := s.world.Ceiling(hx, hz) - 1
	for s.world.At(hx, y, hz) != world.Air {
		y--
	}
	s.world.Set(hx, y, hz, world.Brick)
	if kept := saved(t, s, saveForm, ""); kept.world.At(hx, y, hz) != world.Brick || kept.Changed() {
		t.Error("a world with the game's Keep was changed as it was loaded")
	}
	other := saved(t, s, saveForm, "an older keep/heart1")
	if other.world.At(hx, y, hz) != world.Air || !other.world.Same(newServer(t, 1).world) || !other.Changed() {
		t.Error("a world with another Keep was not given the game's")
	}
}

// A world with the Old layout has the giant Keep, and a keeper is never put in
// it: they start on their own land.
func TestAnOldWorldHasTheKeep(t *testing.T) {
	t.Parallel()
	s := oldServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	hx, hz := heartMiddle(s)
	// Over the caverns (K7): the Crag's rock under the Keep's top.
	if s.world.At(hx, keepplan.MustShipped().Base()-10, hz) != world.CragRock {
		t.Error("no Crag at the heart's middle")
	}
	p := s.at(ann.who)
	if s.land.KindAt(int(p.pos[0]), int(p.pos[2])) != worldgen.Plot {
		t.Errorf("Ann starts at %v", p.pos)
	}
}

// A keeper whose middle is just outside the heart can still overlap one of
// its columns. Restamping the Crag must not leave their body in its stone.
func TestRestampingMovesAKeeperWhoOverlapsTheHeart(t *testing.T) {
	t.Parallel()
	s := oldServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	g := s.land.Grid()
	hx, hz := g.Centre(hexgrid.Hex{})
	px, pz := g.Centre(hexgrid.Old.Place(1))
	// Just on the plot side of the border, on the line from player 1's
	// middle to the Heart's: the keeper's middle and its block column are
	// in the plot, but its body reaches into the Heart.
	d := math.Hypot(px-hx, pz-hz)
	ux, uz := (hx-px)/d, (hz-pz)/d
	x, z := px, pz
	for s.land.KindAt(int(x+ux*physics.HalfWidth/2), int(z+uz*physics.HalfWidth/2)) != worldgen.Heart {
		x, z = x+ux/16, z+uz/16
	}
	p := s.at(ann.who)
	p.pos = [3]float64{x, float64(s.land.Ground(int(x), int(z))), z}
	if s.land.KindAt(int(x), int(z)) != worldgen.Plot {
		t.Fatal("the test keeper's middle column is not in the plot")
	}
	ox, oz := int(math.Floor(x)), int(math.Floor(z))
	for _, dx := range []int{-1, 0, 1} {
		for _, dz := range []int{-1, 0, 1} {
			if s.land.KindAt(ox+dx, oz+dz) != worldgen.Heart {
				continue
			}
			for y := int(p.pos[1]); y < int(p.pos[1])+int(math.Ceil(physics.Height))+1; y++ {
				s.world.Set(ox+dx, y, oz+dz, world.Air)
			}
		}
	}
	loaded := saved(t, s, saveForm, "no Keep")
	if loaded.players[0].pos == p.pos {
		t.Errorf("Ann was left overlapping the restamped Crag at %v", p.pos)
	}
}

// A damaged file whose Keep Rev length is impossible is refused, not
// read into a crash.
// length is refused rather than passed to make and crashing the server.
func TestAKeepRevWithAnImpossibleLengthIsRefused(t *testing.T) {
	t.Parallel()
	var saved bytes.Buffer
	saved.WriteString(saveMagic)
	z := gzip.NewWriter(&saved)
	// The form, the seed, one hexagon, the time of day, then the Rev's
	// length.
	head := binary.AppendUvarint(nil, saveForm)
	head = binary.AppendUvarint(head, 1)
	head = binary.AppendUvarint(head, 1)
	head = binary.LittleEndian.AppendUint64(head, math.Float64bits(0.5))
	head = binary.AppendUvarint(head, math.MaxUint64)
	if _, err := z.Write(head); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bytes.NewReader(saved.Bytes()), 0); !errors.Is(err, ErrSave) {
		t.Errorf("a Keep Rev with an impossible length was not refused: %v", err)
	}
}
