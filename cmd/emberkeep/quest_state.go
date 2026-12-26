package main

import (
	"math"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The quests as this game shows them (#464; docs/ui.md "Quests",
// docs/quests.md "Messages"). The server owns them: it says what a keeper
// has taken and done, where the gold marks are and which talk is open. The
// game has the same quest files, so it finds the words and pictures by the
// ids the server sends. This file keeps what was said; the other quest_*.go
// files draw it.

// questTold is what the game knows of the keeper's quests.
type questTold struct {
	// book is the quest files; nil for the built in ones. Tests and
	// pictures put their own.
	book    *quest.Book
	journal quest.Journal
	heard   bool    // a journal has come
	greeted bool    // Pip has said hello (quest_first.go)
	heldAt  float64 // when what is in hand came there, 0 for nothing (quest_hand.go)
	notNow  bool    // an offer of the lessons was put away (quest_ready.go)
	sample  bool    // a picture of the ready quest: armed keepers have none
	entered int     // the world the props and marker are of (game.entered)
	came    float64 // when they came into it, by age

	marker proto.QuestMarker
	props  map[questThing]proto.QuestProp
	// fight is the downed state of a quest fight. Unlike Sparring, dungeons
	// and wards, a quest fight has no state event of its own in the land.
	fight *sparring

	talk    *questTalk    // the talk on the screen, or waiting for a calm moment
	bubbles []questBubble // small bubbles, one after the other
	rewards []proto.QuestReward
	// rewardAge is how long the first of rewards has shown.
	rewardAge float64
	// rewardPage is which of its things shows (quest_done.go).
	rewardPage int
	// calmIn is how long until the keeper has been unhurt long enough for a
	// talk.
	calmIn float64
	// spaceKept says Space is still down from a talk (keepSpace).
	spaceKept bool

	// done is the objective that was just done, shown with its tick for
	// doneLeft seconds more, before the next one.
	done     objective
	doneLeft float64
	// popLeft is how much longer the count that went up is lit, and stepAge
	// how long the objective has shown.
	popLeft, stepAge float64
	// shown says the answer to the step is being shown: its trail is
	// brighter, until the step is done.
	shown bool

	ring  goldRing        // of a step everybody sees (quest_told.go)
	lasts map[string]bool // the sounds that are heard for good since one

	log     questLog
	trail   questTrail
	tracked questTracked // quest_tracker.go
	people  questPeople  // quest_people.go
	age     float64      // seconds, for what moves by itself
	keyed   questKeyed   // quest_keys.go
	moved   questMoved   // quest_props_move.go
	bounce  bounced      // quest_roofs.go
	newts   questNewts   // quest_newts.go
	thread  questThread  // quest_thread.go
	march   march        // quest_march.go

	film     worldFilm    // quest_film.go
	stands   []foundStand // and when they are looked for again
	standsAt float64
	dragon   dragonTold // quest_dragon.go
	cues     questCues  // quest_cues.go
	tiptoe   tiptoed    // quest_table.go
}

// questThing names one of a quest's things.
type questThing struct {
	quest, prop string
	spot        int
}

// enterWorld forgets what belonged to the world just left. Entered must call
// this directly: a world with no quest marker, prop or fight may send no
// quest event after it.
func (q *questTold) enterWorld(entered int) {
	q.entered, q.came = entered, q.age
	q.marker, q.props, q.ring = proto.QuestMarker{}, nil, goldRing{}
	q.trail = questTrail{}
	q.people.look, q.people.glides = nil, nil
	q.fight, q.film = nil, worldFilm{}
}

const (
	// questTickTime is how long a done objective shows its tick.
	questTickTime = 1.6
	// questCalm is how long after the keeper was hurt a talk waits, in
	// seconds: nobody reads in a fight.
	questCalm = 4.0
	// questPopTime is how long a count that went up is lit.
	questPopTime = 0.5
)

// questBook gives the quest files, in the words of the world the keeper is
// in: a Home world has some of its own (quest.Book.Home).
func (g *game) questBook() *quest.Book {
	b := g.quests.book
	if b == nil {
		b = startBook()
	}
	if !g.land.HasKeep() {
		return b.Home()
	}
	return b
}

// objective is what a keeper is to do now.
type objective struct {
	quest *quest.Quest
	step  *quest.Step
	// count of of are done; of is 1 when there is nothing to count.
	count, of int
	// soft is a quest that waits to be taken, and no objective yet.
	soft bool
}

// stepCount gives how many things a step asks for, or 1 when there is
// nothing for a keeper to count: the places of a walk are not told.
func stepCount(s *quest.Step) int {
	if s.Follow != nil {
		return 1
	}
	return s.Of()
}

// objectiveOf gives the objective of a quest the keeper is on; ok is false
// for one that is not taken, is done, or is not in this game.
func (g *game) objectiveOf(id string) (o objective, ok bool) {
	e, taken := g.quests.journal.Quest(id)
	q := g.questBook().Quest(id)
	if !taken || e.Done || q == nil {
		return o, false
	}
	i := q.Step(e.Step)
	if i < 0 {
		return o, false
	}
	o = objective{quest: q, step: &q.Steps[i], of: stepCount(&q.Steps[i])}
	o.count = max(0, min(e.Count, o.of))
	if n, of, ok := o.step.RoundOf(e, g.questBook().There(q, i, g.quests.journal)); ok {
		o.count, o.of = n, of // who has had the note (#470)
	}
	if s := o.step.Scene; s != nil && s.Mends != nil && o.step.Defeat == nil {
		if pr, ok := q.Prop(s.Mends.Prop); ok { // 0 / 4 flowers
			o.of, o.count = len(pr.Spots), 0
			for n := range pr.Spots {
				if g.quests.props[questThing{q.ID, pr.ID, n + 1}].State == proto.PropDone {
					o.count++
				}
			}
		}
	}
	return o, true
}

// objective gives the objective of the quest followed.
func (g *game) objective() (objective, bool) { return g.objectiveOf(g.quests.journal.Following) }

// learnJournal takes the keeper's journal. A step of the quest followed
// that is behind the keeper now has its tick.
func (g *game) learnJournal(j quest.Journal) {
	q := &g.quests
	was, had := g.objective()
	first := !q.heard
	old := q.journal
	q.journal, q.heard = j, true
	now, has := g.objective()
	same := had && has && was.quest == now.quest && was.step == now.step
	if !same {
		q.stepAge, q.shown = 0, false
		q.tracked.hint, q.tracked.hintVoice, q.tracked.hintFor = "", "", 0 // it was of the other step
	}
	if first || !had {
		return
	}
	if e, _ := j.Quest(was.quest.ID); same {
		// Another step of its group is done (quest_group.go).
		before, _ := old.Quest(was.quest.ID)
		if s := justDid(was.quest, before, e); s != nil {
			q.done, q.doneLeft = objective{quest: was.quest, step: s, of: 1}, questTickTime
		}
		if now.count > was.count {
			q.popLeft = questPopTime
		}
		return
	}
	// Another quest followed is no step done.
	if e, _ := j.Quest(was.quest.ID); e.Done || e.Step != was.step.ID && old.Following == j.Following {
		was.count = was.of
		q.done, q.doneLeft = was, questTickTime
		q.bubbles = nil // of a step that is over
	}
}

// questHears takes an event of the quests, and says whether it was one.
func (g *game) questHears(e proto.Event) bool {
	q := &g.quests
	if q.entered != g.entered {
		q.enterWorld(g.entered)
	}
	switch e := e.(type) {
	case proto.Journal:
		g.learnJournal(e.Journal)
	case proto.QuestNote:
		g.questNote(e)
	case proto.TalkOpened:
		g.openTalk(e)
	case proto.TalkAnswered:
		g.answerOf(e)
	case proto.QuestReward:
		if g.questBook().Quest(e.Quest) != nil {
			if len(q.rewards) == 0 {
				q.rewardAge = 0
			}
			q.rewards = append(q.rewards, e)
		}
	case proto.QuestProp:
		at := questThing{e.Quest, e.Prop, e.Spot}
		if e.State == proto.PropAway || !finite(e.Pos[0], e.Pos[1], e.Pos[2], e.Yaw) {
			delete(q.props, at)
			break
		}
		if q.props == nil {
			q.props = map[questThing]proto.QuestProp{}
		}
		q.props[at] = e
	case proto.QuestMarker:
		marks := e.Marks[:0:0]
		for _, m := range e.Marks {
			if finite(m[0], m[1], m[2]) {
				marks = append(marks, m)
			}
		}
		e.Marks = marks
		q.marker = e
	case proto.QuestTold:
		g.hearTold(e)
	case proto.SceneState:
		// A set piece's own screens come with the quest that has one. Which
		// it is says how it is dressed (quest_dress.go).
		if g.at.realm == proto.Scene {
			g.at.scene = e.Scene
			g.at.copy = g.sceneCopy()
		} else {
			g.hearFilm(e) // quest_film.go
		}
	case proto.Downed:
		// Sparring, dungeons and wards announce their run before anybody can
		// fall. A quest fight in the land does not, so its first Downed is
		// what gives the common down/up code somewhere to keep the state.
		if g.spar == nil && g.dungeon == nil && g.ward == nil && q.fight == nil {
			q.fight = &sparring{}
		}
		return false // the common run code takes it too
	case proto.Vitals:
		// Leaving or finishing a quest fight resets the keeper's vitals. It
		// is the fight's terminal event for this client; keep no friend's
		// fallen pose after this keeper is no longer sent the run's Up events.
		if e.Who == me && q.fight != nil {
			q.fight = nil
		}
		return false // the common run code takes it too
	case proto.PlayerHurt:
		if e.Who == me {
			q.calmIn = questCalm
		}
		return false // the others take it too
	default:
		return false
	}
	return true
}

// questNote shows what the server says of a quest.
func (g *game) questNote(e proto.QuestNote) {
	q := &g.quests
	who := q.friendName(g, e.Who)
	book := g.questBook().Quest(e.Quest)
	switch e.Note {
	case proto.NoteQuestTaken:
		g.addNews(book, "New quest!")
	case proto.NoteQuestCounted:
		if j, ok := q.journal.Quest(e.Quest); ok && !j.Done && j.Step == e.Step && e.Count != j.Count {
			j.Count = e.Count
			q.journal = q.journal.With(j)
		}
		q.popLeft = questPopTime
		if e.Who != 0 && e.Who != me {
			g.say(who + " helped!")
		}
	case proto.NoteQuestRefused:
		g.say("Not yet. Follow the gold mark!")
	case proto.NoteQuestAgain:
		q.moved.shake(questThing{e.Quest, e.Prop, e.Spot}, q.age)
		g.say(g.againWords(e))
	case proto.NoteQuestJoined:
		g.addNews(book, who+" is on it too!")
	case proto.NoteQuestNudge, proto.NoteQuestShow:
		o, ok := g.objective()
		if !ok || o.quest.ID != e.Quest || o.step.ID != e.Step {
			return // an old hint: the keeper has moved on
		}
		hint := o.step.Hints.Nudge
		if e.Note == proto.NoteQuestShow {
			hint, q.shown = o.step.Hints.Show, true
		}
		g.giveHint(hint, o.quest.HintID(o.step.ID, e.Note == proto.NoteQuestShow))
	}
	// NoteQuestStep and NoteQuestDone show as the journal and the
	// QuestReward that come with them.
}

// friendName gives a keeper's name for the screens.
func (q *questTold) friendName(g *game, who int) string {
	if o := g.others[who]; o != nil && o.name != "" {
		return o.name
	}
	return "A friend"
}

// passQuests lets dt seconds pass for what the quests show.
func (g *game) passQuests(dt float64) {
	q := &g.quests
	q.age += dt
	for _, left := range []*float64{&q.calmIn, &q.doneLeft, &q.popLeft} {
		*left = math.Max(0, *left-dt)
	}
	if q.doneLeft == 0 {
		q.stepAge += dt
	}
	g.passTalk(dt)
	g.passRack()
	g.passPeople(dt)
	g.passWaypoint()
	g.passTrail(dt)
	g.passTracker(dt)
	g.passThings(dt)
	g.castGrows(dt)
	g.passFinale(dt) // quest_table.go
	// Keep the quest run through the short getting-up animation, then leave
	// no run behind after its last fallen keeper is standing.
	if f := q.fight; f != nil && !f.downed && len(f.fallen) == 0 &&
		(!f.wasDowned || f.upAt != 0 && g.now() >= f.upAt+downOut) {
		q.fight = nil
	}
	if g.rewardOpen() {
		q.rewardAge += dt
	}
}

// questModal says whether a talk or the end of a quest has the screen: the
// body stays, the pointer is free and Esc closes it, as in any menu.
func (g *game) questModal() bool { return g.talkOpen() || g.rewardOpen() }

// questKey is what the keys asked of a talk or of the end of a quest.
type questKey struct {
	next, more bool
	space      bool // next was Space, which was a jump until just now
	hold       bool // take the new weapon in hand
	answer     int  // 1 to 6, 0 for none
}

// pressQuest does what a key does in a talk or at the end of a quest.
func (g *game) pressQuest(k questKey) {
	switch {
	case g.talkOpen():
		g.pressTalk(k)
	case g.rewardOpen() && k.next:
		if k.space && g.quests.rewardPage == 0 && g.quests.rewardAge < spaceGrace {
			return // it was to be a jump
		}
		g.closeReward()
	case g.rewardOpen() && k.hold:
		g.holdReward()
	}
}

// keepSpace keeps Space from the body for as long as it is held after it was
// down in a talk or at the end of a quest: the press that ended the talk is
// not also a jump, a way up in the air or a stroke in the water. It is asked
// each frame, before the keys are read.
func (g *game) keepSpace(down bool) {
	g.quests.spaceKept = down && (g.quests.spaceKept || g.questModal() || g.pings.wheel)
}

// questBack is Esc in a talk or at the end of a quest.
func (g *game) questBack() {
	if g.talkOpen() {
		g.skipTalk()
		return
	}
	g.closeReward()
}

// typeName gives a weapon type's name, a planned one's too.
func typeName(t progress.Type) string {
	if t.Built() {
		if w := combat.Of(t); w != nil {
			return w.Name
		}
	}
	return idWords(t.ID())
}

// idWords gives an id as words, for a thing whose own name this game does
// not have yet: "night_light" is "Night Light".
func idWords(id string) string {
	words := strings.Split(id, "_")
	for i, w := range words {
		words[i] = upFirst(w)
	}
	return strings.Join(words, " ")
}

// castName gives the name of one of the cast.
func (g *game) castName(id string) string {
	if id == quest.You {
		if playerName != "" {
			return playerName
		}
		return "You"
	}
	if m, ok := g.questBook().Cast.Member(id); ok {
		return m.Name
	}
	return idWords(id)
}

// --- What a keeper can do where they stand ---

// questReach is how near one of the cast or a thing of a quest is offered,
// in blocks from the keeper's feet across the ground: the giants are wide.
const (
	questTalkReach  = 7.0
	questPipReach   = 3.5
	questThingReach = 2.5
	questHigh       = 4.0 // up or down
)

// questHere is what the prompt offers for a quest: its words, and what
// it asks the server.
type questHere struct {
	word string
	ask  []proto.Request
	do   func() // what the game does by itself, or nil
}

// questHere gives what the player may do for a quest where they stand: take
// or use a thing of the step, or talk to the one it wants, or to one who has
// a quest to give. What is carried needs no key, near
// its place it is there, unless it must be turned to fit.
func (g *game) questHere() (questHere, bool) {
	q := &g.quests
	if g.busy() || g.flying || g.inMenu() {
		return questHere{}, false
	}
	p := g.player.Pos
	best, found := math.Inf(1), questHere{}
	offer := func(at [3]float64, reach float64, word string, ask ...proto.Request) {
		d := math.Hypot(at[0]-p[0], at[2]-p[2])
		if d <= reach && d < best && math.Abs(at[1]-p[1]) <= questHigh {
			best, found = d, questHere{word: word, ask: ask}
		}
	}
	also := func(at [3]float64, reach float64, h questHere) { // quest_table.go
		was := best
		if offer(at, reach, h.word, h.ask...); best < was {
			found.do = h.do
		}
	}
	o, on := g.objective()
	if on {
		if h, ok := g.turnOffer(o); ok {
			return h, true // quest_keys.go
		}
		for _, t := range q.props {
			if t.Quest != o.quest.ID {
				continue
			}
			if act, words := g.propOffer(g.about(o, t.Prop), t); act.Act != 0 {
				offer(t.Pos, g.thingReach(t), words, act)
			}
		}
		if !math.IsInf(best, 1) {
			return found, true
		}
	}
	for _, c := range g.folk {
		who, reach := c.Key, questTalkReach
		if who == "pip" {
			reach = questPipReach
		}
		if on && g.talksNow(o, who) {
			offer(c.At, reach, "Talk to "+g.castName(who), proto.TalkAct{Act: proto.TalkStart, Who: who, Quest: o.quest.ID})
			if m := q.marker; o.step.Marker != nil && m.Quest == o.quest.ID && m.Step == o.step.ID && len(m.Marks) > 0 {
				// The mark is where one stands to talk to a giant behind a hill.
				offer(m.Marks[0], reach, "Talk to "+g.castName(who), proto.TalkAct{Act: proto.TalkStart, Who: who, Quest: o.quest.ID})
			}
			continue
		}
		if give := g.gives(who); give != nil {
			offer(c.At, reach, "Help "+g.castName(give.Giver), proto.QuestAct{Act: proto.QuestTake, Quest: give.ID})
		} else if mine := g.untracked(who); mine != nil {
			offer(c.At, reach, "Help "+g.castName(who), proto.QuestAct{Act: proto.QuestFollow, Quest: mine.ID}) // it is tracked again
		}
	}
	if math.IsInf(best, 1) {
		if h, ok := g.lanternHere(); ok {
			return h, true // quest_high_lantern.go
		}
		g.eggOffer(also)
		g.supperOffer(also)
	}
	return found, !math.IsInf(best, 1)
}

// stepAct gives what a keeper does with a thing at a step, and its word; 0
// for nothing. A thing that wants a blow is not used by hand, and a lantern
// that calls has its own key (giant.go).
func stepAct(s *quest.Step, prop string) (act int, word string) {
	switch {
	case s.Find != nil && s.Find.Prop == prop, s.Carry != nil && s.Carry.Prop == prop,
		s.Match != nil && slices.ContainsFunc(s.Match.Pairs, func(m quest.Pair) bool { return m.Prop == prop }):
		return proto.PropTake, "Pick up"
	case s.Chase != nil && s.Chase.Prop == prop:
		return proto.PropTake, "Catch"
	case s.Use != nil && s.Use.Prop == prop && s.Use.Hit == nil && !s.Use.Calls, s.Order != nil && s.Order.Prop == prop:
		return proto.PropUse, "Use"
	}
	return 0, ""
}

// talkStep gives who the step of an objective is a talk with, or "".
func talkStep(o objective) string {
	switch {
	case o.step == nil:
	case o.step.Talk != nil:
		return o.step.Talk.Who
	case o.step.Choose != nil:
		return o.step.Choose.Who
	}
	return ""
}

// talksNow says whether an open step of an objective is a talk with one of
// the cast, here: one of a step in a set piece is had in there.
func (g *game) talksNow(o objective, who string) bool {
	return slices.ContainsFunc(g.openSteps(o), func(s *quest.Step) bool {
		in := o.quest.SceneOf(o.quest.Step(s.ID))
		return talkStep(objective{step: s}) == who && (in == "" || g.at.realm == proto.Scene && g.at.scene == in)
	})
}

// gives gives the first quest one of the cast has for this keeper now, or
// nil. Pip has those of the giants who still sleep.
func (g *game) gives(who string) *quest.Quest {
	return g.readyOf(func(q *quest.Quest) bool { return q.OfferedBy(g.quests.journal) == who })
}

// useQuest asks the server for what the prompt offers for a quest, and says
// whether there was anything.
func (g *game) useQuest() bool {
	h, ok := g.questHere()
	if g.pressedQuest(h, ok) {
		return true
	}
	if ok && (g.newHere() || g.oldFriend()) {
		g.openWake(wakeWhich) // Pip shows the lessons (quest_first.go)
		return true
	}
	for _, r := range h.ask {
		g.tell(r)
	}
	if h.do != nil {
		h.do()
	}
	return ok
}
