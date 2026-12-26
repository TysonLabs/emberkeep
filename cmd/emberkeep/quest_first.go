package main

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The new keeper's first minutes (#467, docs/quests.md, "A new keeper's
// first weapon"): Pip wakes by the hearth, says hello, and sends the keeper to
// the Starter Weapon Rack (rack.go). F by Pip brings a picture for each of the
// four lessons that give a weapon, and under them "I know all this!", for as
// long as the keeper is on no quest. In an old world, where the rack is far
// away, the pictures come by themselves after the hello. It is all the game's
// own talk: the server hears only what was picked.

// The talks of the wake, by what an answer leads to.
const (
	wakeHello  = "hello"
	wakeSpark  = "spark"
	wakeGood   = "good"
	wakeWhich  = "which" // its answers are the pictures
	wakeRack   = "rack"  // on the way to the Starter Weapon Rack
	wakePick   = "pick"  // at it: its answers are the weapons (rack.go)
	wakeKnows  = "knows"
	wakeBack   = "back"  // the hello to a keeper from before the lessons
	wakeKnown  = "known" // and what they hear when they know it all
	wakeKnowIt = "I know all this!"
)

func pipSays(text string) quest.Line { return quest.Line{Who: "pip", Text: text} }

// wakeTalks are what Pip says. The words are the script's,
// docs/quests/scripts/01-small_fire.md.
var wakeTalks = func() map[string]quest.Talk {
	more := pipSays("I fell out of a very old lantern. I was not pushed, I was leaning.")
	more.More = true
	return map[string]quest.Talk{
		wakeHello: {ID: wakeHello, Lines: []quest.Line{pipSays("Hello, very big person! Are you my keeper?")},
			Choices: []quest.Choice{{ID: wakeGood, Text: "I think so."}, {ID: wakeSpark, Text: "Are you a talking fire?"}}},
		wakeGood:  {ID: wakeGood, Lines: []quest.Line{pipSays("Good enough. I had a list, but it burned."), pipSays("I am Pip. I know everything, and I will teach you half."), more}},
		wakeSpark: {ID: wakeSpark, Lines: []quest.Line{pipSays("I am a spark. Fires are what I do when I grow up."), pipSays("I am Pip. I know everything, and I will teach you half."), more}},
		wakeWhich: {ID: wakeWhich, Lines: []quest.Line{pipSays("You need something to hold. Which lesson first?")}},
		wakeRack:  {ID: wakeRack, Lines: []quest.Line{pipSays("First, something to hold! There is a rack by the big fire. Follow the gold lights.")}},
		wakePick:  {ID: wakePick, Lines: []quest.Line{pipSays("Pick the one you like! I can teach you the others.")}},
		wakeBack:  {ID: wakeBack, Lines: []quest.Line{pipSays("There you are! I am Pip, and I look after your fire. I mostly do it by being it."), pipSays("I give lessons now. You may not need one, but I need a pupil.")}},
		wakeKnown: {ID: wakeKnown, Lines: []quest.Line{pipSays("Good. I would have had to look it up.")}},
		wakeKnows: {ID: wakeKnows, Lines: []quest.Line{pipSays("Oh. Then take the lot, and act surprised later.")}},
	}
}()

// Pip's hints on the pictures come by themselves, in seconds; with the last
// the first picture glows.
const (
	wakeNudge = 25.0
	wakeShow  = 50.0
)

const wakeNear = 24.0 // blocks from Pip, for the hello

// firstLessons gives the lessons a keeper with no weapon may start with, in
// the order of the quest book: those that give one and need nothing.
func (g *game) firstLessons() []*quest.Quest {
	var out []*quest.Quest
	for _, q := range g.questBook().Quests {
		if n := q.Needs; q.Rewards.Weapon != "" && q.Chapter == quest.Chapters[0].ID && len(n.Quests)+len(n.Any)+n.Level == 0 && n.Weapon == "" {
			out = append(out, q)
		}
	}
	slices.SortStableFunc(out, func(a, b *quest.Quest) int { return a.Order - b.Order })
	return out[:min(len(out), progress.Basics)]
}

// unarmed says whether the keeper has no weapon at all.
func (g *game) unarmed() bool { return !g.progress.Character.Armed() }

// newHere says whether Pip has yet to teach the keeper anything.
func (g *game) newHere() bool {
	j := g.quests.journal
	return g.quests.heard && len(j.Quests) == 0 && !j.KnowsAll && g.unarmed() && len(g.firstLessons()) > 0
}

// pipWakes says hello to a new keeper, once, when they stand by the hearth
// and nothing else has the screen.
func (g *game) pipWakes() {
	q := &g.quests
	if q.greeted || g.at.realm != proto.Land || q.talk != nil || !(g.newHere() || g.oldFriend() && !g.settings.SeenPip) || !g.questCalm() || g.flying {
		return
	}
	i := slices.IndexFunc(g.folk, func(s castSpot) bool { return s.Key == "pip" })
	if i < 0 || math.Hypot(g.folk[i].At[0]-g.player.Pos[0], g.folk[i].At[2]-g.player.Pos[2]) > wakeNear {
		return
	}
	q.greeted = true
	g.folk[i].Clip = castmodel.Wake
	g.folk[i].Beat++
	if g.oldFriend() {
		g.openWake(wakeBack)
		g.seenPip()
		return
	}
	g.openWake(wakeHello)
	g.seenPip() // who takes a weapon and goes hears no second hello
}

// openWake opens one of the wake's talks.
func (g *game) openWake(id string) {
	g.quests.talk = &questTalk{of: proto.TalkOpened{Who: "pip", Talk: id}, talk: wakeTalks[id], wake: true}
}

// wakeAnswer goes on from a talk of the wake: an answer's id, or "" at the
// end of one that asks nothing.
func (g *game) wakeAnswer(id string) {
	was := g.quests.talk.talk.ID
	g.closeTalk()
	switch {
	case id != "":
		g.openWake(id)
	case was == wakeGood || was == wakeSpark || was == wakeBack:
		g.afterHello()
	case was == wakeKnows || was == wakeKnown:
		g.tell(proto.QuestAct{Act: proto.QuestKnowAll})
	}
}

// afterHello goes on from Pip's hello: to the rack, or to the pictures.
func (g *game) afterHello() {
	if g.rackFirst() {
		g.openWake(wakeRack)
		return
	}
	g.openWake(wakeWhich)
}

// pickLesson takes the nth picture, from 1, or "I know all this!" after the
// last of them.
func (g *game) pickLesson(n int) {
	all := g.firstLessons()
	switch {
	case n >= 1 && n <= len(all):
		g.closeTalk()
		g.tell(proto.QuestAct{Act: proto.QuestTake, Quest: all[n-1].ID})
	case n == len(all)+1:
		g.closeTalk()
		if g.oldFriend() {
			g.openWake(wakeKnown)
			return
		}
		g.openWake(wakeKnows)
	}
}

// wakeLine is what Pip says over the pictures, once a while has passed.
func wakeLine(age float64, friend bool) string {
	switch {
	case friend && age < wakeNudge:
		return "Which lesson first? They are short, and I talk the whole time."
	case age >= wakeShow:
		return "Try the sword and shield! Click the first picture."
	case age >= wakeNudge:
		return "Pick any picture. They are all my best one."
	}
	return wakeTalks[wakeWhich].Lines[0].Text
}

// lessonPlan is where the pictures' parts are.
type lessonPlan struct {
	panel, face, text, know ui.Rect
	cards                   []ui.Rect
}

// planLessons places n pictures on a screen w by h: as large as they fit, in
// a row, with Pip's words over them.
func planLessons(w, h float32, n int) lessonPlan {
	const pad, gap, head, words = 24, 16, 96, 60
	card := min(210, (w-2*hudMargin-2*pad-float32(n-1)*gap)/float32(n))
	wide := float32(n)*card + float32(n-1)*gap + 2*pad
	tall := float32(pad + head + 12 + words + 16 + ui.ButtonHeight + pad)
	tall += min(card, h-2*hudMargin-tall)
	p := lessonPlan{panel: ui.Rect{X: (w - wide) / 2, Y: (h - tall) / 2, W: wide, H: tall}}
	x, y := p.panel.X+pad, p.panel.Y+pad
	p.face = ui.Rect{X: x, Y: y, W: head, H: head}
	p.text = ui.Rect{X: x + head + 16, Y: y, W: wide - 2*pad - head - 16, H: head}
	y += head + 12
	high := p.panel.Y + tall - pad - ui.ButtonHeight - 16 - y
	for i := range n {
		p.cards = append(p.cards, ui.Rect{X: x + float32(i)*(card+gap), Y: y, W: card, H: high})
	}
	p.know = ui.Rect{X: p.panel.X + (wide-260)/2, Y: y + high + 16, W: 260, H: ui.ButtonHeight}
	return p
}

// lessonName is what stands under the picture of a lesson: its weapon.
func lessonName(q *quest.Quest) string {
	f, _ := progress.TypeByID(q.Rewards.Weapon)
	return weaponName(f)
}

// During the click delay the disabled buttons report no hover. Remember
// where the pointer already rests without enabling clicks or changing the art.
func (t *questTalk) markLesson(k *ui.Kit, r ui.Rect, answer int, over, ring bool) {
	if t.age < talkGrace {
		x, y, _ := k.Pointer()
		over = r.Has(x, y)
	}
	t.marks(questKey{answer: answer}, over, ring)
}

// drawLessons draws the pictures of the lessons. It is false for any other
// talk.
func (s *scene) drawLessons(g *game) bool {
	t := g.quests.talk
	if !t.wake || t.talk.ID != wakeWhich {
		return false
	}
	k := s.hud
	all := g.firstLessons()
	p := planLessons(k.W(), k.H(), len(all))
	k.SolidFrame(p.panel)
	s.drawFace(g, "pip", p.face)
	k.Label(p.text.X, p.text.Y+4, g.castName("pip"), ui.Dialog, ui.Strong, ui.Gold)
	y := p.text.Y + 38
	for _, l := range ui.Wrap(wakeLine(t.age, g.oldFriend()), p.text.W, func(w string) float32 { return k.Measure(w, ui.Heading, ui.Plain) }) {
		k.Label(p.text.X, y, l, ui.Heading, ui.Plain, ui.Text)
		y += talkLine
	}
	ready := t.age >= talkGrace
	for i, q := range all {
		r := p.cards[i]
		used, over := k.Pressed(r, ready)
		t.markLesson(k, r, i+1, over, false)
		edge, fill := ui.Border, ui.PanelRaised
		if over {
			edge, fill = ui.Gold, ui.PanelActive
		}
		if i == 0 && t.age >= wakeShow {
			edge = ui.Gold // the answer: this one
			if g.settings.ReducedMotion || math.Mod(t.age, 1.2) < 0.7 {
				fill = fadedBy(ui.Gold, 0.3)
			}
		}
		k.Box(r, fill, edge, ui.SelectWidth)
		side := min(r.W-24, r.H-84)
		drawQuestPicture(k, questPicture(q.Icon, q.Rewards.Weapon), r.X+(r.W-side)/2, r.Y+12, side, 1, 1)
		k.LabelIn(ui.Rect{X: r.X, Y: r.Y + r.H - 66, W: r.W, H: 24}, fitIn(k, lessonName(q), ui.Heading, ui.Strong, r.W-12), ui.Heading, ui.Strong, ui.Cream)
		k.LabelIn(ui.Rect{X: r.X, Y: r.Y + r.H - 38, W: r.W, H: 22}, fitIn(k, q.Name, ui.Small, ui.Plain, r.W-12), ui.Small, ui.Plain, ui.TextDim)
		k.KeyCap(r.X+8, r.Y+8, string(rune('1'+i)))
		if used {
			g.pickLesson(i + 1)
			return true
		}
	}
	know := k.Button(p.know, wakeKnowIt, ui.Quiet, ready)
	over, ring := k.Marked()
	t.markLesson(k, p.know, len(all)+1, over, ring)
	if know {
		g.pickLesson(len(all) + 1)
	}
	return true
}

// --- On the party page ---

// partyLesson gives the lesson that has a keeper with no weapon ready for
// their party soonest: one for a weapon that nobody in it holds yet. nil when
// they have a weapon, or are on a lesson.
func (g *game) partyLesson() *quest.Quest {
	if !g.unarmed() {
		return nil
	}
	held := map[string]bool{}
	for _, m := range g.party.Members {
		if m.Who != me && m.Weapon.Built() {
			held[m.Weapon.ID()] = true
		}
	}
	var out *quest.Quest
	for _, q := range g.firstLessons() {
		if _, on := g.quests.journal.Quest(q.ID); on {
			return nil
		}
		if out == nil && !held[q.Rewards.Weapon] {
			out = q
		}
	}
	return out
}

// drawPartyLesson draws, in the place of Start, the lesson a keeper with no
// weapon does first, and says so in a line at x, y. It is false for a keeper
// who has one, or who has no lesson to take.
func (s *scene) drawPartyLesson(g *game, x, y, wide float32, button ui.Rect) bool {
	q := g.partyLesson()
	if q == nil {
		return false
	}
	k := s.hud
	f, _ := progress.TypeByID(q.Rewards.Weapon)
	words := "One short lesson with Pip, and you are ready. You get the " + weaponName(f) + "."
	k.Label(x, y+2, fitIn(k, words, ui.Small, ui.Strong, wide), ui.Small, ui.Strong, ui.Gold)
	if k.Button(button, "Learn it!", ui.Primary, !g.busy()) {
		g.tell(proto.QuestAct{Act: proto.QuestTake, Quest: q.ID})
		g.guide.party, g.partyNote = "", partyNote{}
		if g.at.menu {
			g.toggleGuide()
		}
	}
	return true
}
