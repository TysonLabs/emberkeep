package main

import (
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// asWide measures words with no graphics card: a little wider than the
// game's own faces.
func asWide(s string, size ui.Size, _ ui.Face) float32 {
	return float32(len([]rune(s))) * float32(size) * 0.56
}

// trackScreens are the screens the tracker must fit, in design units: 1280x720,
// 1920x1080 at the largest text, ultrawide, and the smallest window.
var trackScreens = [][2]float32{{1280, 720}, {1920 / 1.75, 1080 / 1.75}, {1720, 720}, {3440 / 2.25, 1440 / 2.25}, {1024, 600}}

func rectsMeet(a, b ui.Rect) bool {
	return a.W > 0 && a.H > 0 && b.W > 0 && b.H > 0 && a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// Whatever a step shows, the quest line is two lines at most and stays clear of
// all else, with what is under it one under the other, on every screen.
func TestTheTrackerFitsEveryStep(t *testing.T) {
	for _, q := range quest.Written().Quests {
		for i := range q.Steps {
			g := inWritten(quest.Entry{ID: q.ID, Step: q.Steps[i].ID, Count: 1})
			g.mode = fighting
			g.quests.doneLeft = 0
			g.party.Members = []proto.PartyKeeper{{Who: me}, {Who: 2}, {Who: 3}, {Who: 4}}
			for _, full := range []bool{false, true} {
				if full { // all at once
					if len(q.Props) > 0 {
						g.quests.props = map[questThing]proto.QuestProp{{q.ID, q.Props[0].ID, 1}: {Quest: q.ID, Prop: q.Props[0].ID, Spot: 1, State: proto.PropCarried, Who: me}}
					}
					g.giveHint(q.Steps[i].Hints.Show+" "+q.Steps[i].Hints.Nudge, "")
					g.addNews(q, "New quest!")
					g.addNews(q, "Somebody with a long name is on it too!")
				}
				for _, s := range trackScreens {
					w, h := s[0], s[1]
					what := fmt.Sprintf("%s %s, all %v, on %.0fx%.0f", q.ID, q.Steps[i].ID, full, w, h)
					p := g.planTrackerIn(w, h, asWide)
					if !p.on || p.main.H == 0 {
						t.Fatalf("%s: no objective", what)
					}
					last := p.main
					for _, r := range []ui.Rect{p.edge, p.build, p.hand, p.look, p.hint, p.news} {
						if r.H == 0 {
							continue
						}
						if r.Y < last.Y+last.H || r.Y+r.H > p.r.Y+p.r.H {
							t.Errorf("%s: a part at %+v is on another, or outside %+v", what, r, p.r)
						}
						last = r
					}
					if p.r.X < 0 || p.r.X+p.r.W > w || len(p.lines) > 2 {
						t.Errorf("%s: it is at %+v, with %d lines", what, p.r, len(p.lines))
					}
					row := ui.FightRow(6, w, h)
					party := ui.Rect{X: hudMargin, Y: hudMargin, W: friendWide, H: partyBannerTall + 3*friendRowTall}
					others := map[string]ui.Rect{"the party": party,
						"the bar": ui.FightBand(6, w, h), "the build bar": ui.BarPanel(barCells, w, h), "the last slot": row[len(row)-1]}
					for _, m := range []mode{fighting, building} {
						for n, b := range microBoxes(m, w, h) {
							others[fmt.Sprintf("button %d in mode %d", n, m)] = b
						}
					}
					for name, r := range others {
						if rectsMeet(p.r, r) {
							t.Errorf("%s: %+v is over %s, %+v", what, p.r, name, r)
						}
					}
				}
			}
		}
	}
}

// Under a talk it is one line, and no talk of the game reaches it.
func TestATalkLeavesTheTrackerFree(t *testing.T) {
	for _, q := range quest.Written().Quests {
		for i := range q.Steps {
			for _, talk := range q.Talks {
				g := inWritten(quest.Entry{ID: q.ID, Step: q.Steps[i].ID})
				g.quests.doneLeft = 0
				g.giveHint("A hint that waits.", "")
				g.quests.talk = &questTalk{of: proto.TalkOpened{Quest: q.ID, Talk: talk.ID}, talk: talk}
				for _, s := range trackScreens[:4] {
					p := g.planTrackerIn(s[0], s[1], asWide)
					if p.hint.H > 0 || p.main.H == 0 {
						t.Fatalf("%s %s: in a talk it shows %+v", q.ID, q.Steps[i].ID, p)
					}
					room := min(talkWide, s[0]-2*hudMargin) - 3*talkPad - talkFace
					for _, l := range talk.Lines {
						lines := len(ui.Wrap(l.Text, room, func(t string) float32 { return asWide(t, ui.Heading, ui.Strong) }))
						buttons, widest := max(2, len(talk.Choices)), float32(0)
						for _, c := range talk.Choices {
							widest = max(widest, asWide(c.Text, ui.Body, ui.Strong)+60)
						}
						if at := planTalk(s[0], s[1], lines, buttons, len(talk.Choices) > 0, widest); rectsMeet(at.panel, p.r) {
							t.Errorf("%s %s on %v: the talk %s at %+v is over the tracker at %+v", q.ID, q.Steps[i].ID, s, talk.ID, at.panel, p.r)
						}
					}
				}
			}
		}
	}
}

// It says "look here" once for each new thing, and is still after that.
func TestTheTrackerSaysLookHereOnce(t *testing.T) {
	g := inWritten(quest.Entry{ID: "polite_weeds", Step: "moon"})
	pass := func(s float64) {
		for ; s > 0; s -= 0.1 {
			g.passTracker(0.1)
		}
	}
	calm := func(what string) {
		t.Helper()
		pass(questLookTime + 0.2)
		if g.quests.tracked.lookFor > 0 {
			t.Errorf("%s: it does not stop", what)
		}
	}
	news := func(what string) {
		t.Helper()
		if pass(0.1); g.quests.tracked.lookFor == 0 {
			t.Errorf("%s: nobody is told to look", what)
		}
		calm(what)
	}
	news("the first objective")
	g.hear([]proto.Event{proto.QuestNote{Note: proto.NoteQuestNudge, Quest: "polite_weeds", Step: "moon"}})
	if g.quests.tracked.hint == "" || len(g.quests.bubbles) > 0 {
		t.Fatal("Pip's hint is not in the tracker alone")
	}
	news("a hint")
	pass(20)
	if g.quests.tracked.hint != "" || g.quests.tracked.lookFor > 0 {
		t.Error("the hint does not go by itself, in peace")
	}
	g.quests.props = map[questThing]proto.QuestProp{{"polite_weeds", "moon_flower", 1}: {Quest: "polite_weeds", Prop: "moon_flower", Spot: 1, State: proto.PropCarried, Who: me}}
	if _, _, ok := g.carried(); ok {
		news("a thing in hand")
	}
	toasts := len(g.gear.toasts)
	g.hear([]proto.Event{proto.QuestNote{Note: proto.NoteQuestTaken, Quest: "late_book"}})
	if len(g.gear.toasts) != toasts || len(g.quests.tracked.news) != 1 {
		t.Error("the news of a quest is not in the tracker")
	}
	news("a new quest")
	g.lineBegins(quest.Line{Picture: "red_thread"}, -1, 1)
	news("a small picture")
	if g.planTrackerIn(1280, 720, asWide).edge.H == 0 {
		t.Error("the picture has no place")
	}
}

// The key turns the trail off and on, it is kept with the settings, and only
// the embers go: the pin still leads.
func TestTheTrailIsSwitchedAndKept(t *testing.T) {
	g, _ := questGame(t)
	g.keepAt = filepath.Join(t.TempDir(), settingsFile)
	g.valley = roomWithDoor()
	g.player.Pos = [3]float64{5.5, 11, 5.5}
	g.cam.X, g.cam.Y, g.cam.Z = 5.5, 13.7, 5.5
	g.hear([]proto.Event{proto.QuestMarker{Quest: "late_book", Step: "hear", Marks: [][3]float64{{45.5, 11, 35.5}}}})
	pass := func() (embers int) {
		for range 60 {
			g.passTrail(0.05)
		}
		return len(g.questWorldNow().trail)
	}
	if pass() == 0 {
		t.Fatal("no trail")
	}
	g.pressTrail()
	if n := pass(); n != 0 || !loadSettings(g.keepAt).NoTrail {
		t.Errorf("off: %d embers, kept %v", n, loadSettings(g.keepAt).NoTrail)
	}
	if _, way, ok := g.pinTo(); !ok || !way {
		t.Error("the pin does not lead any more")
	}
	g.pressTrail()
	if pass() == 0 || loadSettings(g.keepAt).NoTrail {
		t.Error("it does not come back")
	}
	if b, _ := json.Marshal(settings{}); slices.Contains([]string{string(b)}, "quest_trail_off") {
		t.Error("a new player's file has it")
	}
}

// A quest that is not tracked has no pin and no trail, only a star over the
// one who gave it; F by them tracks it again.
func TestAnUntrackedQuestHasOnlyAStar(t *testing.T) {
	g, asked := questGame(t)
	g.progress.Character = progress.New()
	x, z := g.land.Grid().Centre(hexgrid.Old.Place(me))
	g.player.Pos = [3]float64{x, 8, z}
	g.valley = new(world.World)
	g.cam.X, g.cam.Y, g.cam.Z = float32(x), 10.7, float32(z)
	q := g.quests.book.Quest("late_book")
	g.castAt(proto.CastAt{Who: q.Giver, Shown: true, Awake: true, Pos: [3]float64{x + 5, 8, z}})
	e := on(q.ID, q.Steps[0].ID, 0)
	g.hear([]proto.Event{following("", e)})
	g.passTrail(1)
	tr := &g.quests.trail
	if tr.on || len(tr.stars) != 1 || !tr.stars[0].seen {
		t.Fatalf("not tracked: on %v, stars %+v", tr.on, tr.stars)
	}
	if _, _, ok := g.pinTo(); ok || g.planTrackerIn(1280, 720, asWide).r.H != 0 {
		t.Error("it has a pin, or is in the tracker")
	}
	if !g.useQuest() || len(*asked) == 0 || (*asked)[len(*asked)-1] != (proto.QuestAct{Act: proto.QuestFollow, Quest: q.ID}) {
		t.Errorf("F by the giver asks %+v", *asked)
	}
	g.track(q.ID, false)
	if (*asked)[len(*asked)-1] != (proto.QuestAct{Act: proto.QuestFollow}) {
		t.Error("the switch does not follow none")
	}
	g.hear([]proto.Event{following(q.ID, e)})
	if g.passTrail(1); len(tr.stars) != 0 {
		t.Error("a tracked quest has the star too")
	}
}

// The line says what to do and how much of it is done, at the top right, and a
// quest that only waits is there too.
func TestTheQuestLineCounts(t *testing.T) {
	g := inWritten(quest.Entry{ID: "playhouse_please", Step: "playhouse", Count: 1})
	p := g.planTrackerIn(1280, 720, asWide)
	if p.main.X+p.main.W != 1280-hudMargin || p.main.Y != hudMargin {
		t.Errorf("the line is at %+v", p.main)
	}
	want := fmt.Sprintf("%s · %d / %d", strings.TrimSuffix(p.o.step.Objective, "."), p.o.count, p.o.of)
	if got := strings.Join(p.lines, " ") + questDivide + p.count; p.o.of < 2 || strings.Join(strings.Fields(got), " ") != want {
		t.Errorf("the line says %q, want %q", got, want)
	}
}

// While a boss's bar shows the line is under it.
func TestTheQuestLineIsUnderABossBar(t *testing.T) {
	g := inWritten(quest.Entry{ID: "playhouse_please", Step: "playhouse", Count: 1})
	g.dungeon = &delving{boss: &bossShown{id: 7}}
	g.things = map[int]*seen{7: {beast: &beast{}}}
	if p := g.planTrackerIn(1024, 600, asWide); p.main.H == 0 || p.main.Y < bossBarDrop {
		t.Errorf("the line is at %+v", p.main)
	}
}

// A pin low on the screen stands over the bar, the health and the buttons, and
// one clear of them stays on its place.
func TestAPinIsNeverOverTheFootOfTheHUD(t *testing.T) {
	for _, m := range []mode{fighting, building} {
		for _, size := range hudScreens {
			g := &game{mode: m}
			w, h := size[0], size[1]
			boxes := g.footBoxes(w, h)
			for x := float32(pinRoom); x <= w-pinRoom; x += 20 {
				y := pinOver(x, h-40, boxes)
				pin := ui.Rect{X: x - pinSide/2, Y: y - pinSide - 14, W: pinSide, H: pinSide + 14}
				for _, b := range boxes {
					if pin.X < b.X+b.W && b.X < pin.X+pin.W && pin.Y+pin.H > b.Y {
						t.Fatalf("mode %v, %v: a pin at %+v is over %+v", m, size, pin, b)
					}
				}
			}
			if y := pinOver(w/2, h/2, boxes); y != h/2 {
				t.Errorf("mode %v, %v: a pin in the middle went to %v", m, size, y)
			}
		}
	}
}

// A pin at the edge of the screen is over nothing at the foot either, with its
// point: when the way is behind and below, it stood behind the prompt.
func TestAnEdgePinIsNeverOverTheFootOfTheHUD(t *testing.T) {
	for _, m := range []mode{fighting, building} {
		for _, size := range hudScreens {
			g := &game{mode: m}
			w, h := size[0], size[1]
			boxes := g.footBoxes(w, h)
			for a := 0.0; a < 2*math.Pi; a += 0.05 {
				p := placePin(w/2, h/2, w, h, -10, 30*math.Cos(a), 30*math.Sin(a))
				p.y = edgePinOver(p, boxes)
				tip := pinPoint(p.dx, p.dy) + 4
				for _, b := range boxes {
					if x, y := p.x+p.dx*tip, p.y+p.dy*tip; b.Has(x, y) || b.Has(p.x, p.y+pinSide/2) {
						t.Fatalf("mode %v, %v: the edge pin %+v is over %+v", m, size, p, b)
					}
				}
			}
		}
	}
}

// Every other open step can be reached in the quest book, however low the
// screen: The Lullaby opens six at once.
func TestTheWheelReachesEveryOpenStep(t *testing.T) {
	for _, tall := range []float32{20, 105, 400} {
		seen := map[int]bool{}
		for turn := range 8 {
			from, to := alsoShown(5, tall, turn)
			if from >= to || to > 5 {
				t.Fatalf("%v high, turn %d: %d to %d", tall, turn, from, to)
			}
			for i := from; i < to; i++ {
				seen[i] = true
			}
		}
		if len(seen) != 5 {
			t.Errorf("%v high: only %d of 5 can be seen", tall, len(seen))
		}
	}
}
