package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/jokebook"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
)

// Pip tells jokes (docs/pip.md): by himself, in calm play, from
// data/jokes/pip.json, as the small caption that small talk is. Only this
// keeper's own game knows of it: the server is told nothing. When he may is
// jokesMay, how often is jokeRhythms, and what about is jokeNow.

// jokeRhythm is how often Pip tells one, in seconds.
type jokeRhythm struct {
	least, most float64 // from one to the next, in calm play
	news        float64 // the least after the last, when something happened
	sight       float64 // and when there is something to see
}

// The setting "Pip's jokes", in the order of its buttons. The first is the
// default, and is left out of settings.json.
var (
	jokeNames   = []string{"Lots", "Some", "Off"}
	jokeWords   = []string{"", "some", "off"}
	jokeRhythms = []jokeRhythm{{60, 90, 12, 35}, {180, 300, 60, 150}}
)

const jokesOff = 2

const jokesDescription = "How often Pip tells a joke or a funny thought in quiet moments. Quests, hints and lessons are always told."

const (
	// jokeSettle is how long it must have been calm before he tells one,
	// and jokeAfter how long after calm comes back the next one that is
	// about nothing may come.
	jokeSettle = 2.0
	jokeAfter  = 15.0
	// jokeHush is how long he is quiet after anybody else spoke, and
	// jokeStep after a new objective, in seconds.
	jokeHush = 6.0
	jokeStep = 10.0
	// jokeFight is how long after the last blow a fight is over.
	jokeFight = 5.0
	// jokeHeard is how long the last line shows before the joke is told.
	jokeHeard = 1.0

	idleAfter  = 30.0 // seconds nobody moves
	walkLong   = 220.0
	buildSome  = 6 // blocks placed or broken
	tallFall   = 12.0
	animalNear = 9.0
	giantBy    = 14.0
	firstSteps = 3.0 // blocks
	newsLasts  = 20.0
	wonLasts   = 45.0 // it has to be calm first
)

// jokeRests is how long a group rests after one of it, in seconds, so that
// what is always there is not always talked of. Any other rests for restLong.
const restLong = 480.0

var jokeRests = map[string]float64{
	jokebook.Weapon: 0, jokebook.Level: 0, jokebook.Friend: 60, jokebook.Up: 60,
	jokebook.Won: 180, jokebook.Treasure: 120, jokebook.Fall: 90, jokebook.Idle: 150, jokebook.Build: 240,
}

// jokeAbout is what there is to say something of.
type jokeAbout struct {
	when, of string
	until    float64
	seen     bool // it is only there to see: news come first and sooner
}

func (a jokeAbout) key() string { return a.when + ":" + a.of }

// pipJokes is what the game knows of the jokes.
type pipJokes struct {
	told jokebook.Told // nil until it is read
	last string        // the joke told last

	on      *jokebook.Joke // the one that shows, and whether it was told whole
	whole   bool
	ended   float64 // when the last one was gone
	due     float64 // when the next may come with nothing to talk of
	calm    float64 // since when it is calm, or -1
	hushed  float64 // until when somebody else has the word
	fought  float64 // when a blow last fell
	about   []jokeAbout
	rests   map[string]float64 // by jokeAbout.key: until when
	started bool

	// What was seen last, to know what is new.
	at      [3]float64
	stillAt float64 // since when nobody moves
	top     float64 // the highest since the ground was left
	walked  float64 // of stats, as the last joke was told
	worked  int
	steps   float64 // stats.walked as the day began
	day     bool    // the first steps of this day were taken
	light   bool    // it was day a moment ago
	down    bool
	ward    string
	giant   string // the giant close by, and whether the keeper knew them as they came
	again   bool
	met     map[string]bool // the friends of this session, by name
	pick    func(int) int   // nil for by chance
}

// jokesMay says whether Pip may tell a joke now, and go on with one. Never
// in a fight, a dungeon, a talk, a scene, a menu, or over anybody else, and
// only to a keeper who has met him.
func (g *game) jokesMay() bool {
	q, j := &g.quests, &g.jokes
	if g.settings.jokes() == jokesOff || g.flying || g.at.realm == proto.Scene || !g.questCalm() || g.inMenu() || !g.metPip() {
		return false
	}
	if g.dungeon != nil || q.fight != nil || q.talk != nil || len(q.rewards) > 0 || q.tiptoe.on || g.giant.said != nil {
		return false
	}
	if _, on := g.filmNow(); on {
		return false
	}
	if _, on := g.objective(); q.doneLeft > 0 || on && q.stepAge < jokeStep {
		return false
	}
	return g.now()-j.fought >= jokeFight
}

// metPip says whether the keeper knows Pip: he teaches one who is new, and
// says hello to one from before, and only then tells jokes.
func (g *game) metPip() bool {
	q := &g.quests
	if !q.heard || g.newHere() || g.oldFriend() && !g.settings.SeenPip {
		return false
	}
	return true
}

// jokesHear takes what the server says before the game does, for what is
// worth a remark. It is never told anything.
func (g *game) jokesHear(e proto.Event) {
	now := g.now()
	switch e := e.(type) {
	case proto.Progress:
		if !g.levels.seen {
			return // as they come in
		}
		was, is := &g.progress.Character, &e.Character
		for t := range is.Weapons {
			if is.Weapons[t].Unlocked && !was.Weapons[t].Unlocked {
				g.jokeNews(jokebook.Weapon, newsLasts)
				return
			}
		}
		if is.Level > was.Level {
			g.jokeNews(jokebook.Level, newsLasts)
		}
	case proto.Hurt:
		t := g.things[e.ID]
		if e.By != me || t == nil || t.beast == nil {
			return
		}
		if g.jokes.fought = now; e.Health == 0 {
			g.jokeNews(jokebook.Won, wonLasts)
		}
	case proto.PlayerHurt:
		if e.Who == me {
			g.jokes.fought = now
		}
	case proto.Found:
		if len(e.Found.Pieces) > 0 {
			g.jokeNews(jokebook.Treasure, newsLasts)
		}
	case proto.KeepNote:
		if e.Note == proto.NoteChestOpened {
			g.jokeNews(jokebook.Treasure, newsLasts)
		}
	case proto.SecretNote:
		if e.Note == proto.SecretFound && e.Who == me {
			g.jokeNews(jokebook.Treasure, newsLasts)
		}
	case proto.Player:
		if e.Who == me || e.Name == "" || g.jokes.met[e.Name] {
			return
		}
		if g.jokes.met == nil {
			g.jokes.met = map[string]bool{}
		}
		g.jokes.met[e.Name] = true
		g.jokeNews(jokebook.Friend, newsLasts)
	}
}

// jokeNews keeps that something happened that Pip may have something to say
// about, for a while.
func (g *game) jokeNews(when string, lasts float64) {
	g.jokes.note(jokeAbout{when: when, until: g.now() + lasts})
}

func (j *pipJokes) note(a jokeAbout) {
	j.about = slices.DeleteFunc(j.about, func(b jokeAbout) bool { return b.key() == a.key() })
	j.about = append(j.about, a)
}

// passJokes tells the jokes, and looks for what they may be about. near are
// the animals that are seen, the nearest first.
func (g *game) passJokes(near []*wildlife.Animal) {
	if benchSeconds > 0 {
		return // it measures the land
	}
	j, now := &g.jokes, g.now()
	if !j.started {
		j.started, j.stillAt, j.at, j.top = true, now, g.player.Pos, g.player.Pos[1]
		j.steps, j.walked, j.worked, j.light = g.stats.walked, g.stats.walked, g.stats.worked(), !g.night()
		j.calm, j.ended, j.fought = -1, math.Inf(-1), math.Inf(-1)
		g.jokeWait()
	}
	g.jokeSights(near)
	g.jokeFights()

	q := &g.quests
	// His own hint, in the tracker, has the word too.
	others := q.tracked.hint != "" || slices.ContainsFunc(q.bubbles, func(b questBubble) bool { return !b.joke() })
	if others || q.talk != nil {
		j.hushed = now + jokeHush
	}
	i := slices.IndexFunc(q.bubbles, questBubble.joke)
	may := g.jokesMay() && !others
	if i >= 0 {
		b := &q.bubbles[i]
		if len(b.lines) == 1 && b.age >= b.line().Wait+jokeHeard {
			j.whole = true
		}
		if !may { // it is no time for jokes any more: he stops at once
			q.bubbles, i = slices.Delete(q.bubbles, i, i+1), -1
		}
	}
	if i < 0 && j.on != nil {
		g.jokeOver()
	}
	if !may {
		j.calm = -1
		return
	}
	if j.calm < 0 {
		j.calm, j.due = now, math.Max(j.due, now+jokeAfter)
	}
	if i >= 0 || now < j.calm+jokeSettle || now < j.hushed {
		return
	}
	if *jokeFlag != "" && !j.asked() {
		g.tellJoke(jokeAsked(*jokeFlag), 0)
		return
	}
	if a, ok := g.jokeNow(); ok {
		g.pickJoke(a)
	}
}

// jokeFights keeps when a blow last fell near the keeper: one of a creature
// that winds up, or on one that was struck.
func (g *game) jokeFights() {
	now := g.now()
	for _, t := range g.things {
		b := t.beast
		if b == nil || b.fading || dist(t.pos, g.player.Pos) > fightNear {
			continue
		}
		if b.wind != nil && g.sclock.server(now)-b.wind.start < fightLasts || t.struck < fightLasts {
			g.jokes.fought = now
		}
	}
}

// jokeSights looks for what is to be seen: how the keeper moves and falls,
// the hour, the ward, an animal and a giant close by.
func (g *game) jokeSights(near []*wildlife.Animal) {
	j, now, at := &g.jokes, g.now(), g.player.Pos
	if d := dist(at, j.at); d > 0.05 || g.busy() {
		if j.stillAt = now; d > 10 || g.busy() {
			j.top = at[1] // put somewhere else, and not fallen there
		}
		j.at = at
	}
	switch {
	case g.flying || g.player.Swimming:
		j.top = at[1]
	case g.player.OnGround:
		if j.top-at[1] >= tallFall {
			g.jokeNews(jokebook.Fall, newsLasts)
		}
		j.top = at[1]
	default:
		j.top = math.Max(j.top, at[1])
	}
	if down := g.downed(); down != j.down {
		if j.down = down; !down {
			g.jokeNews(jokebook.Up, newsLasts)
		}
	}
	land := g.at.realm == proto.Land
	if light := !g.night(); land && light != j.light {
		if j.light = light; light { // a new day
			j.day, j.steps = false, g.stats.walked
		}
	}
	if !j.day && g.stats.walked-j.steps >= firstSteps {
		j.day = true
		g.jokeNews(jokebook.Day, newsLasts)
	}
	ward := ""
	if g.ward != nil {
		ward = g.ward.name
	}
	if ward != j.ward {
		if j.ward = ward; ward != "" {
			g.jokeSight(jokebook.Ward, ward, wonLasts)
		}
	}
	if !land {
		return
	}
	for _, a := range near {
		if a.Kind != nil && dist(a.Pos, at) <= animalNear {
			g.jokeSight(jokebook.Animal, a.Kind.ID, 1)
			break
		}
	}
	giant := ""
	for _, c := range g.folk {
		if m, ok := g.questBook().Cast.Member(c.Key); ok && m.Seat > 0 && !c.Asleep && dist(c.At, at) <= giantBy {
			giant = c.Key
			break
		}
	}
	if giant != j.giant {
		j.giant, j.again = giant, slices.Contains(g.quests.journal.Met, giant)
	}
	if giant != "" && j.again {
		g.jokeSight(jokebook.Giant, giant, 1)
	}
}

// worked is how many blocks the player placed, broke or chipped.
func (s *stats) worked() int { return s.placed + s.broken + s.chipped }

func (g *game) jokeSight(when, of string, lasts float64) {
	if g.jokeBook().Group(when, of) != nil {
		g.jokes.note(jokeAbout{when: when, of: of, until: g.now() + lasts, seen: true})
	}
}

// jokeNow gives what a joke may be about now, and false when it is too soon
// for one.
func (g *game) jokeNow() (jokeAbout, bool) {
	j, now, r := &g.jokes, g.now(), jokeRhythms[g.settings.jokes()]
	j.about = slices.DeleteFunc(j.about, func(a jokeAbout) bool { return now > a.until })
	rested := func(a jokeAbout) bool { return now >= j.rests[a.key()] }
	for _, seen := range []bool{false, true} { // news first, and the latest of them
		gap := r.news
		if seen {
			gap = r.sight
		}
		for _, a := range slices.Backward(j.about) {
			if a.seen == seen && now >= j.ended+gap && rested(a) {
				return a, true
			}
		}
	}
	if now < j.due {
		return jokeAbout{}, false
	}
	// It is time for one. What the keeper is doing goes first, when it has
	// not been talked of for a while; else any joke.
	var doing []string
	if now-j.stillAt >= idleAfter {
		doing = append(doing, jokebook.Idle)
	}
	if g.mode == building && g.stats.worked()-j.worked >= buildSome {
		doing = append(doing, jokebook.Build)
	}
	if g.stats.walked-j.walked >= walkLong {
		doing = append(doing, jokebook.Walk)
	}
	if g.atHearth() {
		doing = append(doing, jokebook.Hearth)
	}
	if g.at.realm == proto.Land && g.night() {
		doing = append(doing, jokebook.Night)
	}
	for _, when := range doing {
		if a := (jokeAbout{when: when}); rested(a) {
			return a, true
		}
	}
	return jokeAbout{when: jokebook.Riddle}, true
}

// pickJoke tells one of what it is about, that was not told in this round.
func (g *game) pickJoke(a jokeAbout) {
	j, b := &g.jokes, g.jokeBook()
	groups := []*jokebook.Group{b.Group(a.when, a.of)}
	switch a.when {
	case jokebook.Riddle:
		groups = append(groups, b.Group(jokebook.Plain, ""))
	case jokebook.Giant:
		groups = append(groups, b.Group(jokebook.Giant, ""))
	}
	pick := j.pick
	if pick == nil {
		pick = rand.IntN
	}
	joke, ok := jokebook.Pick(g.toldJokes(), j.last, pick, groups...)
	if !ok {
		return
	}
	j.about = slices.DeleteFunc(j.about, func(o jokeAbout) bool { return o.key() == a.key() })
	if a.when != jokebook.Riddle {
		if j.rests == nil {
			j.rests = map[string]float64{}
		}
		rest, ok := jokeRests[a.when]
		if !ok {
			rest = restLong
		}
		j.rests[a.key()] = g.now() + rest
	}
	g.tellJoke(joke, 0)
}

// tellJoke shows a joke from its line n on: the small caption of small talk,
// with nobody to tell when it is over.
func (g *game) tellJoke(joke jokebook.Joke, n int) {
	j := &g.jokes
	b := questBubble{who: "pip", said: joke.Lines()[n:]}
	for _, l := range b.said {
		b.lines = append(b.lines, l.Text)
	}
	j.on, j.whole = &joke, false
	j.walked, j.worked = g.stats.walked, g.stats.worked()
	g.quests.bubbles = append(g.quests.bubbles, b)
}

// joke says whether a bubble is one of Pip's jokes.
func (b questBubble) joke() bool { return len(b.said) > 0 && jokebook.IsLine(b.said[0]) }

// jokeOver keeps that a joke was told, on this computer. One that was cut
// short was not: it may come again, from its start.
func (g *game) jokeOver() {
	j := &g.jokes
	if j.whole {
		told := g.toldJokes()
		told[j.on.ID], j.last = true, j.on.ID
		if err := saveTold(jokesPath(g.keepAt), told); err != nil {
			glog.Printf("could not keep Pip's jokes: %v", err)
		}
	}
	j.on, j.ended = nil, g.now()
	g.jokeWait()
}

// jokeWait sets when the next joke about nothing comes.
func (g *game) jokeWait() {
	r := jokeRhythms[0]
	if s := g.settings.jokes(); s != jokesOff {
		r = jokeRhythms[s]
	}
	g.jokes.due = g.now() + r.least + rand.Float64()*(r.most-r.least)
}

func (g *game) jokeBook() *jokebook.Book { return jokebook.Built() }

// --- The setting ---

// pipList is the rows of the Pip page of the Settings pane: Game has no room
// for one more in a small window.
var pipList = []settingRow{
	{"PIP", setPipJokes, "Pip's jokes", settingButton, jokesDescription},
}

// jokes gives the button of Pip's jokes that is chosen: Lots for a word that
// is missing or not known.
func (s settings) jokes() int { return max(0, slices.Index(jokeWords, s.PipJokes)) }

// setJokes picks how often Pip tells one, at once, and keeps the choice.
func (g *game) setJokes(i int) {
	if i < 0 || i >= len(jokeWords) || g.settings.jokes() == i {
		return
	}
	g.settings.PipJokes = jokeWords[i]
	g.jokeWait()
	if i == jokesOff {
		g.quests.bubbles = slices.DeleteFunc(g.quests.bubbles, questBubble.joke)
		g.jokes.on = nil
	}
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// --- What was told, on this computer ---

const jokesFile = "pip_jokes.json"

// jokesPath gives the file beside the settings', or "" for none: a picture
// or a measurement keeps nothing.
func jokesPath(settings string) string {
	if settings == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(settings), jokesFile)
}

// toldJokes gives the jokes told in this round, and reads them the first
// time. A missing or broken file is none, and a joke that is gone is
// forgotten.
func (g *game) toldJokes() jokebook.Told {
	j := &g.jokes
	if j.told != nil {
		return j.told
	}
	j.told = jokebook.Told{}
	var kept struct {
		Told []string `json:"told"`
	}
	if p := jokesPath(g.keepAt); p != "" {
		if b, err := os.ReadFile(p); err == nil && json.Unmarshal(b, &kept) == nil {
			for _, id := range kept.Told {
				if _, ok := g.jokeBook().Joke(id); ok {
					j.told[id] = true
				}
			}
		}
	}
	return j.told
}

// saveTold keeps the jokes told. The file is replaced in one step.
func saveTold(path string, told jokebook.Told) error {
	if path == "" {
		return nil
	}
	ids := make([]string, 0, len(told))
	for id := range told {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	b, err := json.Marshal(map[string][]string{"told": ids})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path+".new", b, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

// --- To see one at once ---

const anyJoke = "any"

var jokeFlag = flag.String("joke", "", "Pip tells this joke first, as soon as it is calm: an id of data/jokes/pip.json, or any; with -screenshot and -fight it is in the picture, and ID:answer shows its answer")

// checkJoke says whether -joke names one.
func checkJoke(s string) error {
	id, answer := strings.CutSuffix(s, ":answer")
	if s == "" || s == anyJoke {
		return nil
	}
	if j, ok := jokebook.Built().Joke(id); !ok || answer && j.Answer == "" {
		return fmt.Errorf("-joke must be any, or the id of a joke in data/jokes/pip.json, not %q", s)
	}
	return nil
}

func jokeAsked(s string) jokebook.Joke {
	id, _ := strings.CutSuffix(s, ":answer")
	if j, ok := jokebook.Built().Joke(id); ok {
		return j
	}
	all := jokebook.Built().Group(jokebook.Riddle, "").Jokes
	return all[rand.IntN(len(all))]
}

// asked says whether the joke of -joke was told or begun.
func (j *pipJokes) asked() bool { return j.on != nil || !math.IsInf(j.ended, -1) }

// showJoke puts the joke of -joke in a picture.
func showJoke(g *game, s string) {
	n := 0
	if strings.HasSuffix(s, ":answer") {
		n = 1
	}
	g.quests.bubbles = nil
	g.tellJoke(jokeAsked(s), n)
	b := &g.quests.bubbles[0]
	b.age = b.line().Wait + 1
}
