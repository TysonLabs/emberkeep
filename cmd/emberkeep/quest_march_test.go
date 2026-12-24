package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
)

// With each press of the drum one more comes to the parade, all of them walk
// behind the keeper on the parade itself, and nobody else is ever there.
func TestTheParadeComesOneByOne(t *testing.T) {
	q := quest.Built().Quest("nobody_said_stop")
	many := len(questprop.Built()["marcher"].Beasts)
	drum := q.Steps[q.Step("drum")]
	if many != drum.Use.Count {
		t.Errorf("%d march, and the drum is pressed %d times", many, drum.Use.Count)
	}
	for i := range q.Steps {
		s := &q.Steps[i]
		for count := range many + 1 {
			want, n := 0, 0
			switch s.ID {
			case "drum":
				want = count
			case "parade":
				want = many
			}
			for spot := 1; spot <= many; spot++ {
				if marches(s, "marcher", spot, count) {
					n++
				}
			}
			if n != want {
				t.Errorf("step %s with %d done: %d march, not %d", s.ID, count, n, want)
			}
		}
	}
}

// At the end of each quest of the household the camera turns to the seat of
// who comes to the table: the hall is wide, and they were beside the picture.
func TestTheCameraTurnsToWhoComesToTheTable(t *testing.T) {
	for _, id := range []string{"slightly_overdue", "until_a_spoon", "nobody_said_stop", "hide_and_seek", "forgotten_song"} {
		g, _ := questGame(t)
		g.quests.book = quest.Built()
		q := g.quests.book.Quest(id)
		seat := q.Steps[q.Step("seat")]
		g.at.realm, g.at.scene = proto.Scene, "hall_supper"
		g.player.Pos = [3]float64{54.5, 4, 53.5}
		g.cam = flycam.Camera{X: 54.5, Y: 7, Z: 53.5, Yaw: -math.Pi / 2}
		g.hear([]proto.Event{following(id, on(id, "seat", 0))})
		g.passQuests(0.01)
		g.passQuests(1.5)
		m, _ := g.quests.book.Cast.Member(q.Giver)
		if len(seat.Look) == 0 || m.Seat == 0 {
			t.Fatalf("%s: no look, or %s has no seat", id, q.Giver)
		}
		to := *seat.Look[0].At
		c := g.questCamera(g.cam)
		want := math.Atan2(to[2]-53.5, to[0]-54.5)
		if d := math.Abs(math.Remainder(float64(c.Yaw)-want, 2*math.Pi)); d > 0.02 {
			t.Errorf("%s: it looks %.2f beside the seat of the %s", id, d, q.Giver)
		}
	}
}
