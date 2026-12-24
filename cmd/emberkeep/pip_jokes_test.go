package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/jokebook"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
)

// jokeGame is a keeper who knows Pip, out on the land at noon, and what the
// game asks the server.
type jokeGame struct {
	*game
	at    float64
	asked int
	near  []*wildlife.Animal
	// told is each joke as it began, and when.
	told  []string
	when  []float64
	lines []string // what was on the screen, line by line
}

func newJokeGame(t *testing.T) *jokeGame {
	t.Helper()
	old := fixedHour
	fixedHour = 12
	t.Cleanup(func() { fixedHour = old })
	g := &jokeGame{game: fighter()}
	g.link = linkFunc(func(proto.Request) { g.asked++ })
	g.clock_(1000)
	g.game.at.realm = proto.Land
	g.vitals = vitals{health: playerMost, most: playerMost}
	g.player.Pos = [3]float64{4000, 11, 4000} // far from any hearth
	g.player.OnGround = true
	g.progress.Character = progress.New()
	g.levels.seen = true
	g.hear([]proto.Event{proto.Journal{Journal: quest.Journal{KnowsAll: true}}})
	g.jokes.pick = func(n int) int { return 0 }
	g.asked = 0
	return g
}

func (g *jokeGame) clock_(t float64) { g.at = t; setNow(g.game, t) }

// play lets seconds pass, and the keeper walks so that nobody waits.
func (g *jokeGame) play(seconds float64) {
	const dt = 0.1
	for end := g.at + seconds; g.at < end-dt/2; {
		g.clock_(g.at + dt)
		g.player.Pos[0] += dt
		for _, th := range g.things {
			th.pos, th.struck = g.player.Pos, th.struck+dt
		}
		g.passQuests(dt)
		was := g.jokes.on
		g.passJokes(g.near)
		if on := g.jokes.on; on != nil && on != was {
			g.told, g.when = append(g.told, on.ID), append(g.when, g.at)
		}
		if b := g.quests.bubbles; len(b) > 0 && !b[0].waiting() && (len(g.lines) == 0 || g.lines[len(g.lines)-1] != b[0].lines[0]) {
			g.lines = append(g.lines, b[0].lines[0])
		}
	}
}

func (g *jokeGame) group(when, of string) []string {
	var ids []string
	for _, j := range jokebook.Built().Group(when, of).Jokes {
		ids = append(ids, j.ID)
	}
	return ids
}

func TestPipTellsOneEveryMinuteOrSo(t *testing.T) {
	g := newJokeGame(t)
	g.play(1800)
	if n := len(g.told); n < 16 || n > 30 {
		t.Fatalf("in half an hour of calm he told %d", n)
	}
	for i := 1; i < len(g.when); i++ {
		// From the end of one, which takes up to half a minute to tell.
		if gap := g.when[i] - g.when[i-1]; i > 1 && (gap < 60 || gap > 125) {
			t.Errorf("%s came %.0f s after %s", g.told[i], gap, g.told[i-1])
		}
	}
	if g.asked != 0 {
		t.Errorf("the server was told %d things", g.asked)
	}
	seen := map[string]bool{}
	for _, id := range g.told {
		if seen[id] {
			t.Errorf("%s was told twice", id)
		}
		seen[id] = true
	}

	some := newJokeGame(t)
	some.setJokes(1)
	some.play(1800)
	if n := len(some.told); n < 5 || n > 11 {
		t.Errorf("at Some he told %d in half an hour", n)
	}
	off := newJokeGame(t)
	off.setJokes(jokesOff)
	off.play(1800)
	if len(off.told) != 0 {
		t.Errorf("turned off, he told %v", off.told)
	}
}

func TestARiddleShowsItsQuestionThenItsAnswer(t *testing.T) {
	g := newJokeGame(t)
	j, _ := jokebook.Built().Joke("riddle_stick")
	g.tellJoke(j, 0)
	g.play(bubbleTime(j.Text) + 0.5)
	if b := g.quests.bubbles; len(b) != 1 || !b[0].waiting() || len(g.lines) != 1 || g.speaks("pip") {
		t.Fatalf("there is no pause after the question: %v", g.lines)
	}
	g.play(jokebook.Pause + 0.5)
	if len(g.lines) != 2 || g.lines[0] != j.Text || g.lines[1] != j.Answer {
		t.Fatalf("it was told as %q", g.lines)
	}
	if g.jokes.told[j.ID] {
		t.Error("it is told before the answer was read")
	}
	g.play(1 + bubbleTime(j.Answer))
	if len(g.quests.bubbles) != 0 || !g.jokes.told[j.ID] {
		t.Errorf("after it: %d bubbles, told %v", len(g.quests.bubbles), g.jokes.told)
	}
}

// Each of these stops one that has begun, at once, and none begins in it.
func TestPipIsQuietWhenSomethingMatters(t *testing.T) {
	beast := func(g *jokeGame) *seen {
		return &seen{pos: g.player.Pos, health: 10, most: 10, struck: neverHit, beast: &beast{shown: g.player.Pos}}
	}
	for _, c := range []struct {
		name string
		is   func(g *jokeGame)
	}{
		{"a fight", func(g *jokeGame) {
			g.things = map[int]*seen{7: beast(g)}
			g.things[7].struck = -1e6 // blow on blow
		}},
		{"a creature that winds up", func(g *jokeGame) {
			g.things = map[int]*seen{7: beast(g)}
			g.things[7].beast.wind = &attacking{start: 1e9}
		}},
		{"a dungeon", func(g *jokeGame) { g.dungeon = &delving{} }},
		{"a talk", func(g *jokeGame) { g.openWake(wakeHello) }},
		{"a scene's world", func(g *jokeGame) { g.game.at.realm = proto.Scene }},
		{"a scene on the land", func(g *jokeGame) {
			g.quests.book = quest.Written()
			for _, q := range g.quests.book.Quests {
				for _, s := range q.Steps {
					if s.Scene != nil {
						g.quests.journal = quest.Journal{Following: q.ID}.With(on(q.ID, s.ID, 0))
						g.quests.stepAge = 1e6
						g.quests.film = worldFilm{q.ID, s.Scene.ID, -1e9, 1e9}
						return
					}
				}
			}
		}},
		{"a menu", func(g *jokeGame) { g.menu.open = true }},
		{"the wheel of Echoes", func(g *jokeGame) { g.echoes.wheel = true }},
		{"a reward", func(g *jokeGame) { g.quests.rewards = []proto.QuestReward{{Quest: "small_fire"}} }},
		{"tiptoe", func(g *jokeGame) { g.quests.tiptoe.on = true }},
		{"the giant's help", func(g *jokeGame) { g.giant.said = &proto.OldKeeper{} }},
		{"flying", func(g *jokeGame) { g.flying = true }},
		{"nobody has met him", func(g *jokeGame) {
			g.quests.journal = quest.Journal{}
			g.progress.Character = progress.Newcomer()
		}},
		{"he is turned off", func(g *jokeGame) { g.setJokes(jokesOff) }},
	} {
		g := newJokeGame(t)
		g.play(4)
		j, _ := jokebook.Built().Joke("riddle_stick")
		g.tellJoke(j, 0)
		g.play(1)
		if len(g.quests.bubbles) != 1 {
			t.Fatalf("%s: there is no joke to stop", c.name)
		}
		c.is(g)
		g.passJokes(nil)
		if slices.ContainsFunc(g.quests.bubbles, questBubble.joke) || g.jokes.on != nil {
			t.Errorf("%s: he talks on", c.name)
		}
		if g.jokes.told[j.ID] {
			t.Errorf("%s: a joke nobody heard the end of is told", c.name)
		}
		if g.told = nil; c.name == "tiptoe" {
			continue // passQuests asks the step whether it is one
		}
		g.play(200)
		if len(g.told) != 0 {
			t.Errorf("%s: he begins %v", c.name, g.told)
		}
	}
}

// The hint in the tracker is Pip's own word: a joke stops for it, and none
// comes on top of it.
func TestNoJokeOverTheHintInTheTracker(t *testing.T) {
	g := newJokeGame(t)
	g.play(4)
	j, _ := jokebook.Built().Joke("riddle_stick")
	g.tellJoke(j, 0)
	g.giveHint("Look behind the bush!", "")
	g.quests.tracked.hintFor = 1000
	g.passJokes(nil)
	if b := g.quests.bubbles; len(b) != 0 {
		t.Fatalf("the joke goes on over the hint: %+v", b)
	}
	g.told, g.jokes.due, g.jokes.ended = nil, 0, 0
	g.jokeNews(jokebook.Treasure, 1000)
	g.play(20)
	if g.quests.tracked.hint == "" {
		t.Fatal("the hint went by itself")
	}
	if len(g.told) != 0 {
		t.Error("he tells one on top of his hint")
	}
	g.quests.tracked.hint = ""
	g.play(jokeHush + jokeAfter + 5)
	if len(g.told) == 0 {
		t.Error("he tells none after the hint is gone")
	}
}

func TestAHintAndAnObjectiveGoFirst(t *testing.T) {
	g := newJokeGame(t)
	g.play(4)
	j, _ := jokebook.Built().Joke("riddle_stick")
	g.tellJoke(j, 0)
	g.quests.bubbles = append(g.quests.bubbles, questBubble{who: "pip", lines: []string{"Look behind the bush!"}})
	g.passJokes(nil)
	if b := g.quests.bubbles; len(b) != 1 || b[0].lines[0] != "Look behind the bush!" {
		t.Fatalf("the hint waits for a joke: %+v", b)
	}
	g.jokes.due = 0
	g.told = nil
	g.jokeNews(jokebook.Treasure, 1000)
	g.jokes.ended = 0
	hint := bubbleTime("Look behind the bush!")
	g.play(hint + jokeHush - 0.5)
	if len(g.told) != 0 {
		t.Error("he tells one on top of a hint")
	}

	g = newJokeGame(t)
	q := quest.Written().Quests[0]
	g.quests.book = quest.Written()
	g.play(20)
	g.jokes.due = 0
	g.hear([]proto.Event{following(q.ID, on(q.ID, q.Steps[0].ID, 0))})
	g.quests.done, g.quests.doneLeft = objective{}, 0
	g.told = nil
	g.play(jokeStep - 0.5)
	if len(g.told) != 0 {
		t.Error("he talks over an objective that has just come")
	}
	g.play(jokeAfter + 6)
	if len(g.told) != 1 {
		t.Errorf("after it was read he told %v", g.told)
	}
}

// What happens is remarked on sooner than the next joke would come.
func TestWhatHappensIsRemarkedOn(t *testing.T) {
	up := proto.Progress{Character: progress.New()}
	up.Character.Level++
	owned := proto.Progress{Character: progress.New()}
	for i := range owned.Character.Weapons {
		owned.Character.Weapons[i].Unlocked = true
	}
	for _, c := range []struct {
		when, of string
		is       func(g *jokeGame)
	}{
		{jokebook.Level, "", func(g *jokeGame) { g.hear([]proto.Event{up}) }},
		{jokebook.Weapon, "", func(g *jokeGame) {
			g.progress.Character = progress.Newcomer()
			g.jokesHear(owned)
			g.progress.Character = owned.Character
		}},
		{jokebook.Treasure, "", func(g *jokeGame) { g.jokesHear(proto.KeepNote{Note: proto.NoteChestOpened}) }},
		{jokebook.Treasure, "", func(g *jokeGame) { g.jokesHear(proto.SecretNote{Note: proto.SecretFound, Who: me}) }},
		{jokebook.Treasure, "", func(g *jokeGame) { g.jokesHear(proto.Found{Found: gear.Found{Pieces: []gear.Piece{{}}}}) }},
		{jokebook.Friend, "", func(g *jokeGame) { g.jokesHear(proto.Player{Who: me + 1, Name: "Bob"}) }},
		{jokebook.Won, "", func(g *jokeGame) {
			g.things = map[int]*seen{7: {pos: g.player.Pos, struck: neverHit, beast: &beast{}}}
			g.jokesHear(proto.Hurt{ID: 7, By: me})
			g.things = nil
		}},
		{jokebook.Up, "", func(g *jokeGame) {
			g.spar = &sparring{downed: true}
			g.play(3)
			g.spar = nil
		}},
		{jokebook.Fall, "", func(g *jokeGame) {
			g.player.OnGround = false
			for range 20 {
				g.player.Pos[1]--
				g.play(0.1)
			}
			g.player.OnGround = true
		}},
		{jokebook.Animal, "rabbit", func(g *jokeGame) {
			k := slices.IndexFunc(wildlife.Built().Kinds, func(k wildlife.Kind) bool { return k.ID == "rabbit" })
			g.near = []*wildlife.Animal{{Kind: &wildlife.Built().Kinds[k], Pos: g.player.Pos}}
		}},
		{jokebook.Ward, "Library Ward", func(g *jokeGame) {
			g.hear([]proto.Event{proto.WardState{Name: "Library Ward", Levels: [2]int{1, 3}}})
		}},
		{jokebook.Giant, "gardener", func(g *jokeGame) {
			g.quests.journal.Met = []string{"gardener"}
			g.folk = []castSpot{{Key: "gardener", At: g.player.Pos}}
		}},
	} {
		g := newJokeGame(t)
		g.play(4)
		g.jokes.due = g.at + 1000
		c.is(g)
		g.play(14)
		ids := g.group(c.when, c.of)
		if len(g.told) == 0 || !slices.Contains(ids, g.told[len(g.told)-1]) {
			t.Errorf("after %s %s he told %v", c.when, c.of, g.told)
		}
	}
}

// One who has not met a giant hears nothing of them, and the same thing twice
// is not remarked on twice.
func TestNotEverythingIsRemarkedOn(t *testing.T) {
	g := newJokeGame(t)
	g.play(4)
	g.jokes.due = g.at + 1000
	g.folk = []castSpot{{Key: "gardener", At: g.player.Pos}}
	g.play(10)
	if len(g.told) != 0 {
		t.Errorf("of a stranger he says %v", g.told)
	}
	g.folk = nil
	open := proto.KeepNote{Note: proto.NoteChestOpened}
	g.jokesHear(open)
	g.play(30)
	g.jokesHear(open)
	g.play(30)
	if len(g.told) != 1 {
		t.Errorf("of two chests he says %v", g.told)
	}
	g.hear([]proto.Event{proto.Player{Who: me + 1, Name: "Bob"}, proto.Player{Who: me, Name: "Ann"}})
	g.play(30)
	g.jokes.due = g.at + 1000
	g.hear([]proto.Event{proto.Player{Who: me + 1, Name: "Bob"}})
	g.play(60)
	if len(g.told) != 2 {
		t.Errorf("of a friend who comes twice he says %v", g.told)
	}
}

func TestWhatTheKeeperDoesIsTalkedOf(t *testing.T) {
	g := newJokeGame(t)
	g.play(4)
	next := func(when string) {
		t.Helper()
		g.told, g.jokes.due = nil, 0
		g.play(1)
		if len(g.told) != 1 || !slices.Contains(g.group(when, ""), g.told[0]) {
			t.Errorf("doing %s he told %v", when, g.told)
		}
		g.play(30)
	}
	g.jokes.day = true
	g.stats.walked += walkLong
	next(jokebook.Walk)
	g.mode, g.stats.placed = building, buildSome
	next(jokebook.Build)
	g.mode = fighting
	fixedHour = 23
	next(jokebook.Night)
	fixedHour = 12
	g.jokes.about, g.jokes.stillAt, g.jokes.rests = nil, -1e6, nil
	g.told, g.jokes.due = nil, 0
	g.clock_(g.at + 0.1)
	g.jokes.at = g.player.Pos
	g.passJokes(nil)
	if on := g.jokes.on; on == nil || !slices.Contains(g.group(jokebook.Idle, ""), on.ID) {
		t.Errorf("while nobody moves he tells %+v", on)
	}
}

// What was told is kept beside the settings, and the setting in them.
func TestWhatWasToldIsKept(t *testing.T) {
	keep := filepath.Join(t.TempDir(), settingsFile)
	g := newJokeGame(t)
	g.keepAt = keep
	g.play(120)
	if len(g.told) == 0 {
		t.Fatal("he told none")
	}
	again := newJokeGame(t)
	again.keepAt = keep
	if told := again.toldJokes(); !told[g.told[0]] || len(told) != len(g.jokes.told) {
		t.Errorf("the next game knows of %v, want %v", told, g.jokes.told)
	}
	if err := os.WriteFile(jokesPath(keep), []byte(`{"told": ["gone", "riddle_stick"`), 0o644); err != nil {
		t.Fatal(err)
	}
	broken := newJokeGame(t)
	broken.keepAt = keep
	if told := broken.toldJokes(); len(told) != 0 {
		t.Errorf("a broken file gives %v", told)
	}
	if jokesPath("") != "" || saveTold("", jokebook.Told{"a": true}) != nil {
		t.Error("a picture keeps the jokes")
	}

	g.pickChoice(setPipJokes, 1)
	if s := loadSettings(keep); s.jokes() != 1 || g.chosen(setPipJokes) != 1 {
		t.Errorf("Some is kept as %q", s.PipJokes)
	}
	g.pickChoice(setPipJokes, 0)
	if b, err := os.ReadFile(keep); err != nil || strings.Contains(string(b), "pip_jokes") {
		t.Errorf("the default is in the file: %s (%v)", b, err)
	}
	if (settings{PipJokes: "loud"}).jokes() != 0 {
		t.Error("a word that is not known is not Lots")
	}
}

func TestTheJokeFlag(t *testing.T) {
	for s, ok := range map[string]bool{"": true, "any": true, "riddle_stick": true, "riddle_stick:answer": true, "stick": false, "plain_staring:answer": false} {
		if err := checkJoke(s); (err == nil) != ok {
			t.Errorf("-joke %q: %v", s, err)
		}
	}
	old := *jokeFlag
	defer func() { *jokeFlag = old }()
	*jokeFlag = "riddle_stick"
	g := newJokeGame(t)
	g.play(4)
	if len(g.told) != 1 || g.told[0] != "riddle_stick" {
		t.Fatalf("-joke tells %v", g.told)
	}
	g.play(40)
	if len(g.told) != 1 {
		t.Errorf("and then %v at once", g.told)
	}
}
