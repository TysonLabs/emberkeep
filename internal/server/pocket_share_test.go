package server

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/mountain"
)

// packsOf fills a site so many times, from its first fill, and says what each
// had: every creature's kind, level and the way it faces, in order. Places are left out: they
// are not the same to the last bit on every computer.
func packsOf(s *Server, pk *pocket, hour float64, fills int) (out []string) {
	s.day = daytime.Built().Phase(hour)
	for n := range fills {
		pk.slots, pk.fills = nil, uint64(n)
		s.pocketFill(pk)
		has := ""
		for _, sl := range pk.slots {
			has += fmt.Sprintf("%.3s%d@%.1f ", sl.kindID[strings.LastIndex(sl.kindID, "_")+1:], sl.level, sl.den.yaw)
		}
		out = append(out, has+fmt.Sprintf("back in %.0f", pk.respawn))
	}
	pk.slots, pk.fills = nil, 0
	return out
}

// A list with no share is filled as it was before there were shares: the packs
// were recorded from that code, and the time each is empty when it became 60 to
// 90 seconds (#549).
func TestAListWithNoShareIsFilledAsBefore(t *testing.T) {
	t.Parallel()
	b := bogServer(t, 1, encounter.Pocket)
	m := wholeMountain(t, mountainSeeds[0])
	all := sitesOf(m, mountain.ZoneID)
	bridge := all[slices.IndexFunc(all, func(pk *pocket) bool { return pk.Role == encounter.Bridge })]
	for i := range bridge.kind {
		bridge.kind[i].ByParty = false // as it was recorded: rolled (#578)
	}
	for _, c := range []struct {
		s    *Server
		pk   *pocket
		hour float64
		want []string
	}{
		{b, b.packs.pockets[0], 12, []string{
			"blo5@0.3 blo6@1.7 blo5@-1.0 blo6@-1.6 blo6@-2.6 blo5@2.7 blo6@-2.2 blo5@3.0 mag5@-1.4 mag6@-3.1 back in 78",
			"blo6@0.6 blo5@1.4 blo5@-2.0 blo5@-1.8 blo5@2.4 mag6@-2.8 back in 67",
		}},
		{b, b.packs.pockets[0], 23, []string{
			"blo5@0.3 blo6@1.7 blo5@-1.0 blo6@-1.6 blo6@-2.6 blo5@2.7 blo6@-2.2 blo5@3.0 blo5@0.3 mag6@-3.1 mag6@0.5 back in 78",
			"blo6@0.6 blo5@1.4 blo5@-2.0 blo5@-1.8 blo5@2.4 blo6@-3.0 mag6@2.0 mag6@0.9 back in 67",
		}},
		{m, bridge, 12, []string{
			"war9@1.6 war9@1.0 war9@-2.8 war9@2.2 mag9@-2.4 pha9@2.2 back in 77",
			"war9@-1.3 war9@1.6 war9@-0.3 war9@0.4 mag9@-0.6 mag9@-0.6 pha9@-0.4 back in 75",
			"war9@0.3 war9@-0.1 war9@1.9 mag9@0.5 pha9@-0.6 back in 72",
		}},
		{m, bridge, 23, []string{
			"war9@1.6 war9@1.0 war9@-2.8 war9@2.2 mag9@-2.4 pha9@2.2 back in 77",
			"war9@-1.3 war9@1.6 war9@-0.3 war9@0.4 mag9@-0.6 mag9@-0.6 pha9@-0.4 back in 75",
			"war9@0.3 war9@-0.1 war9@1.9 war9@2.7 mag9@2.8 pha9@-0.5 back in 72",
		}},
	} {
		if got := packsOf(c.s, c.pk, c.hour, len(c.want)); !slices.Equal(got, c.want) {
			t.Errorf("%s at %v o'clock:\n%s\nwant\n%s", c.pk.ID, c.hour, strings.Join(got, "\n"), strings.Join(c.want, "\n"))
		}
	}
}

// The wood's leaders share one count: over many fills a pocket has one or two
// of them, never none and never three, and every mix of scarecrows and wisps.
// Each has its own kind's levels and loot, and the pack is 5 to 10 in all.
func TestThePacksOfTheWoodShareTheirLeaders(t *testing.T) {
	t.Parallel()
	s := wholeWood(t, 1)
	pk, _ := siteOf(s, encounter.Pocket)
	const fills = 400
	for _, hour := range []float64{12, 23} {
		s.day = daytime.Built().Phase(hour)
		mixes := map[[2]int]int{} // so many scarecrows and wisps
		for n := range fills {
			pk.slots, pk.fills = nil, uint64(n)
			s.pocketFill(pk)
			var mix [2]int
			for _, sl := range pk.slots {
				switch sl.kindID {
				case "hollow_scarecrow":
					mix[0]++
				case "shrine_wisp":
					mix[1]++
				}
				if k := sl.den.kind; k.ID != sl.kindID || k.kind != sl.kind || sl.level < k.Levels[0] || sl.level > k.Levels[1] {
					t.Fatalf("a %s of level %d and kind %d is a %s", sl.kindID, sl.level, sl.kind, k.ID)
				}
			}
			mixes[mix]++
			if len(pk.slots) < 5 || len(pk.slots) > 10 {
				t.Errorf("fill %d at %v o'clock has %d creatures", n, hour, len(pk.slots))
			}
		}
		// Half the packs have one leader, a scarecrow as often as a wisp; the
		// other half two, one of each twice as often as two the same.
		for mix, want := range map[[2]int]int{{1, 0}: fills / 4, {0, 1}: fills / 4, {2, 0}: fills / 8, {0, 2}: fills / 8, {1, 1}: fills / 4} {
			if got := mixes[mix]; got < want/2 || got > want*3/2 {
				t.Errorf("at %v o'clock %d of %d packs have %d scarecrows and %d wisps, want about %d", hour, got, fills, mix[0], mix[1], want)
			}
			delete(mixes, mix)
		}
		if len(mixes) > 0 {
			t.Errorf("at %v o'clock some packs have other leaders: %v", hour, mixes)
		}
	}
}
