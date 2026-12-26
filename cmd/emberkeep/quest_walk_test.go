package main

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Walks along the ways of the quests (#502): the trail is there on every
// frame it should be, from the first search on.

// walkFrame is a frame of these walks, and walkFast how fast the keeper runs.
const (
	walkFrame = 1.0 / 60
	walkFast  = 8.6
	// walkGrace is how long the first search for a new goal may take.
	walkGrace = 1.5
	// walkNear is the part of the way that is so short it needs no trail.
	walkNear = 5
)

// trailWalk walks a keeper and looks at the trail each frame.
type trailWalk struct {
	t      *testing.T
	g      *game
	name   string
	frames int
	gone   int     // frames with no trail
	far    int     // frames whose trail begins far from the keeper
	torn   int     // frames with a hole in it
	farOff float64 // the furthest its beginning ever was from the keeper
	reach  float64 // how far it may be: more for one who leaves the way
	since  float64 // since the goal was new
}

// look checks the trail this frame, with so many blocks still to go.
func (w *trailWalk) look(left int) {
	w.g.passQuests(walkFrame)
	if w.since += walkFrame; w.since < walkGrace || left <= walkNear {
		return
	}
	w.frames++
	there := false
	var at [][3]float64
	for _, d := range w.g.questWorldNow().trail {
		there = there || d.share > 0.3
		if d.want {
			at = append(at, d.at)
		}
	}
	if !there || len(at) == 0 {
		w.gone++
		return
	}
	p := w.g.player.Pos
	near := math.Inf(1)
	for _, s := range at {
		near = min(near, math.Hypot(s[0]-p[0], s[2]-p[2]))
	}
	w.farOff = max(w.farOff, near)
	if near > max(6, w.reach) {
		w.far++
	}
	for i := 1; i < len(at); i++ {
		if d := math.Hypot(at[i][0]-at[i-1][0], at[i][2]-at[i-1][2]); d > 3.2 {
			w.torn++
			break
		}
	}
}

// to walks the keeper along a way, with a little sway, looking where they go.
func (w *trailWalk) to(way []pathSpot) {
	g := w.g
	for i := 0; i+1 < len(way); i++ {
		a, b := way[i].middle(), way[i+1].middle()
		for s := 0.0; s < 1; s += walkFast * walkFrame {
			at := [3]float64{}
			for k := range at {
				at[k] = a[k] + (b[k]-a[k])*s
			}
			g.player.Pos = at
			g.cam.X, g.cam.Y, g.cam.Z = float32(at[0]), float32(at[1]+2.7), float32(at[2])
			w.look(len(way) - i)
		}
	}
	g.player.Pos = way[len(way)-1].middle()
}

// mark puts the gold mark somewhere, as the server does.
func (w *trailWalk) mark(q, step string, at [3]float64) {
	w.g.questHears(proto.QuestMarker{Quest: q, Step: step, Marks: [][3]float64{at}, Within: 3})
	w.since = 0
}

func (w *trailWalk) check() {
	w.t.Helper()
	w.t.Logf("%s: %d frames, %d with no trail, %d with one far off, %d with a hole; it began at most %.1f blocks away", w.name, w.frames, w.gone, w.far, w.torn, w.farOff)
	if w.frames == 0 || w.gone+w.far+w.torn > 0 {
		w.t.Errorf("%s: of %d frames %d have no trail, %d one that is far off and %d a hole in it", w.name, w.frames, w.gone, w.far, w.torn)
	}
}

// questStops gives where each step of a quest sends a keeper on the land.
func questStops(l worldgen.Land, w *world.World, id string) (steps []string, at [][3]float64) {
	b := quest.Written()
	x, y, z := l.KeepOrigin()
	hx, hz := l.Grid().Centre(hexgrid.Old.Place(me))
	home := [3]float64{math.Floor(hx) + 0.5, float64(l.Ground(int(hx), int(hz)) + 1), math.Floor(hz) + 0.5}
	place := func(p quest.Place) (out [3]float64, ok bool) {
		if p.Near != "" {
			if m, found := b.Cast.Member(p.Near); found && m.Place != nil {
				p = *m.Place
			}
		}
		switch {
		case p.At == nil:
			return out, false
		case p.In == quest.InKeep:
			out = [3]float64{float64(x) + p.At[0], float64(y) + p.At[1], float64(z) + p.At[2]}
		case p.In == quest.InHearth:
			out = [3]float64{home[0] + p.At[0], home[1] + p.At[1], home[2] + p.At[2]}
		default:
			return out, false
		}
		return pathFloor(w, out).middle(), true
	}
	q := b.Quest(id)
	for i := range q.Steps {
		s := &q.Steps[i]
		var to [3]float64
		found := false
		take := func(p quest.Place) {
			if a, ok := place(p); ok && !found {
				to, found = a, true
			}
		}
		if s.Marker != nil {
			take(*s.Marker)
		}
		if who := talkStep(objective{step: s}); who != "" {
			take(quest.Place{Near: who})
		}
		q.StepPlaces(i, take)
		if n := len(at); found && (n == 0 || dist3(at[n-1], to) > 12) {
			steps, at = append(steps, s.ID), append(at, to)
		}
	}
	return steps, at
}

// The trail is there at each step of a walk from the hearth through quests of
// every part of the Keep: over the road and the stairs, through the doors, up
// the towers and down the well, in sight of the goal and out of it.
func TestTheTrailStaysOnEveryWalk(t *testing.T) {
	if testing.Short() {
		t.Skip("long walks over the land")
	}
	w, l := buildLand(), worldgen.New(1, 2)
	for _, id := range []string{"polite_weeds", "slightly_overdue", "soup_of_the_century", "one_boot", "who_took_blankets", "statue_blinked"} {
		steps, stops := questStops(l, w, id)
		if len(stops) < 2 {
			t.Fatalf("%s: only %d places", id, len(stops))
		}
		g := fighter()
		setNow(g, 100)
		g.valley, g.land = w, l
		g.quests.book = quest.Written()
		x, z := l.Grid().Centre(hexgrid.Old.Place(me))
		g.player.Pos = [3]float64{x + 4.5, float64(l.Ground(int(x)+4, int(z)) + 1), z + 0.5}
		walk := &trailWalk{t: t, g: g, name: id}
		for i, to := range stops {
			g.quests.journal = quest.Journal{Following: id}.With(quest.Entry{ID: id, Step: steps[i]})
			walk.mark(id, steps[i], to)
			way := walkLand(w, l, g.player.Pos, to)
			if !way.whole {
				t.Fatalf("%s %s: no way there", id, steps[i])
			}
			for range int(walkGrace / walkFrame) {
				walk.look(len(way.way))
			}
			walk.to(way.way)
		}
		walk.check()
	}
}

// walkerIn is a keeper of a quest at a place of the land.
func walkerIn(t *testing.T, w *world.World, l worldgen.Land, name string, at [3]float64) *trailWalk {
	g := fighter()
	setNow(g, 100)
	g.valley, g.land = w, l
	g.quests.book = quest.Written()
	g.player.Pos = pathFloor(w, at).middle()
	g.quests.journal = quest.Journal{Following: "polite_weeds"}.With(quest.Entry{ID: "polite_weeds", Step: "moon"})
	return &trailWalk{t: t, g: g, name: name}
}

func (w *trailWalk) stand(seconds float64, left int) {
	for ; seconds > 0; seconds -= walkFrame {
		w.look(left)
	}
}

// inTheKeep gives a place in the Keep's own measure in the land's.
func inTheKeep(l worldgen.Land, at [3]float64) [3]float64 {
	x, y, z := l.KeepOrigin()
	return [3]float64{at[0] + float64(x), at[1] + float64(y), at[2] + float64(z)}
}

// Whoever goes another way than the trail is led on from where they are. A
// talk, a menu and a jump on the way take nothing away.
func TestTheTrailFollowsWhoeverStrays(t *testing.T) {
	w, l := buildLand(), worldgen.New(1, 2)
	walk := walkerIn(t, w, l, "strays", inTheKeep(l, keepDoor))
	walk.reach = 8 // they run on while the way from there is looked for
	g, goal := walk.g, pathFloor(w, inTheKeep(l, [3]float64{-157, 0, 10})).middle()
	walk.mark("polite_weeds", "moon", goal)
	walk.stand(2, 100)
	for i, by := range [][3]float64{{30, 0, 160}, {60, 0, 150}, {-30, 0, 120}, {-60, 0, 110}, {-90, 0, 60}} {
		side := pathFloor(w, inTheKeep(l, by)).middle()
		way := walkLand(w, l, g.player.Pos, side)
		if !way.whole {
			t.Fatalf("there is no way to %v", by)
		}
		switch i {
		case 0:
			g.quests.talk = &questTalk{of: proto.TalkOpened{Quest: "polite_weeds", Talk: "x"}, talk: quest.Talk{Lines: []quest.Line{{Who: "pip", Text: "Hello."}}}}
		case 1:
			g.quests.talk, g.at.menu = nil, true
		case 2:
			g.at.menu, g.rpg.open = false, rpgInventory
		case 3:
			g.rpg.open = rpgNone
		}
		walk.to(way.way)
		p := g.player.Pos
		for j := range 60 { // two jumps
			g.player.Pos[1] = p[1] + 2.6*math.Abs(math.Sin(float64(j)*math.Pi/30))
			walk.look(100)
		}
		g.player.Pos = p
	}
	walk.to(walkLand(w, l, g.player.Pos, goal).way)
	walk.check()
}

// The trail to one who runs, or walks ahead, is there all the time too, and
// ends where they are.
func TestTheTrailToOneWhoWalks(t *testing.T) {
	w, l := buildLand(), worldgen.New(1, 2)
	walk := walkerIn(t, w, l, "one who walks", inTheKeep(l, keepDoor))
	way := walkLand(w, l, walk.g.player.Pos, inTheKeep(l, [3]float64{150, 0, 50})).way
	const ahead = 25
	at := func(i float64) [3]float64 {
		n := min(int(i), len(way)-2)
		a, b, s := way[n].middle(), way[n+1].middle(), min(1, i-float64(n))
		return [3]float64{a[0] + (b[0]-a[0])*s, a[1] + (b[1]-a[1])*s, a[2] + (b[2]-a[2])*s}
	}
	mark := func(p [3]float64) {
		walk.g.questHears(proto.QuestMarker{Quest: "polite_weeds", Step: "moon", Marks: [][3]float64{p}, Within: 3})
	}
	mark(at(ahead))
	far := 0.0
	for i, tick := 0.0, 0; i < float64(len(way)-ahead-2); i, tick = i+walkFast*walkFrame, tick+1 {
		if tick%6 == 0 {
			mark(at(i + ahead)) // ten times a second, as the server does
		}
		walk.g.player.Pos = at(i)
		walk.look(ahead)
		if q := walk.g.quests.trail.path; q != nil && walk.since > walkGrace {
			far = max(far, dist3(q.way[len(q.way)-1].middle(), at(i+ahead)))
		}
	}
	walk.check()
	if far > 12 {
		t.Errorf("it ends up to %.0f blocks from them", far)
	}
	if n := len(walk.g.quests.trail.path.way); n > 2*len(way) {
		t.Errorf("it is %d blocks long, after a walk of %d", n, len(way))
	}
}

// An ember never jumps: from one frame to the next it is where it was, and
// comes and goes a little at a time.
func TestTheEmbersDoNotJump(t *testing.T) {
	w, l := buildLand(), worldgen.New(1, 2)
	walk := walkerIn(t, w, l, "embers", inTheKeep(l, keepDoor))
	g := walk.g
	goals := [][3]float64{inTheKeep(l, [3]float64{-157, 0, 10}), inTheKeep(l, [3]float64{150, 0, 50})}
	was := map[pathSpot]trailDot{}
	look := func() {
		g.passQuests(walkFrame)
		now := map[pathSpot]trailDot{}
		for _, d := range g.questWorldNow().trail {
			if o, ok := was[d.of]; ok && (dist3(o.at, d.at) > 0.6 || math.Abs(o.share-d.share) > 0.1) || !ok && d.share > 0.1 {
				t.Fatalf("an ember goes from %+v to %+v", o, d)
			}
			now[d.of] = d
		}
		for of, d := range was {
			if _, ok := now[of]; !ok && d.share > 0.1 {
				t.Fatalf("an ember is gone at once: %+v", d)
			}
		}
		was = now
	}
	for i := range 600 {
		walk.mark("polite_weeds", "moon", goals[i/200%2])
		g.player.Pos[2] -= 0.05 * float64(i%40/20*2-1)
		look()
	}
	if len(was) == 0 {
		t.Fatal("no embers")
	}
}

// A door that is shut at the end of the way has the trail up to it, and
// through it once it is open.
func TestTheTrailGoesOnThroughADoorThatOpens(t *testing.T) {
	g, _ := questGame(t)
	g.valley = roomWithDoor()
	door := func(b world.BlockID) {
		for z := 30; z <= 32; z++ {
			for y := 11; y < 20; y++ {
				g.valley.Set(20, y, z, b)
			}
		}
	}
	door(world.Stone)
	g.player.Pos = [3]float64{16.5, 11, 31.5}
	goal := [3]float64{31.5, 11, 31.5}
	g.questHears(proto.QuestMarker{Quest: "late_book", Step: "hear", Marks: [][3]float64{goal}})
	pass := func() {
		for range 400 {
			g.passTrail(0.02)
		}
	}
	pass()
	q := g.quests.trail.path
	if q == nil || q.whole || !q.leads(goal) {
		t.Fatalf("to the shut door: %+v", q)
	}
	door(world.Air)
	if pass(); !g.quests.trail.path.whole {
		t.Error("the door is open, and the trail ends before it")
	}
	// Built over, it goes another way or stays, and never vanishes.
	door(world.Stone)
	if pass(); !g.quests.trail.on || len(g.questWorldNow().trail) == 0 {
		t.Error("the trail is gone")
	}
}

// With the game's own server the trail is there in the lessons and in the
// other worlds of quests: to every mark the server gives there, all the way.
func TestTheTrailIsInTheWorldsOfQuests(t *testing.T) {
	if testing.Short() {
		t.Skip("a server for each")
	}
	quests, step, y, welcome, key := startQuest, startQuestStep, startY, startAtWelcome, localKey
	defer func() { startQuest, startQuestStep, startY, startAtWelcome, localKey = quests, step, y, welcome, key }()
	for _, c := range []struct {
		quest string
		step  int
	}{{"small_fire", 4}, {"better_together", 2}, {"house_went_boo", 4}, {"careful_scratches", 5}} {
		t.Run(fmt.Sprintf("%s_%d", c.quest, c.step), func(t *testing.T) {
			startQuest, startQuestStep, startY, startAtWelcome = c.quest, c.step, math.NaN(), true
			link, w, valley, early, err := enter(3, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer link.Close()
			g := &game{link: link, valley: valley, land: worldgen.Fresh(w.Seed, w.Players)}
			g.player.Pos = w.At
			g.hear(early)
			// It ends as soon as they are there. A busy computer needs over 10 s.
			for i := 0; i < 4800 && (g.at.realm == proto.Land || g.busy() || len(g.quests.marker.Marks) == 0); i++ {
				time.Sleep(25 * time.Millisecond)
				g.hear(link.Events())
			}
			if g.at.realm == proto.Land || g.busy() || len(g.quests.marker.Marks) == 0 {
				t.Fatalf("in world %d, busy %v, marks %v", g.at.realm, g.busy(), g.quests.marker)
			}
			walk := &trailWalk{t: t, g: g, name: c.quest}
			g.passTrail(0)
			goal := g.quests.trail.goal
			way := startPath(g.valley, g.trailFrom(), goal)
			for !way.done {
				way.search(g.valley, pathMost)
			}
			t.Logf("world %d: %d blocks to go, whole %v", g.at.realm, len(way.way), way.whole)
			if !way.whole || len(way.way) <= walkNear {
				t.Fatal("nothing to walk to")
			}
			walk.stand(walkGrace, len(way.way))
			walk.to(way.way)
			walk.check()
		})
	}
}
