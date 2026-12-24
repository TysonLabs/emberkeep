package server

import (
	"math"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The set pieces of the game are made of blocks that are there, and whoever
// is in one stands on a floor.
func TestTheQuestStages(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	b := quest.Built()
	for _, err := range b.CheckStages(quest.Dir) {
		t.Error(err)
	}
	if len(b.Stages) == 0 {
		t.Fatal("no scenes")
	}
	for _, st := range append(b.Stages, quest.Plain("plain")) {
		for _, x := range st.Boxes {
			if _, ok := blockNamed(x.Block); !ok {
				t.Errorf("%s: there is no block %q", st.ID, x.Block)
			}
		}
		from := time.Now()
		c := &questScene{in: sceneBase + 1, id: st.ID, stage: st, w: s.stageWorld(st)}
		s.questScenesOn = []*questScene{c}
		t.Logf("%s: made in %v, %d chunks", st.ID, time.Since(from), len(c.w.StoredChunks()))
		stands := func(who string, at [3]float64) {
			if !s.standsIn(c.in, int(math.Floor(at[0])), int(math.Floor(at[1])), int(math.Floor(at[2]))) {
				t.Errorf("%s: %s at %v does not stand on a floor", st.ID, who, at)
			}
		}
		stands("a keeper", st.Start.At)
		for _, m := range st.Cast {
			stands(m.Who, m.At)
		}
		for _, at := range st.Foes {
			stands("a creature", at)
		}
	}
}

// The game hears which set piece it is before the first of its blocks, so it
// can draw them at once as the place they are a copy of (#468).
func TestAScenesNameComesBeforeItsBlocks(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	book := s.questBook()
	r := newRobot(t, s, "Ada")
	s.Leave(r.who)
	if _, err := s.SkipToStep(r.who, book, "polite_weeds", book.Quest("polite_weeds").Step("rude")+1); err != nil {
		t.Fatal(err)
	}
	r.enter(s)
	p := r.p()
	v, ok := s.current(p)
	if !ok {
		t.Fatal("no step to look at")
	}
	p.out = nil
	s.enterScene(p, v, "weed_garden")
	entered, named, blocks := -1, -1, -1
	for i, e := range p.out {
		switch e := e.(type) {
		case proto.Entered:
			entered = i
		case proto.SceneState:
			if named >= 0 || e.Scene != "weed_garden" {
				t.Errorf("the set piece is told as %q, or twice", e.Scene)
			}
			named = i
		case proto.Chunk:
			if blocks < 0 {
				blocks = i
			}
		}
	}
	if entered < 0 || named != entered+1 || blocks < named {
		t.Errorf("entered at %d, named at %d, the first blocks at %d", entered, named, blocks)
	}
}
