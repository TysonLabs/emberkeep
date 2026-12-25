package keep

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strings"
	"testing"
)

// daysHash is one number for the offers of a run of days.
func daysHash(offers func(day int64) []string) uint64 {
	h := fnv.New64a()
	for _, run := range [][2]int64{{-40, 400}, {20000, 20400}} {
		for day := run[0]; day < run[1]; day++ {
			fmt.Fprintln(h, day, offers(day))
		}
	}
	return h.Sum64()
}

// An Old world's board offers on every day what it did before a Home world
// had a list of its own (#549): the number was taken from the code before.
func TestTheOldBoardIsAsItWas(t *testing.T) {
	b, _ := ShippedBounties()
	if got := daysHash(b.Offers); got != 0x7f57dea969ab6563 {
		t.Errorf("the offers of 840 days hash to %#x", got)
	}
	if got := b.Offers(20000); !slices.Equal(got, []string{"chest_round", "forge_sweep", "spire_sweep"}) {
		t.Errorf("day 20000 offers %v", got)
	}
}

// A Home world's board offers one bounty of each group a day, all of them in
// their turn, the same on every machine, none of the Old list and none that
// names a place of the giant Keep. What the land cannot do is left out.
func TestTheHomeBoardsOffers(t *testing.T) {
	b, _ := ShippedBounties()
	all := func(Goal) bool { return true }
	const want = 0xf3125ba5424d502f
	if got := daysHash(func(day int64) []string { return b.HomeOffers(day, all) }); got != want {
		t.Errorf("the Home offers of 840 days hash to %#x, not %#x", got, uint64(want))
	}
	places := []string{"the Keep", "Hearthyard", "Spire", "Chasm", "chest", "Climb"}
	w, _ := ShippedWards()
	for _, wd := range w.Wards {
		places = append(places, wd.Name)
	}
	seen := map[string]bool{}
	for day := int64(20000); day < 20060; day++ {
		o := b.HomeOffers(day, all)
		if len(o) != b.Groups {
			t.Fatalf("day %d offers %v", day, o)
		}
		for g, id := range o {
			bt, ok := b.Bounty(id)
			if !ok || bt.Group != g+1 || bt.Goal.Zone == "" || bt.Goal.Ward != "" || slices.ContainsFunc(b.List, func(o Bounty) bool { return o.ID == id }) {
				t.Fatalf("day %d offers %+v in group %d", day, bt, g+1)
			}
			for _, p := range places {
				if strings.Contains(bt.Text, p) {
					t.Errorf("%s names %q: %s", id, p, bt.Text)
				}
			}
			seen[id] = true
		}
	}
	if len(seen) != len(b.Home) {
		t.Errorf("60 days offered %d of the %d", len(seen), len(b.Home))
	}
	for day := range int64(40) {
		o := b.HomeOffers(day, func(g Goal) bool { return g.Zone == "bubbling_bog" })
		if len(o) != 1 || !strings.HasPrefix(o[0], "bog_") {
			t.Fatalf("with the bog alone day %d offers %v", day, o)
		}
	}
}

// Each group pays the same on both boards, so a Home world's day of bounties
// is worth an Old one's.
func TestBothBoardsPayTheSame(t *testing.T) {
	b, _ := ShippedBounties()
	pay := map[int]string{}
	for _, o := range slices.Concat(b.List, b.Home) {
		r := fmt.Sprintf("%+v", o.Reward)
		if pay[o.Group] == "" {
			pay[o.Group] = r
		}
		if pay[o.Group] != r {
			t.Errorf("%s pays %s, its group %s", o.ID, r, pay[o.Group])
		}
	}
}
