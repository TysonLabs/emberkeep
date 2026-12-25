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
// commit 726a6d28. One of them changes only when it is retuned on purpose.
func TestCreaturesWithoutASpecialAttackAsBefore(t *testing.T) {
	t.Parallel()
	want := map[int]string{
		proto.Sproutling:      "1@11 1@106 1@200 1@294 1@388 1@482 1@576 1@671 1@766",
		proto.Cinderhound:     "2@11 2@114 2@216 2@322 2@424 2@526 2@634 2@737",
		proto.Brambleback:     "3@11 3@141 3@271 3@401 3@531 3@662 3@793",
		proto.MireNewt:        "4@11 4@99 4@187 4@279 4@371 4@455 4@543 4@636 4@720",
		proto.BloomSpitter:    "5@11 5@93 5@175 5@262 5@350 5@429 5@512 5@600 5@679 5@758",
		proto.DrownedGardener: "6@11 6@109 6@212 6@319 6@414 6@512 6@615 6@710",
		proto.Bloomwarden:     "7@11 7@98 7@184 7@270 7@356 7@442 7@528 7@615 7@702 7@789",
		proto.OldRootmother:   "8@11 8@100 8@188 8@276 8@364 8@452 8@540 8@629 8@718",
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
