package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// These are the promises of the Build Library (#637) that the server keeps
// whatever a game asks for.

// notHers gives cells just over the ground where Ann may not build: on Bob's
// plot, over the road of her own, and in each zone.
func notHers(t *testing.T, s *Server, ann, bob int) map[string][3]int {
	t.Helper()
	l := s.Land()
	g := l.Grid()
	over := func(x, z int) [3]int {
		y := l.Ground(x, z)
		for s.World().At(x, y, z) != world.Air {
			y++
		}
		return [3]int{x, y, z}
	}
	out := map[string][3]int{"Bob's plot": own(s, bob)}
	cx, cz := g.Centre(l.Layout.Place(ann))
	for d := 0; d < 200 && len(out) < 2; d++ {
		for a := range 64 {
			x := int(cx + float64(20+d)*math.Cos(float64(a)*math.Pi/32))
			z := int(cz + float64(20+d)*math.Sin(float64(a)*math.Pi/32))
			if c := over(x, z); l.Owner(l.HexAt(x, z)) == ann && !l.MayEdit(ann, c[0], c[1], c[2]) {
				out["the road"] = c
				break
			}
		}
	}
	for _, z := range l.Zones() {
		for _, h := range z.Hexes {
			x, y := g.Centre(hexgrid.Hex{Q: h[0], R: h[1]})
			out["the zone "+z.ID] = over(int(x), int(y))
			break
		}
	}
	if len(out) < 3 || out["the road"] == [3]int{} {
		t.Fatalf("the land has only %v", out)
	}
	return out
}

func TestWhatTheLibraryOffersGoesOnOnesOwnPlotOnly(t *testing.T) {
	t.Parallel()
	s, ann, bob, at := fineTwo(t)
	bad := notHers(t, s, ann.who, bob.who)
	clear := func() {
		s.Handle(ann.who, proto.Undo{})
		ann.hear()
		bob.hear()
	}
	asks := func(c [3]int, do func(name string, r proto.Request)) {
		for _, b := range build.Palette {
			do(b.String(), proto.Place{Cell: c, Size: 1, Block: b})
		}
		do("a barrel", proto.PlaceFitting{Cell: c, Fitting: fineBarrel})
		for i, p := range keepplan.FreePieces() {
			do(p.Name, proto.Stamp{Slot: keepplan.FreeSlot + i, At: c})
		}
	}
	asks(at, func(name string, r proto.Request) {
		if s.Handle(ann.who, r) == 0 {
			t.Errorf("%s does not go on her own plot", name)
		}
		clear()
	})
	for where, c := range bad {
		wrong := false // one is enough to say so
		asks(c, func(name string, r proto.Request) {
			if wrong {
				return
			}
			before := s.World().At(c[0], c[1], c[2])
			s.Handle(ann.who, r)
			if s.World().At(c[0], c[1], c[2]) != before || len(s.World().Fittings(c[0], c[1], c[2])) > 0 {
				t.Errorf("%s went on %s", name, where)
				wrong = true
			}
		})
	}
}

// No slot but those of the free pieces gives a shape: the Keep's armour
// stand has none, and a blueprint slot of the player's own is not theirs.
func TestAStampOfNoFreePieceIsRefused(t *testing.T) {
	t.Parallel()
	s, ann, _, at := fineTwo(t)
	for _, slot := range []int{keepplan.FreeSlot + len(keepplan.FreePieces()), 5000, -2, build.Slots - 1, math.MaxInt32} {
		if n := s.Handle(ann.who, proto.Stamp{Slot: slot, At: at}); n != 0 {
			t.Errorf("a stamp of slot %d changed %d blocks", slot, n)
		}
	}
	// The player's own slots are only their own: 0 to build.Slots-1.
	s.Handle(ann.who, proto.DeleteBlueprint{Slot: keepplan.FreeSlot})
	s.Handle(ann.who, proto.SaveBlueprint{Slot: keepplan.FreeSlot, Name: "Mine"})
	if keepplan.Free(keepplan.FreeSlot).Name != "Banquet Table" {
		t.Error("a player changed a piece of the Keep")
	}
}

// Each of the nine gifts, the Trophy Stand with them, is refused from a
// player who did not earn it, and goes down for one who did.
func TestNoGiftIsFree(t *testing.T) {
	t.Parallel()
	s, rs := buildsServer(t, "Ann")
	ann := rs[0]
	c, err := fitting.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	x, y, z, _ := s.sampleSite(ann.who, 0, 4, 4)
	for dx := -2; dx <= 2; dx++ {
		for dz := -2; dz <= 2; dz++ {
			s.world.Set(x+dx, y, z+dz, world.Planks)
			for up := 1; up < 5; up++ {
				s.world.Set(x+dx, y+up, z+dz, world.Air)
			}
		}
	}
	for up := 1; up < 5; up++ { // and a wall for what hangs
		for dz := -2; dz <= 2; dz++ {
			s.world.Set(x-2, y+up, z+dz, world.Planks)
		}
	}
	ann.walk([3]float64{float64(x) + 2.5, float64(y) + 1, float64(z) + 0.5})
	gifts, trophy := 0, false
	for _, k := range c.All() {
		if k.Earned == "" {
			continue
		}
		gifts++
		trophy = trophy || k.Name == "Trophy Stand"
		aim, face := [3]int{x*world.Voxels + 8, (y + 1) * world.Voxels, z*world.Voxels + 8}, [3]int{0, 1, 0}
		if k.Mount == fitting.Wall {
			aim, face = [3]int{(x - 1) * world.Voxels, (y+2)*world.Voxels + 8, z*world.Voxels + 8}, [3]int{1, 0, 0}
		}
		home, f, ok := k.Seat(s.world, aim, face, 0, false)
		if !ok {
			t.Fatalf("%s does not stand there", k.Name)
		}
		put := func() int { return s.Handle(ann.who, proto.PlaceFitting{Cell: home, Fitting: f}) }
		p := ann.p()
		p.journal.Opens = slices.DeleteFunc(p.journal.Opens, func(id string) bool { return id == k.Earned })
		if put() != 0 {
			t.Errorf("%s is free", k.Name)
		}
		p.journal.Opens = append(p.journal.Opens, k.Earned)
		if put() != 1 {
			t.Errorf("%s is refused from one who earned it", k.Name)
		}
		s.Handle(ann.who, proto.TakeFitting{Cell: home, Fitting: f})
		ann.hear()
	}
	if gifts != 9 || !trophy {
		t.Errorf("%d gifts, the Trophy Stand among them %v; want 9 with it", gifts, trophy)
	}
}
