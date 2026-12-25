package main

import (
	"math"
	"os"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// inWritten gives a game with every written quest, on a step of one.
func inWritten(e quest.Entry) *game {
	g := fighter()
	setNow(g, 100)
	g.quests.book = quest.Written()
	g.hear([]proto.Event{following(e.ID, e)})
	return g
}

// All steps of a group are open at once: F serves the things of each, and
// the one that is done has its tick while the rest stay.
func TestStepsInAnyOrderAreAllThere(t *testing.T) {
	const id = "forgotten_song"
	g := inWritten(quest.Entry{ID: id, Step: "low_note"})
	ids := func() (out []string) {
		o, _ := g.objective()
		for _, s := range g.openSteps(o) {
			out = append(out, s.ID)
		}
		return out
	}
	q := g.quests.book.Quest(id)
	var want []string
	for _, i := range q.Opened(quest.Entry{ID: id, Step: "low_note"}) {
		want = append(want, q.Steps[i].ID)
	}
	if got := ids(); !slices.Equal(got, want) || len(got) < 2 {
		t.Fatalf("open are %v, want %v", got, want)
	}
	// The line has one of them, and the quest book the rest.
	if p := g.planTrackerIn(1280, 720, asWide); !p.on || p.o.step.ID != want[0] {
		t.Errorf("the line has %q", p.o.step.ID)
	}
	// The mouse belongs to the second of them.
	p := g.player.Pos
	g.hear([]proto.Event{proto.QuestProp{Quest: id, Prop: "rag_mouse", Spot: 1, State: proto.PropHere, Pos: [3]float64{p[0] + 1, p[1], p[2]}}})
	if h, ok := g.questHere(); !ok || len(h.ask) != 1 || h.ask[0].(proto.PropAct).Prop != "rag_mouse" {
		t.Errorf("beside the mouse: %+v %v", h, ok)
	}
	g.hear([]proto.Event{following(id, quest.Entry{ID: id, Step: "low_note", Did: []string{"lost_toy"}})})
	if g.quests.doneLeft == 0 || g.quests.done.step == nil || g.quests.done.step.ID != "lost_toy" {
		t.Errorf("the tick is of %+v", g.quests.done.step)
	}
	if o, _ := g.objective(); o.step.ID != "low_note" || slices.Contains(ids(), "lost_toy") || !slices.Contains(ids(), "high_note") {
		t.Errorf("then open are %v", ids())
	}
}

// A step everybody hears of: its line and its ring of light as it is done,
// neither for one who comes later, and its sound for good for both.
func TestEverybodyIsTold(t *testing.T) {
	const bell = "keep.bell"
	b := quest.Written()
	var told proto.QuestTold
	for _, q := range b.Quests {
		for i := range q.Steps {
			if q.Steps[i].TellAll {
				told = proto.QuestTold{Who: 2, Quest: q.ID, Step: q.Steps[i].ID}
			}
		}
	}
	for _, at := range []float64{0, 5} {
		g := inWritten(quest.Entry{ID: told.Quest, Step: told.Step})
		listening(t, g)
		if !g.stillMute(bell) || g.stillMute("keep.fountain") {
			t.Fatal("the bell is heard before it has its song back")
		}
		g.said = ""
		e := told
		e.At = at
		g.quests.age = 10
		g.hear([]proto.Event{e})
		g.quests.age = 12
		_, wide, share := g.quests.ringNow()
		if g.stillMute(bell) {
			t.Error("the bell is still not heard")
		}
		if shown := g.said != "" && wide > 0 && share > 0; shown != (at > 0) {
			t.Errorf("told at %v: %q, a ring %v wide", at, g.said, wide)
		}
		g.quests.age += ringTime
		if _, _, share := g.quests.ringNow(); share != 0 {
			t.Error("the ring stays")
		}
	}
	// A game without the quest has its bell.
	g := inWritten(quest.Entry{ID: told.Quest, Step: told.Step})
	without := *quest.Built()
	without.Quests = slices.DeleteFunc(slices.Clone(without.Quests), func(q *quest.Quest) bool { return q.ID == told.Quest })
	g.quests.book = &without
	if g.stillMute(bell) {
		t.Error("the bell is mute, and no quest gives it back")
	}
}

// Every lasting thing a quest of the game gives has its words, and shows: a piece
// that is there, a door on the map, or a sound.
func TestEveryLastingThingShows(t *testing.T) {
	defer func(was float64) { fixedHour = was }(fixedHour)
	for _, q := range quest.Built().Quests {
		for _, id := range q.Rewards.Opens {
			if !slices.Contains(quest.Lasting, id) {
				t.Errorf("%s gives %s, which is not in quest.Lasting", q.ID, id)
			}
			if _, ok := opensWords[id]; !ok {
				t.Errorf("%s has no words", id)
			}
		}
	}
	show := func(id string, cam [3]float64, hour float64) questShown {
		g := inWritten(quest.Entry{ID: "small_fire", Done: true})
		if id != "" {
			g.quests.journal.Opens = []string{id}
		}
		fixedHour = hour
		g.cam.X, g.cam.Z = float32(cam[0]), float32(cam[2])
		g.player.Pos = cam
		var out questShown
		g.addLasting(&out)
		return out
	}
	g := fighter()
	hx, hz := g.land.Grid().Centre(hexgrid.Old.Place(me))
	x, y, z := g.land.KeepOrigin()
	home, yard := [3]float64{hx, 11, hz}, [3]float64{float64(x) + 90, float64(y), float64(z) + 120}
	window := [3]float64{float64(x) - 83, float64(y), float64(z) + 160}
	for _, at := range [][3]float64{home, yard, window} {
		if s := show("", at, 23); len(s.pieces)+len(s.lasting.posts)+len(s.lasting.stars) > 0 || s.lasting.shadows {
			t.Errorf("with nothing opened there is %+v", s)
		}
	}
	if s := show(houseBell, home, 12); len(s.pieces) != 1 || len(s.lasting.posts) != 2 {
		t.Errorf("the bell is %+v", s)
	}
	if s := show(houseBell, yard, 12); len(s.pieces) != 0 {
		t.Error("the bell is in the Keep")
	}
	if day, night := show(starMap, home, 12), show(starMap, home, 23); len(day.pieces) != 1 || len(day.lasting.stars) != 0 || len(night.lasting.stars) == 0 {
		t.Errorf("the star map is %+v by day and %+v at night", day, night)
	}
	if s := show(teapotFamily, yard, 12); len(s.pieces) != len(teapotFolk) || len(s.bodies) != 1 {
		t.Errorf("the family is %+v in %+v", s.pieces, s.bodies)
	}
	if show(twoShadows, window, 12).lasting.shadows || !show(twoShadows, window, 23).lasting.shadows {
		t.Error("the shadows are not there at night alone")
	}
	for _, s := range []questShown{show(houseBell, home, 12), show(starMap, home, 12), show(teapotFamily, yard, 12)} {
		for _, p := range s.pieces {
			if _, err := os.Stat("../../data/pieces/" + p.name + ".json"); err != nil {
				t.Error(err)
			}
		}
	}
	// A key's door on the map is where the Keep has it.
	for _, r := range keep.MustShipped().Secrets.Rooms {
		id := mapKey + r.Key
		if r.Key == "" || !slices.Contains(quest.Lasting, id) {
			continue
		}
		g.quests.journal.Opens = []string{id}
		d := g.mapDoors()
		if len(d) != 1 || math.Hypot(d[0].x-float64(x+r.At[0]), d[0].z-float64(z+r.At[1])) > 6 {
			t.Errorf("%s is on the map at %+v", r.Name, d)
		}
	}
}

// The bells by the hearth ring their three notes for one who walks past, once
// until they have left, and the wind on the Causeway speaks to who has it.
func TestTheLastingThingsAreHeard(t *testing.T) {
	g := inWritten(quest.Entry{ID: "small_fire", Done: true})
	g.quests.journal.Opens = []string{houseBell, psstWind}
	h, frame := listening(t, g)
	hx, hz := g.land.Grid().Centre(hexgrid.Old.Place(me))
	g.cam.X, g.cam.Z = float32(hx), float32(hz)
	notes := func() (n int) {
		h.cues = nil
		for range 60 * 4 {
			frame(1.0 / 60)
		}
		for _, c := range h.cues {
			if slices.Contains(bellNotes[:], c.Event) {
				n++
			}
		}
		return n
	}
	far, near := [3]float64{hx - 9, 11, hz + 6}, [3]float64{hx + bellAt[0] + 1.7, 11, hz + bellAt[1]}
	for i, c := range []struct {
		at   [3]float64
		want int
	}{{far, 0}, {near, 3}, {near, 0}, {far, 0}, {near, 3}} {
		g.player.Pos = c.at
		if n := notes(); n != c.want {
			t.Errorf("%d: %d notes, want %d", i, n, c.want)
		}
	}
	at, _ := g.keepSpot(&psstAt)
	g.player.Pos = [3]float64{at[0], at[1], at[2] + 60}
	frame(0.1)
	g.said = ""
	g.player.Pos = at
	if frame(0.1); g.said != "Psst." {
		t.Errorf("the wind says %q", g.said)
	}
	g.said = ""
	if frame(0.1); g.said != "" {
		t.Error("the wind does not stop")
	}
}

// At supper the one who comes to the table arrives and sits, whoever it is,
// and a set piece has its own time of day.
func TestWhoeverComesToSupperSits(t *testing.T) {
	g := inWritten(quest.Entry{ID: "forgotten_song", Step: "seat"})
	g.at.realm, g.at.scene, g.entered, g.quests.entered = proto.Scene, "hall_supper", 2, 2
	g.quests.came, g.quests.age = 5, 8
	g.castAt(proto.CastAt{Who: "bell_ringer", Shown: true, Awake: true, Pos: [3]float64{40, 4, 26}, Clip: castmodel.Stand})
	who := &g.folk[0]
	if !who.Comes || who.Rest != castmodel.Stand {
		t.Errorf("they are %+v", who)
	}
	g.quests.age += arriveSits
	if g.castSits(); who.Rest != castmodel.Sit {
		t.Error("they do not sit down")
	}
	if h := g.hour(); h != otherWorldHour {
		t.Errorf("supper is at %v", h)
	}
	g.at.scene = "moved_the_moon"
	if h := g.hour(); h != *g.quests.book.Stage("moved_the_moon").Hour || !g.night() {
		t.Errorf("the stars are out at %v", h)
	}
}
