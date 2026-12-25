package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
)

// takes has the keeper on one quest, at a step.
func takes(g *game, id, step string, followed bool) *quest.Quest {
	g.quests.heard = true
	g.quests.journal = quest.Journal{Quests: []quest.Entry{{ID: id, Step: step}}}
	if followed {
		g.quests.journal.Following = id
	}
	return g.questBook().Quest(id)
}

// A quest whose last step is a talk is told done at who it is with: grey
// until that step, then gold.
func TestAQuestIsToldDoneAtItsLastTalk(t *testing.T) {
	g := fighter()
	x, _, z := g.land.KeepOrigin()
	home := [2]float64{float64(x) + 125, float64(z) + 77} // the_lullaby.json's last step has her there
	for _, c := range []struct {
		step     string
		followed bool
		want     mapKind
	}{{"hole_in_song", true, mapGoing}, {"last_line", false, mapDone}} {
		takes(g, "the_lullaby", c.step, c.followed)
		var got []mapMark
		for _, m := range g.questMarks() {
			if m.id == "the_lullaby" {
				got = append(got, m)
			}
		}
		if len(got) != 1 || got[0].kind != c.want || [2]float64{got[0].x, got[0].z} != home {
			t.Errorf("at %s: %+v", c.step, got)
		}
	}
	// Followed, she is where the server has her; and nowhere without her.
	q := takes(g, "the_lullaby", "last_line", true)
	if _, ok := g.turnIn(q); ok {
		t.Error("she is not in the world, and has a place")
	}
	g.folk = []castSpot{{Key: "bell_ringer", At: [3]float64{900, 200, 905}}}
	if in, ok := g.turnIn(q); !ok || !in.ready || in.at != g.folk[0].At {
		t.Errorf("she is at %+v, %v", in, ok)
	}
}

// A place the game does not know has no mark: beside a thing to build, in a
// set piece, or in a quest that ends with no talk.
func TestNoGuessedPlaceToFinish(t *testing.T) {
	g := fighter()
	for _, m := range g.questBook().Cast.Members {
		g.folk = append(g.folk, castSpot{Key: m.ID, At: [3]float64{900, 200, 900}})
	}
	for id, step := range map[string]string{"large_chair": "off_duty", "house_went_boo": "", "burn_the_soup": "tell_pip", "better_together": "", "polite_weeds": ""} {
		q := g.questBook().Quest(id)
		if step == "" {
			step = q.Steps[len(q.Steps)-1].ID
		}
		if in, ok := g.turnIn(takes(g, id, step, true)); ok {
			t.Errorf("%s at %s is told done at %+v", id, step, in)
		}
	}
}

// Every quest that can be taken now has its ! at who gives it, and one that
// is done or cannot be taken yet has none.
func TestNewQuestsAreAtTheirGivers(t *testing.T) {
	g := fighter()
	pip := [3]float64{700, 200, 1200}
	g.folk = []castSpot{{Key: "pip", At: pip}, {Key: "gardener", At: [3]float64{800, 200, 800}, Asleep: true}}
	if len(g.questMarks()) != 0 {
		t.Error("marks before the server told of the quests")
	}
	g.quests.heard = true
	marks := map[string]mapMark{}
	for _, m := range g.questMarks() {
		marks[m.id] = m
	}
	ready := 0
	for _, l := range g.questLines() {
		if l.quest == nil {
			continue
		}
		m, ok := marks[l.quest.ID]
		want := g.standing(l.quest).state == questReady
		if want {
			ready++
		}
		if ok != want || ok && (m.kind != mapNew || math.Hypot(m.x-pip[0], m.z-pip[2]) > 0) {
			t.Errorf("%s: %+v, can be taken is %v", l.quest.ID, m, want)
		}
	}
	if ready == 0 {
		t.Error("no quest can be taken")
	}
	// Who sleeps gives none.
	g.folk[0].Asleep = true
	if got := g.questMarks(); len(got) != 0 {
		t.Errorf("from one who sleeps: %+v", got)
	}
}

// Who waits beside something the keeper built is marked where the server has
// them, and not at all while it has them nowhere.
func TestAMarkBesideABuildIsTheServers(t *testing.T) {
	g := fighter()
	q := takes(g, "large_chair", "stand", true)
	g.folk = nil
	if _, ok := g.turnIn(q); ok {
		t.Error("the Captain is nowhere and has a mark")
	}
	g.folk = []castSpot{{Key: "captain", At: [3]float64{700, 200, 710}}}
	if in, ok := g.turnIn(q); !ok || !in.ready || in.at != g.folk[0].At {
		t.Errorf("the Captain beside the seat: %+v, %v", in, ok)
	}
}
