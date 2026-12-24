package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
)

// reach walks a set piece from a floor cell: along floors, up and down a
// block at a time, or down a drop. Links lead on.
func reach(s *Server, c *questScene, from [3]float64) map[[3]int]bool {
	free := func(x, y, z int) bool {
		for up := range 4 { // a keeper is 3.6 blocks tall
			if c.w.At(x, y+up, z).Solid() {
				return false
			}
		}
		return true
	}
	stands := func(x, y, z int) bool { return y > 0 && free(x, y, z) && c.w.At(x, y-1, z).Solid() }
	cell := func(at [3]float64) [3]int {
		return [3]int{int(math.Floor(at[0])), int(math.Floor(at[1])), int(math.Floor(at[2]))}
	}
	seen := map[[3]int]bool{}
	todo := [][3]int{cell(from)}
	for len(todo) > 0 {
		at := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if seen[at] || !stands(at[0], at[1], at[2]) {
			continue
		}
		seen[at] = true
		for _, l := range c.stage.Links {
			if slices.IndexFunc([]int{0, 1, 2}, func(k int) bool { return at[k] < l.In[0][k] || at[k] > l.In[1][k] }) < 0 {
				todo = append(todo, cell(l.To))
			}
		}
		for _, d := range [...][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, z := at[0]+d[0], at[2]+d[1]
			if x < 0 || z < 0 || x >= c.stage.Size[0] || z >= c.stage.Size[2] {
				continue
			}
			if stands(x, at[1]+1, z) && !c.w.At(at[0], at[1]+4, at[2]).Solid() {
				todo = append(todo, [3]int{x, at[1] + 1, z})
			}
			for y := at[1]; y > 0 && free(x, y, z); y-- {
				if stands(x, y, z) {
					todo = append(todo, [3]int{x, y, z})
					break
				}
			}
		}
	}
	return seen
}

// Every place of every set piece can be walked to when its step comes, from
// where a keeper comes in, with the doors that are open then: also by one
// whose game was closed. And no door shows the end of the way too early.
func TestEverySetPieceCanBeWalked(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	b := quest.Written()
	s.quests = b
	p := newRobot(t, s, "Ann").p()
	for _, q := range b.Quests {
		for i := range q.Steps {
			id := q.SceneOf(i)
			st := b.Stage(id)
			if st == nil {
				continue
			}
			c := &questScene{in: sceneBase + 1, quest: q.ID, id: id, stage: st, w: s.stageWorld(st)}
			p.journal = p.journal.With(quest.Entry{ID: q.ID, Step: q.Steps[i].ID})
			var way map[[3]int]bool
			withDoors(c, s.doorsOpen(p, c), func() { way = reach(s, c, st.StartFor(q, i).At) })
			if len(way) < 20 {
				t.Errorf("%s/%s: %d places to stand from the start", q.ID, q.Steps[i].ID, len(way))
			}
			near := func(at [3]float64, reach float64) bool {
				for w := range way {
					if flat([3]float64{float64(w[0]) + 0.5, 0, float64(w[2]) + 0.5}, at) <= reach && math.Abs(float64(w[1])-at[1]) <= 3 {
						return true
					}
				}
				return false
			}
			var places [][3]float64
			if q.Steps[i].Use == nil || q.Steps[i].Use.Aim == "" { // a star is only looked at
				q.StepPlaces(i, func(pl quest.Place) {
					if pl.In == quest.InScene && q.Steps[i].Follow == nil {
						places = append(places, st.At(*pl.At))
					}
				})
			}
			if m := q.Steps[i].Marker; m != nil && m.In == quest.InScene {
				places = append(places, st.At(*m.At))
			}
			if q.Steps[i].Scene != nil && len(q.Steps[i].Scene.Foes) > 0 {
				places = append(places, st.Foes...)
			}
			for _, at := range places {
				if !near(at, 2.5) {
					t.Errorf("%s/%s: nobody can walk to %v in %s", q.ID, q.Steps[i].ID, at, id)
				}
			}
		}
	}
}

// The doors of the odd house keep each room for its step: nobody is in the
// attic before the levers, and nobody finds the bedroom from the hall.
func TestTheDoorsOfASetPieceKeepTheOrder(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	b := quest.Written()
	s.quests = b
	p := newRobot(t, s, "Ann").p()
	st, q := b.Stage("house_went_boo"), b.Quest("house_went_boo")
	c := &questScene{in: sceneBase + 1, quest: q.ID, id: st.ID, stage: st, w: s.stageWorld(st)}
	stair, attic, bedroom, kitchen := [3]float64{34, 25, 20}, [3]float64{8, 25, 14}, [3]float64{8, 13, 14}, [3]float64{24, 1, 34}
	for _, tc := range []struct {
		step       string
		marks      []string
		at         [3]float64
		can, never [][3]float64
	}{
		{"pictures", nil, st.Start.At, nil, [][3]float64{stair, attic, bedroom, kitchen}},
		{"wrong_stair", nil, st.Start.At, [][3]float64{stair}, [][3]float64{attic, bedroom, kitchen}},
		{"three_doors", nil, st.At(stair), nil, [][3]float64{attic, bedroom, kitchen}},
		{"three_doors", []string{"door_lever_1", "door_lever_2"}, st.At(stair), nil, [][3]float64{attic}},
		{"boo", nil, st.At(stair), [][3]float64{attic, bedroom}, [][3]float64{kitchen}},
		{"kitchen", nil, st.At(attic), [][3]float64{bedroom, kitchen}, nil},
	} {
		p.journal = quest.Journal{}.With(quest.Entry{ID: q.ID, Step: tc.step, Marks: tc.marks})
		var way map[[3]int]bool
		withDoors(c, s.doorsOpen(p, c), func() { way = reach(s, c, tc.at) })
		is := func(at [3]float64) bool {
			at = st.At(at)
			for x := -1; x <= 1; x++ {
				for z := -1; z <= 1; z++ {
					if way[[3]int{int(at[0]) + x, int(at[1]), int(at[2]) + z}] {
						return true
					}
				}
			}
			return false
		}
		for _, at := range tc.can {
			if !is(at) {
				t.Errorf("%s %v: nobody comes to %v", tc.step, tc.marks, at)
			}
		}
		for _, at := range tc.never {
			if is(at) {
				t.Errorf("%s %v: one can be at %v too early", tc.step, tc.marks, at)
			}
		}
	}
	// The blocks everybody shares are as they were.
	for _, d := range st.Doors {
		cells(d, func(at [3]int) {
			if !c.w.At(at[0], at[1], at[2]).Solid() {
				t.Fatalf("door %v is left open for everybody", d)
			}
		})
	}
}
