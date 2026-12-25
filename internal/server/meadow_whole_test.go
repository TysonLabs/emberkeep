package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// meadowLand is the game's land for one player with a meadow beside its bog,
// where cmd/emberkeep/testdata/meadow has it.
func meadowLand() worldgen.Land {
	return worldgen.FreshOld(7, 1).WithMeadow(hexgrid.Hex{Q: 1, R: 3}, hexgrid.Hex{Q: 2, R: 2})
}

// wholeMeadow is a server whose land has the meadow and the bog, as the
// generator lays them out, with the game's own tuning and creatures (#570).
func wholeMeadow(t *testing.T) *Server {
	t.Helper()
	s := serverOn(t, meadowLand())
	s.day = daytime.Built().Phase(12)
	s.makePockets()
	if want := len(s.land.Bog().Sites) + len(s.land.Meadow().Sites); s.packs == nil || len(s.packs.pockets) != want {
		t.Fatalf("not every one of the %d sites was placed", want)
	}
	return s
}

// sitesOf gives the sites of a zone.
func sitesOf(s *Server, zone string) (out []*pocket) {
	for _, pk := range s.packs.pockets {
		if pk.zone.tune.Zone == zone {
			out = append(out, pk)
		}
	}
	return out
}

// Every site of the generated meadow fills with the creatures of its role,
// the open land's own Sproutling and Brambleback among them, and the bog
// beside it with its own. The first two pockets, by a way in, are gentle.
func TestEverySiteOfTheMeadowIsFilled(t *testing.T) {
	t.Parallel()
	s := wholeMeadow(t)
	ann := join(t, s, "Ann")
	visit := func(pk *pocket) { // with every other asleep
		stepTo(s, ann, offEdge(s, pk, 900))
		pass(s, pk.zone.tune.SleepAfter+0.2)
		approach(t, s, ann, pk)
	}
	roles, pockets := map[string]bool{}, 0
	for _, pk := range sitesOf(s, meadow.ZoneID) {
		visit(pk)
		roles[pk.Role] = true
		want := pk.zone.tune.Of(pk.Role)
		if pk.Role == encounter.Pocket {
			want = pk.zone.tune.OfPocket(pockets)
			pockets++
		}
		n := map[string]int{}
		for _, sl := range pk.slots {
			if sl.thing != nil {
				n[sl.kindID]++
			}
			if kind, _ := openLandKind(sl.kindID); sl.kind != kind {
				t.Errorf("%s: %s is kind %d, not the open land's %d", pk.ID, sl.kindID, sl.kind, kind)
			}
		}
		for _, c := range want {
			if n[c.ID] < c.Count[0] || n[c.ID] > c.Count[1] {
				t.Errorf("%s has %d of %s, want %v", pk.ID, n[c.ID], c.ID, c.Count)
			}
		}
		if len(n) != len(want) {
			t.Errorf("%s has %v", pk.ID, n)
		}
	}
	if len(roles) != 5 || pockets < 3 {
		t.Errorf("the meadow has sites of %v, %d of them pockets", roles, pockets)
	}
	for _, pk := range sitesOf(s, bog.ZoneID) {
		visit(pk)
		for _, sl := range pk.slots {
			if _, ours := openLandKinds[sl.kindID]; ours || sl.thing == nil {
				t.Errorf("the bog's %s has %s, out %v", pk.ID, sl.kindID, sl.thing != nil)
			}
		}
	}
}

// A cleared site of the meadow comes back while a keeper is in the middle of
// the one nearest to it, and no site of either zone is held up from the
// middle of another.
func TestASiteOfTheMeadowComesBackWhileAKeeperIsAtTheNextOne(t *testing.T) {
	t.Parallel()
	s := wholeMeadow(t)
	all := sitesOf(s, meadow.ZoneID)
	pk, next := all[0], (*pocket)(nil)
	for _, other := range s.packs.pockets {
		at := [3]float64{other.X, other.y, other.Z}
		for _, one := range s.packs.pockets {
			if away := one.away(at); one != other && away <= one.zone.tune.ClearReach {
				t.Errorf("a keeper in the middle of %s is %.0f blocks from %s, in its clear reach", other.ID, away, one.ID)
			}
		}
		if other != pk && (next == nil || pk.away(at) < pk.away([3]float64{next.X, next.y, next.Z})) {
			next = other
		}
	}
	ann := join(t, s, "Ann")
	approach(t, s, ann, pk)
	clearOut(s, pk)
	pass(s, 0.1)
	if !pk.cleared {
		t.Fatal("the site is not cleared")
	}
	s.at(ann.who).safeUntil = math.Inf(1)
	stepTo(s, ann, [3]float64{next.X, next.y, next.Z})
	pass(s, pk.respawn+1)
	if pk.cleared {
		t.Errorf("%s did not come back with a keeper at %s", pk.ID, next.ID)
	}
}

// A world that has a meadow says so to a game that joins, and has the same
// one after it is saved and loaded, though the zones file has none.
func TestAWorldKeepsItsMeadow(t *testing.T) {
	t.Parallel()
	s := serverOn(t, meadowLand())
	want := s.land.Zones()
	if len(want) != 2 || want[1].ID != meadow.ZoneID {
		t.Fatalf("the land's zones are %v", want)
	}
	got, err := worldgen.New(7, 1).WithZones(join(t, s, "Ann").welcome.Zones)
	if err != nil || got != s.land {
		t.Errorf("a game that joins makes %+v, %v", got, err)
	}
	if again := savedAndGrown(t, s, 0); again.land != s.land || !again.world.Same(s.world) {
		t.Error("saved and loaded, the world is not the same")
	}
}
