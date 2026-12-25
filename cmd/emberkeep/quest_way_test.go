package main

import (
	"fmt"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// walkLand works out the way a quest shows from one place of the land to
// another, all at once.
func walkLand(w *world.World, l worldgen.Land, from, to [3]float64) *questPath {
	q := questWay(w, l, from, to)
	for !q.done {
		q.search(w, pathPerFrame)
	}
	return q
}

// keepGoals gives every place in the Keep that the quests send a keeper to.
func keepGoals(l worldgen.Land) map[string][3]float64 {
	out := map[string][3]float64{}
	x, y, z := l.KeepOrigin()
	add := func(p quest.Place) {
		if p.In != quest.InKeep {
			return
		}
		if p.At != nil {
			at := [3]float64{float64(x) + p.At[0], float64(y) + p.At[1], float64(z) + p.At[2]}
			out[fmt.Sprint(*p.At)] = at
			return
		}
		if r, ok := l.KeepSecrets().Room(p.ID); ok {
			out[p.ID] = [3]float64{float64(r.X0+r.X1) / 2, float64(r.Y0), float64(r.Z0+r.Z1) / 2}
		}
	}
	b := quest.Built()
	for _, m := range b.Cast.Members {
		if m.Place != nil {
			add(*m.Place)
		}
	}
	for _, q := range b.Quests {
		for _, p := range q.Props {
			for _, s := range p.Spots {
				add(s.Place)
			}
		}
		for i := range q.Steps {
			q.StepPlaces(i, add)
			if m := q.Steps[i].Marker; m != nil {
				add(*m)
			}
		}
	}
	return out
}

// From the hearth of every one of 18 keepers the trail leads to each place in
// the Keep the quests have, and never ends at the foot of the cliff. The parts
// of a way are found by themselves, so each is walked once: every hearth to
// the door, and the door to every place.
func TestTheTrailLeadsFromEveryPlotIntoTheKeep(t *testing.T) {
	if testing.Short() {
		t.Skip("it makes a land for 18")
	}
	l := worldgen.New(1, 18)
	w := l.Generate()
	x, y, z := l.KeepOrigin()
	door := [3]float64{float64(x) + keepDoor[0], float64(y) + keepDoor[1], float64(z) + keepDoor[2]}
	if d := pathFloor(w, door); d[1] != y {
		t.Fatalf("the door is at %v, and stands at %v", door, d)
	}
	goals := keepGoals(l)
	if len(goals) < 10 {
		t.Fatalf("only %d places", len(goals))
	}
	hearth := func(n int) [3]float64 {
		hx, hz := l.Grid().Centre(hexgrid.Old.Place(n))
		return [3]float64{hx + 4, float64(l.Ground(int(hx+4), int(hz)) + 1), hz}
	}
	whole := func(what string, from, to [3]float64) {
		t.Helper()
		q := walkLand(w, l, from, to)
		if !q.leads(to) || len(q.next) > 0 || q.way[0] != pathFloor(w, from) {
			t.Fatalf("%s: whole %v, from %v to %v, wanted %v", what, q.whole, q.way[0], q.way[len(q.way)-1], to)
		}
		for i := 1; i < len(q.way); i++ {
			if abs(q.way[i][0]-q.way[i-1][0])+abs(q.way[i][2]-q.way[i-1][2]) != 1 {
				t.Fatalf("%s: the way jumps from %v to %v", what, q.way[i-1], q.way[i])
			}
		}
	}
	into := [3]float64{door[0], door[1], door[2] - 3}
	for n := 1; n <= 18; n++ {
		from := hearth(n)
		if inKeep(l, from) {
			t.Errorf("the hearth of plot %d is in the Keep", n)
		}
		whole(fmt.Sprintf("from plot %d", n), from, into)
		// Each part has room to spare under the most a search looks at.
		at := from
		for i, by := range keepWay(l, from) {
			q := walkAll(w, at, by)
			if !q.whole || q.looked > pathMost/2 {
				t.Errorf("from plot %d part %d: whole %v after %d places", n, i+1, q.whole, q.looked)
			}
			at = by
		}
	}
	for name, to := range goals {
		if !inKeep(l, to) && !onCauseway(l, to) {
			t.Errorf("%s at %v is not in the Keep, nor on the Causeway", name, to)
		}
		whole("from the door to "+name, door, to)
	}
	// The statues and the lamp are at the foot of the road: from every plot.
	for n := 1; n <= 18; n++ {
		for _, name := range []string{"[0 -98 288]", "[-8 -106 310]"} {
			whole(fmt.Sprintf("from plot %d to %s", n, name), hearth(n), goals[name])
		}
	}
	whole("home from the statues", goals["[0 -98 288]"], hearth(12))
	whole("all of it", hearth(12), goals["[-160 0 10]"])
	whole("home again", goals["[-160 0 10]"], hearth(12))
	// To the Ember Root in the hall under the Keep, down the well, and up again.
	whole("to the Root", hearth(3), goals["[0 -148 -65]"])
	whole("up from the Root", goals["[0 -148 -65]"], hearth(3))
	whole("from the Root to the hall's stair", goals["[0 -148 -65]"], goals["[-16 0 131]"])
	// One who is on the road up is not sent down again.
	if by := keepWay(l, [3]float64{float64(x) + 47, float64(y) - 15, float64(z) + 221}); len(by) != 1 {
		t.Errorf("on the road the way goes by %v", by)
	}
}

// Where no way is found there are no lights that end somewhere else, only the
// gold pin; a nook behind a wall that is still shut has its trail up to it.
func TestNoTrailToNowhere(t *testing.T) {
	g, _ := questGame(t)
	g.valley = roomWithDoor()
	for z := 30; z <= 32; z++ {
		for y := 11; y < 20; y++ {
			g.valley.Set(20, y, z, world.Stone) // the door is shut
		}
	}
	g.player.Pos = [3]float64{5.5, 11, 5.5}
	g.cam.X, g.cam.Y, g.cam.Z = 5.5, 13.7, 5.5
	to := func(at [3]float64) *questTrail {
		g.questHears(proto.QuestMarker{Quest: "late_book", Step: "hear", Marks: [][3]float64{at}})
		for range 100 {
			g.passTrail(questEyesEvery)
		}
		return &g.quests.trail
	}
	if tr := to([3]float64{55.5, 11, 5.5}); !tr.on || tr.leads || len(g.questWorldNow().trail) > 0 {
		t.Errorf("far behind the wall: on %v, leads %v, %d lights", tr.on, tr.leads, len(g.questWorldNow().trail))
	}
	if tr := to([3]float64{24.5, 11, 5.5}); !tr.on || len(g.questWorldNow().trail) == 0 {
		t.Errorf("just behind it: on %v, %d lights", tr.on, len(g.questWorldNow().trail))
	}
}
