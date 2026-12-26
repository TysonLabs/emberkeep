package server

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// attacksOf plays one creature against a keeper who steps in and out for 40
// seconds and gives each attack it starts: its number and its tick.
func attacksOf(t *testing.T, kind int) string {
	t.Helper()
	foeAt := [3]float64{proto.SparX, groundsFloor, proto.SparZ}
	s, who, foe := lone(t, 1, foeAt)
	foe.kind, foe.girth, foe.since = kind, foes[kind].girth, s.now-sparCue
	p := s.players[who[0]-1]
	var out []string
	for i := range 800 {
		p.health, foe.health = 1e6, 1e6
		s.Handle(who[0], proto.Moved{Pos: [3]float64{proto.SparX + float64(3+i/100%3*3), groundsFloor, proto.SparZ + 1}})
		s.Tick(0.05)
		last := 0.0
		for _, e := range s.Events(who[0]) {
			if w, ok := e.(proto.WindUp); ok && w.ID == foe.id && w.Start != last {
				last = w.Start
				out = append(out, fmt.Sprintf("%d@%d", w.Attack, i))
			}
		}
	}
	return strings.Join(out, " ")
}

// The creatures from before the specials (#567) start the same attacks at
// the same ticks as they did then: this table was written by the code of
// commit 726a6d28. One of them changes only when it is retuned on purpose, as
// the three dungeon bosses at its end were for their combos (#635).
func TestCreaturesWithoutASpecialAttackAsBefore(t *testing.T) {
	t.Parallel()
	want := map[int]string{
		proto.Sproutling:      "1@11 1@106 1@200 1@294 1@388 1@482 1@576 1@671 1@766",
		proto.Cinderhound:     "2@11 2@114 2@216 2@322 2@424 2@526 2@634 2@737",
		proto.Brambleback:     "3@11 3@141 3@271 3@401 3@531 3@662 3@793",
		proto.MireNewt:        "4@11 4@99 4@187 4@279 4@371 4@455 4@543 4@636 4@720",
		proto.BloomSpitter:    "5@11 5@93 5@175 5@262 5@350 5@429 5@512 5@600 5@679 5@758",
		proto.DrownedGardener: "6@11 6@87 6@123 6@213 6@300 6@336 6@426 6@508 6@555 6@655 6@731 6@773",
		proto.Bloomwarden:     "7@11 7@84 71@115 7@236 7@308 71@338 7@430 7@502 71@532 7@625 7@698 71@729",
		proto.OldRootmother:   "8@11 8@88 9@122 9@218 8@306 8@382 9@416 8@512 8@588 9@623 8@720 8@797",
	}
	var kinds []int
	for kind := range want {
		if manners[kind].special != nil {
			t.Errorf("kind %d has a special now: take it out of this table", kind)
		}
		kinds = append(kinds, kind)
	}
	slices.Sort(kinds)
	for _, kind := range kinds {
		if got := attacksOf(t, kind); got != want[kind] {
			t.Errorf("kind %d attacked\n%s, want\n%s", kind, got, want[kind])
		}
	}
}
