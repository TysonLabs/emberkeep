package server

import (
	"fmt"
	"math"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/wire"
)

// TestMeasurePockets measures a full bog (#567) as TestMeasureWards does
// the Keep: four keepers, each walking small circles in a pocket of their
// own with the most creatures a pocket has, against the same keepers there
// with no creatures; then two of them in the bog and two in the meadow
// (#570), four in the wood (#576), and four on the mountain (#578): one on the
// bridge, one at each of the first two vents and one in the courtyard, as
// before it had more packs.
// It runs only with EMBERKEEP_POCKET_MEASURE=1
// (docs/architecture.md, "Encounter pockets").
func TestMeasurePockets(t *testing.T) {
	t.Parallel() // as every test here; run it by itself to measure
	if os.Getenv("EMBERKEEP_POCKET_MEASURE") == "" {
		t.Skip("set EMBERKEEP_POCKET_MEASURE=1 to measure")
	}
	for _, full := range []bool{false, true} {
		four := bogServerWith(t, 4, 60, 80, encounter.Pocket, encounter.Pocket, encounter.Pocket, encounter.Pocket)
		t.Log("the bog:", measurePockets(t, four, full))
	}
	for _, full := range []bool{false, true} {
		s := newServer(t, 4)
		var sites []encounter.Site
		for i := range 6 {
			sites = append(sites, wildSite(t, s, 60, 80, fmt.Sprintf("p%d", i), encounter.Pocket, sites...))
		}
		zonesServer(t, s, map[string][]encounter.Site{bogID: sites[:2], meadowID: sites[2:]})
		s.packs.pockets = slices.Delete(s.packs.pockets, 2, 4) // the meadow's first two are smaller
		t.Log("two zones:", measurePockets(t, s, full))
	}
	for _, full := range []bool{false, true} {
		s := woodMeasurement(t)
		t.Log("the wood:", measurePockets(t, s, full))
	}
	for _, full := range []bool{false, true} {
		s := newServer(t, 4)
		s.land = s.land.WithMountain(mountainHex)
		s.world = madeLand(s.land)
		s.makePockets()
		s.packs.pockets = slices.DeleteFunc(sitesOf(s, mountain.ZoneID), func(pk *pocket) bool {
			return pk.Role == encounter.Wall || pk.Role == encounter.Pocket || pk.ID == "mountain_vent_3" || pk.ID == "mountain_vent_4"
		})
		t.Log("the mountain:", measurePockets(t, s, full))
	}
}

// woodMeasurement is a server with four pockets of the wood and no other site.
func woodMeasurement(t *testing.T) *Server {
	t.Helper()
	s := newServer(t, 4)
	s.land = s.land.WithAmberwood(amberHexes...)
	s.world = madeLand(s.land)
	s.makePockets()
	s.packs.pockets = slices.DeleteFunc(sitesOf(s, amberwood.ZoneID), func(pk *pocket) bool { return pk.Role != encounter.Pocket })[:4]
	return s
}

func measurePockets(t *testing.T, s *Server, full bool) string {
	return measurePocketsAt(t, s, s.packs.pockets, nil, full)
}

// measurePocketsAt is measurePockets with a keeper at each of the sites at,
// and the others there too.
func measurePocketsAt(t *testing.T, s *Server, at, others []*pocket, full bool) string {
	for _, pk := range slices.Concat(at, others) {
		for i := range pk.kind {
			pk.kind[i].Count[0] = pk.kind[i].Count[1]
		}
		if !full {
			pk.cleared, pk.wait = true, math.Inf(1)
		}
	}
	var cs []*client
	for i, pk := range at {
		c := join(t, s, fmt.Sprintf("K%d", i))
		s.at(c.who).safeUntil = math.Inf(1) // never downed: every creature keeps after them
		stepTo(s, c, offEdge(s, pk, 0))
		cs = append(cs, c)
		if full {
			s.pocketWake(pk) // each, however near the others' keepers are
		}
	}
	const dt, warm, secs = 0.05, 3.0, 20.0
	var ticks []float64
	bytes := 0
	var buf []byte
	for n := 0; float64(n)*dt < warm+secs; n++ {
		start := time.Now()
		for i, c := range cs {
			pk, a := at[i], float64(n)*dt*0.8
			x, z := pk.X+2*math.Cos(a), pk.Z+2*math.Sin(a)
			y := float64(s.land.Ground(int(math.Floor(x)), int(math.Floor(z))))
			s.Handle(c.who, proto.Moved{Pos: [3]float64{x, y, z}, Yaw: a})
		}
		s.Tick(dt)
		took := float64(time.Since(start).Microseconds()) / 1000
		counts := float64(n)*dt >= warm
		if counts {
			ticks = append(ticks, took)
		}
		for _, c := range cs {
			for _, e := range s.Events(c.who) {
				var err error
				if buf, err = wire.Append(buf[:0], e); err != nil {
					t.Fatal(err)
				}
				if counts {
					bytes += len(buf) + 4
				}
			}
		}
	}
	awake := 0
	if s.packs.ward.run != nil {
		awake = len(s.packs.ward.run.foes)
	}
	slices.Sort(ticks)
	mean := 0.0
	for _, v := range ticks {
		mean += v / float64(len(ticks))
	}
	return fmt.Sprintf("%d creatures out: tick mean %.3f ms, p99 %.3f ms; %.1f KB/s a keeper",
		awake, mean, ticks[len(ticks)*99/100], float64(bytes)/secs/1024/float64(len(cs)))
}
