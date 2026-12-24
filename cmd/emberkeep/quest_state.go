package main

import (
	"math"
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
	heard   bool // a journal has come
	entered int  // the world the props and marker are of (game.entered)

	marker proto.QuestMarker
	props  map[questThing]proto.QuestProp

	talk    *questTalk         // the talk on the screen, or waiting for a calm moment
	waiting []proto.TalkOpened // talks that opened while another was
	bubbles []questBubble      // small bubbles, one after the other
	rewards []proto.QuestReward
	// rewardAge is how long the first of rewards has shown.
	rewardAge float64
	// calmIn is how long until the keeper has been unhurt long enough for a
	// talk.
	calmIn float64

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

	log   questLog
	trail questTrail
	age   float64 // seconds, for what moves by itself
}

// questThing names one of a quest's things.
type questThing struct {
	quest, prop string
	spot        int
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

// questBook gives the quest files.
func (g *game) questBook() *quest.Book {
	if g.quests.book != nil {
		return g.quests.book
	}
	return quest.Built()
}

// objective is what a keeper is to do now.
type objective struct {
	quest *quest.Quest
	step  *quest.Step
	// count of of are done; of is 0 or 1 when there is nothing to count.
	count, of int
}

// stepCount gives how many things a step asks for, or 0.
func stepCount(s *quest.Step) int {
	foes := func(l []quest.Foe) (n int) {
		for _, f := range l {
			n += f.Count
		}
		return n
	}
	switch {
	case s.Find != nil:
		return s.Find.Count
	case s.Carry != nil:
		return s.Carry.Count
	case s.Use != nil:
		return s.Use.Count
	case s.Order != nil:
		return len(s.Order.Spots)
	case s.Match != nil:
		return len(s.Match.Pairs)
	case s.Defeat != nil:
		return foes(s.Defeat.Foes)
	case s.Protect != nil:
		return len(s.Protect.Waves)
	case s.Chase != nil:
		return s.Chase.Catches
	case s.Build != nil:
		return len(s.Build.Checks)
	}
	return 0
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
	}
	if first || !had {
		return
	}
	if same {
		if now.count > was.count {
			q.popLeft = questPopTime
		}
		return
	}
	// Another quest followed is no step done.
	if e, _ := j.Quest(was.quest.ID); e.Done || e.Step != was.step.ID && old.Following == j.Following {
		was.count = was.of
		q.done, q.doneLeft = was, questTickTime
		q.bubbles = nil // hints of a step that is over
	}
}

// questHears takes an event of the quests, and says whether it was one.
func (g *game) questHears(e proto.Event) bool {
	q := &g.quests
	if q.entered != g.entered {
		// Another world: nothing the last one had is here.
		q.entered = g.entered
		q.marker, q.props = proto.QuestMarker{}, nil
		q.trail = questTrail{}
	}
	switch e := e.(type) {
	case proto.Journal:
		g.learnJournal(e.Journal)
	case proto.QuestNote:
		g.questNote(e)
	case proto.TalkOpened:
		g.openTalk(e)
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
	case proto.SceneState:
		// A set piece's own screens come with the quest that has one.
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
	name := ""
	book := g.questBook().Quest(e.Quest)
	if book != nil {
		name = book.Name
	}
	toast := func(words, hint string) {
		g.gear.toasts = append(g.gear.toasts, toast{kind: toastBounty, words: words, hint: hint})
	}
	switch e.Note {
	case proto.NoteQuestTaken:
		toast("New quest!", name)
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
		g.say("Almost! Try again.")
	case proto.NoteQuestJoined:
		toast(who+" is on this quest too!", name)
	case proto.NoteQuestNudge, proto.NoteQuestShow:
		o, ok := g.objective()
		if !ok || o.quest.ID != e.Quest || o.step.ID != e.Step {
			return // an old hint: the keeper has moved on
		}
		hint := o.step.Hints.Nudge
		if e.Note == proto.NoteQuestShow {
			hint, q.shown = o.step.Hints.Show, true
		}
		q.bubbles = append(q.bubbles, questBubble{who: "pip", lines: []string{hint}})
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
	g.passTrail(dt)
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
	answer     int // 1 to 6, 0 for none
}

// pressQuest does what a key does in a talk or at the end of a quest.
func (g *game) pressQuest(k questKey) {
	switch {
	case g.talkOpen():
		g.pressTalk(k)
	case g.rewardOpen() && k.next:
		g.closeReward()
	}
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

// questHere is what the Tab prompt offers for a quest: its words, and what
// it asks the server.
type questHere struct {
	word string
	ask  proto.Request
}

// questHere gives what the player may do for a quest where they stand: put
// down what they carry at its place, take or use a thing, or talk to the
// one the quest wants, or to one who has a quest to give.
func (g *game) questHere() (questHere, bool) {
	q := &g.quests
	if g.busy() || g.flying {
		return questHere{}, false
	}
	p := g.player.Pos
	near := func(at [3]float64, reach float64) (float64, bool) {
		d := math.Hypot(at[0]-p[0], at[2]-p[2])
		return d, d <= reach && math.Abs(at[1]-p[1]) <= questHigh
	}
	o, on := g.objective()
	if on {
		best, found := math.Inf(1), questHere{}
		for _, t := range q.props {
			if t.Quest != o.quest.ID {
				continue
			}
			prop, ok := o.quest.Prop(t.Prop)
			if !ok {
				continue
			}
			act := proto.PropAct{Quest: t.Quest, Prop: t.Prop, Spot: t.Spot, At: p}
			switch {
			case t.State == proto.PropCarried && t.Who == me:
				for _, m := range q.marker.Marks {
					if d, ok := near(m, math.Max(q.marker.Within, questThingReach)); ok && d < best {
						act.Act = proto.PropPut
						best, found = d, questHere{"Put down " + prop.Name, act}
					}
				}
			case t.State == proto.PropHere:
				d, ok := near(t.Pos, questThingReach)
				if !ok || d >= best {
					continue
				}
				word := "Pick up "
				act.Act = proto.PropTake
				if o.step.Kind == quest.KindUse || o.step.Kind == quest.KindOrder {
					word, act.Act = "Use ", proto.PropUse
				} else if o.step.Kind == quest.KindChase {
					word = "Catch "
				}
				best, found = d, questHere{word + prop.Name, act}
			}
		}
		if !math.IsInf(best, 1) {
			return found, true
		}
	}
	best, found := math.Inf(1), questHere{}
	for _, c := range g.folk {
		who, reach := c.Key, questTalkReach
		if who == "pip" {
			reach = questPipReach
		}
		if c.Asleep {
			continue
		}
		d, ok := near(c.At, reach)
		if !ok || d >= best {
			continue
		}
		if id, wants := g.wantsTalk(who); wants {
			best, found = d, questHere{"Talk to " + g.castName(who), proto.TalkAct{Act: proto.TalkStart, Who: who, Quest: id}}
		}
	}
	return found, !math.IsInf(best, 1)
}

// wantsTalk says whether one of the cast has something to say to this
// keeper now, and of which quest: the step waits for them, or they have a
// quest the keeper may take.
func (g *game) wantsTalk(who string) (id string, ok bool) {
	if o, on := g.objective(); on {
		if s := o.step; s.Talk != nil && s.Talk.Who == who || s.Choose != nil && s.Choose.Who == who {
			return o.quest.ID, true
		}
	}
	for _, q := range g.questBook().Quests {
		if q.Giver == who && g.standing(q).state == questReady {
			return q.ID, true
		}
	}
	return "", false
}

// useQuest asks the server for what the prompt offers for a quest, and says
// whether there was anything.
func (g *game) useQuest() bool {
	h, ok := g.questHere()
	if ok {
		g.tell(h.ask)
	}
	return ok
}
