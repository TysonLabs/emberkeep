package main

import (
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Talk (#464, docs/ui.md "Quests"): a big bubble at the foot of the screen
// with the speaker's face, their name, at most two short sentences and big
// answers. It never covers the middle of the screen, and Esc or Skip always
// ends it. The game turns the bubbles at its keeper's own speed and tells
// the server only that the talk is over. A small bubble stands over its
// speaker, turns by itself and takes nothing.

// questTalk is a talk being read.
type questTalk struct {
	of   proto.TalkOpened
	talk quest.Talk
	at   int     // the line showing
	age  float64 // how long that line has shown
	open float64 // how long the talk has
	wake bool    // the game's own, as Pip wakes (quest_first.go)
	mark int     // the answer that is pointed at, as drawn (audio_answers.go)
}

// talkGrace is how long a bubble shows before it takes a key or a click:
// the click that was a blow is not an answer.
const talkGrace = 0.3

// spaceGrace is how long a talk or the end of a quest shows before Space goes
// on for the first time: until then it was the key to jump, and a player who
// was jumping has not read a word yet. From line to line it is talkGrace.
const spaceGrace = 0.7

// questBubble is a small bubble: what it says, a line at a time, by whom.
type questBubble struct {
	who   string
	lines []string
	said  []quest.Line // the same lines as the file has them; a hint has none
	age   float64
	over  proto.TalkOpened // the small talk it is, to say when it is over
	voice string           // the id of a hint's recording (audio_voices.go)
}

// bubbleTime is how long a small bubble shows a line: long enough to read
// slowly.
func bubbleTime(line string) float64 { return 2.5 + float64(len(line))/14 }

// openTalk takes a talk the server opened.
func (g *game) openTalk(e proto.TalkOpened) {
	q := &g.quests
	b := g.questBook().Quest(e.Quest)
	if b == nil {
		return
	}
	t, ok := b.Talk(e.Talk)
	if !ok {
		return
	}
	t = t.For(g.quests.journal) // quest.Line.When
	if e.Small {
		var lines []string
		var said []quest.Line
		for _, l := range t.Lines {
			if !l.More {
				lines, said = append(lines, l.Text), append(said, l)
			}
		}
		who := e.Who
		if who == "" {
			who = t.Lines[0].Who
		}
		q.bubbles = append(q.bubbles, questBubble{who: who, lines: lines, said: said, over: e})
		return
	}
	// The server has one talk open at a time: this is the one now. Told of
	// the one being read, the keeper reads on.
	if q.talk == nil || q.talk.of != e {
		q.talk = &questTalk{of: e, talk: t}
	}
}

// talkOpen says whether a talk has the screen. It waits while the keeper is
// in a fight, on the way, or in a menu, and goes on where it was.
func (g *game) talkOpen() bool {
	return g.quests.talk != nil && g.questCalm() && !g.rewardFirst()
}

// rewardFirst says whether the end of a quest waits while the talk is
// already of the next one: what the keeper won comes first.
func (g *game) rewardFirst() bool {
	q := &g.quests
	return len(q.rewards) > 0 && q.talk != nil && !q.talk.wake && q.talk.of.Quest != q.rewards[0].Quest
}

// questCalm says whether a screen of the quests may take the screen now.
func (g *game) questCalm() bool {
	return g.quests.calmIn == 0 && !g.marks.asking && !g.downed() && !g.busy() && !g.at.menu && !g.menu.open && g.rpg.open == rpgNone &&
		!g.sparUI.open() && g.spar == nil && !g.library.open && !g.dungeonModal()
}

// line gives the line showing.
func (t *questTalk) line() quest.Line { return t.talk.Lines[t.at] }

// more says whether "Tell me more" has something behind this line.
func (t *questTalk) more() bool {
	return !t.line().More && t.at+1 < len(t.talk.Lines) && t.talk.Lines[t.at+1].More
}

// after gives the line that Next goes to, or -1 at the end of the talk. In
// the extra lore it reads on; from a plain line it passes the extra by.
func (t *questTalk) after() int {
	for i := t.at + 1; i < len(t.talk.Lines); i++ {
		if !t.talk.Lines[i].More || t.line().More {
			return i
		}
	}
	return -1
}

// answers gives the answers showing: a talk's, at its last line, that this
// keeper may give.
func (g *game) answers() []quest.Choice {
	t := g.quests.talk
	if t.after() >= 0 {
		return nil
	}
	return t.talk.Offered(g.quests.journal)
}

// pressTalk does what a key or a button does in a talk.
func (g *game) pressTalk(k questKey) {
	t := g.quests.talk
	if k.space && t.open < spaceGrace {
		return
	}
	if t.waiting() {
		if t.age >= talkGrace && k != (questKey{}) {
			g.skipWait() // quest_people.go
		}
		return
	}
	if t.age < t.line().Wait+talkGrace {
		return
	}
	answers := g.answers()
	if t.wake && t.talk.ID == wakeWhich {
		g.pickLesson(k.answer)
		return
	}
	if t.wake && t.talk.ID == wakePick {
		g.pickFirst(k.answer)
		return
	}
	switch {
	case k.more && t.more():
		t.at, t.age = t.at+1, 0
	case k.answer >= 1 && k.answer <= len(answers):
		c := answers[k.answer-1]
		if t.wake {
			g.wakeAnswer(c.ID)
			return
		}
		g.tell(proto.TalkAct{Act: proto.TalkAnswer, Who: t.of.Who, Quest: t.of.Quest, Talk: t.of.Talk, Choice: c.ID})
		g.answerOf(proto.TalkAnswered{Who: me, Quest: t.of.Quest, Talk: t.of.Talk, Choice: c.ID})
		g.closeTalk() // the server opens the talk it leads to
	case k.next && t.after() >= 0:
		t.at, t.age = t.after(), 0
	case k.next && len(answers) == 0 && t.wake:
		g.wakeAnswer("")
	case k.next && len(answers) == 0:
		g.skipTalk()
	}
}

// skipTalk ends the talk, read or not, and tells the server so.
func (g *game) skipTalk() {
	t := g.quests.talk
	if t == nil {
		return
	}
	if t.wake {
		if t.talk.ID == wakeKnows || t.talk.ID == wakeKnown {
			g.wakeAnswer("") // it was asked for
			return
		}
		g.closeTalk()
		switch t.talk.ID {
		case wakeRack, wakePick: // the way and the prompt are still there
		case wakeWhich:
			if g.oldFriend() {
				g.quests.notNow = true // quest_ready.go
			}
		default:
			g.afterHello() // the words may be skipped, and not what they lead to
		}
		return
	}
	g.tell(proto.TalkAct{Act: proto.TalkEnd, Who: t.of.Who, Quest: t.of.Quest, Talk: t.of.Talk})
	g.closeTalk()
}

// closeTalk takes the talk off the screen. The click that ended it is not
// also a blow.
func (g *game) closeTalk() {
	g.quests.talk = nil
	g.settle()
}

// passTalk lets dt seconds pass for the talk and the small bubbles.
func (g *game) passTalk(dt float64) {
	q := &g.quests
	if g.talkOpen() {
		q.talk.age += dt
		q.talk.open += dt
		g.lineBegins(q.talk.line(), q.talk.age-dt, q.talk.age)
	}
	if len(q.bubbles) == 0 || g.inMenu() || g.busy() {
		return // it waits until it can be read and heard
	}
	b := &q.bubbles[0]
	b.age += dt
	g.lineBegins(b.line(), b.age-dt, b.age)
	if b.age < b.line().Wait+bubbleTime(b.lines[0]) || g.snd.stillSays(g, b) {
		return
	}
	if b.lines, b.age = b.lines[1:], 0; len(b.lines) > 0 {
		return
	}
	if b.over.Talk != "" {
		g.tell(proto.TalkAct{Act: proto.TalkEnd, Who: b.over.Who, Quest: b.over.Quest, Talk: b.over.Talk})
	}
	q.bubbles = q.bubbles[1:]
}

// --- As drawn ---

// The talk's sizes, in design units.
const (
	talkWide   = 860
	talkFace   = 136
	talkPad    = 20
	talkLine   = 28 // a line of the words, in Heading
	talkButton = 48
	talkGap    = 8
	talkFoot   = 20 // from the foot of the screen
)

// talkPlan is where a talk's parts are.
type talkPlan struct {
	panel, face, skip ui.Rect
	name, text        ui.Rect // text is as wide as its lines may be
	buttons           []ui.Rect
}

// planTalk places a talk on a screen w by h: lines of words, and buttons,
// an answer each when answers is set, side by side when they are short
// enough (widest is the widest of them, with its number).
func planTalk(w, h float32, lines, buttons int, answers bool, widest float32) talkPlan {
	var p talkPlan
	wide := min(talkWide, w-2*hudMargin)
	left := talkPad + talkFace + talkPad
	room := wide - float32(left) - talkPad
	words := float32(32 + lines*talkLine + 12)
	cols := 1
	switch {
	case !answers:
		cols = max(1, buttons)
	case buttons > 1 && widest <= (room-talkGap)/2:
		cols = 2
	}
	rows := (buttons + cols - 1) / cols
	tall := talkPad + words + float32(rows)*(talkButton+talkGap) - talkGap + talkPad
	tall = max(tall, talkFace+2*talkPad)
	p.panel = ui.Rect{X: (w - wide) / 2, Y: h - talkFoot - tall, W: wide, H: tall}
	p.face = ui.Rect{X: p.panel.X + talkPad, Y: p.panel.Y + (tall-talkFace)/2, W: talkFace, H: talkFace}
	x, y := p.panel.X+float32(left), p.panel.Y+talkPad
	p.skip = ui.Rect{X: p.panel.X + wide - talkPad - 112, Y: y - 8, W: 112, H: 32}
	p.name = ui.Rect{X: x, Y: y - 4, W: room - 120, H: 28}
	p.text = ui.Rect{X: x, Y: y + 32, W: room, H: float32(lines * talkLine)}
	bw := (room - float32(cols-1)*talkGap) / float32(cols)
	by := p.panel.Y + tall - talkPad - float32(rows)*(talkButton+talkGap) + talkGap
	for i := range buttons {
		p.buttons = append(p.buttons, ui.Rect{X: x + float32(i%cols)*(bw+talkGap), Y: by + float32(i/cols)*(talkButton+talkGap), W: bw, H: talkButton})
	}
	return p
}

// drawTalk draws the talk that has the screen.
func (s *scene) drawTalk(g *game) {
	if t := g.quests.talk; t != nil {
		t.mark = markNone
	}
	if !g.talkOpen() {
		return
	}
	if s.drawLessons(g) || s.drawRack(g) {
		return
	}
	k, t := s.hud, g.quests.talk
	measure := func(size ui.Size, face ui.Face) func(string) float32 {
		return func(w string) float32 { return k.Measure(w, size, face) }
	}
	room := min(talkWide, k.W()-2*hudMargin) - 3*talkPad - talkFace
	lines := ui.Wrap(t.line().Text, room, measure(ui.Heading, ui.Plain))
	answers := g.answers()
	n, widest := len(answers), float32(0)
	for _, a := range answers {
		widest = max(widest, k.Measure(a.Text, ui.Body, ui.Strong)+72)
	}
	more := t.more()
	if n == 0 {
		n = 1
		if more {
			n = 2
		}
	} else if more {
		n++
	}
	p := planTalk(k.W(), k.H(), len(lines), n, len(answers) > 0, max(widest, k.Measure(tellMore, ui.Body, ui.Strong)+72))
	k.SolidFrame(p.panel)
	s.drawFace(g, t.line().Who, p.face)
	name := g.castName(t.line().Who)
	k.Label(p.name.X, p.name.Y, name, ui.Dialog, ui.Strong, ui.Gold)
	if g.farOff(t.line().Who) {
		k.Label(p.name.X+k.Measure(name, ui.Dialog, ui.Strong)+14, p.name.Y+7, fromFar, ui.Body, ui.Plain, ui.TextDim)
	}
	y := p.text.Y
	if t.waiting() { // a dot more each part of a second, as someone who thinks
		for i := range 1 + int(t.age/0.4)%3 {
			k.Box(ui.Rect{X: p.text.X + float32(i)*20, Y: p.text.Y + 8, W: 10, H: 10}, ui.Gold, ui.Gold, 0)
		}
		lines = nil
	}
	for _, l := range lines {
		k.Label(p.text.X, y, l, ui.Heading, ui.Plain, ui.Text)
		y += talkLine
	}
	// Skip stands in its corner in every bubble.
	cap := k.KeyCapWidth("Esc")
	if used, over := k.Pressed(p.skip, true); used {
		g.skipTalk()
		return
	} else if over {
		k.Box(p.skip, ui.PanelActive, ui.Gold, ui.BorderWidth)
	}
	k.KeyCap(p.skip.X+p.skip.W-8-cap, p.skip.Y+4, "Esc")
	k.Label(p.skip.X+p.skip.W-16-cap-k.Measure("Skip", ui.Body, ui.Plain), p.skip.Y+(32-float32(ui.Body))/2-1, "Skip", ui.Body, ui.Plain, ui.TextDim)

	if t.waiting() {
		return // Space goes on
	}

	press := func(r ui.Rect, key, words string, kind ui.Kind, do questKey) bool {
		used := k.ButtonArt(r, words, ui.Heading, kind, true, 0, nil)
		over, ring := k.Marked()
		t.marks(do, over, ring)
		cw := k.KeyCapWidth(key)
		box := ui.Rect{X: r.X + 10, Y: r.Y + (r.H-24)/2, W: cw, H: 24}
		k.Box(box, ui.CapFill, ui.CapFill, 0)
		k.KeyCap(box.X, box.Y, key)
		if used {
			g.pressTalk(do)
		}
		return used
	}
	b := p.buttons
	if len(answers) == 0 {
		words := "Next"
		if t.after() < 0 {
			words = "Bye!"
		}
		if t.wake {
			words = "Next"
		}
		if more {
			if press(b[0], "M", tellMore, ui.Quiet, questKey{more: true}) {
				return
			}
			b = b[1:]
		}
		press(b[0], "Space", words, ui.Primary, questKey{next: true})
		return
	}
	for i, a := range answers {
		if i == 0 && g.glowsFirst() {
			k.Box(b[i].Inset(-4), fadedBy(ui.Cream, 0.25), ui.Cream, ui.SelectWidth)
		}
		if press(b[i], fmt.Sprint(i+1), fitIn(k, a.Text, ui.Heading, ui.Strong, b[i].W-88), answerKind(i, len(answers), g.glowsFirst()), questKey{answer: i + 1}) {
			return
		}
	}
	if more {
		press(b[len(answers)], "M", tellMore, ui.Quiet, questKey{more: true})
	}
}

// answerKind gives the look of answer i of n. One answer alone is the way on,
// in copper. Several are equals, so that no colour says which is right,
// until the answer was shown: that is the first (#542).
func answerKind(i, n int, shown bool) ui.Kind {
	if n == 1 || i == 0 && shown {
		return ui.Primary
	}
	return ui.Quiet
}

// tellMore are the words of the button for the extra lore.
const tellMore = "Tell me more"

// bookKeys is the line of keys at the foot of the quest book, with the one
// that a talk wants.
const bookKeys = "Arrow keys choose. Esc goes back. Tab closes. In play the dot key turns the trail on and off. In a talk Space goes on."

// fromFar stands beside the name of one who calls from far off.
const fromFar = "from far off"

// bubbleAt gives where in the world a small bubble's tail points: over the
// head of its speaker. ok is false when they are not here.
func (g *game) bubbleAt(who string) (at [3]float64, ok bool) {
	i := slices.IndexFunc(g.folk, func(c castSpot) bool { return c.Key == who && !c.Asleep })
	if i < 0 {
		return at, false
	}
	c := g.folk[i]
	return [3]float64{c.At[0], c.At[1] + castHead(c), c.At[2]}, true
}

// castHead is how high over the ground a pin or a bubble stands over one of
// the cast, in blocks: over the head, as they stand, kneel or sit.
func castHead(c castSpot) float64 {
	cast, err := castmodel.Shipped()
	if err != nil {
		return 4
	}
	f := cast.Figure(c.Who)
	if f == nil {
		return 4
	}
	tall := f.Top
	if c.Rest != castmodel.Stand || c.Near && tall > castTall {
		tall *= 0.8
	}
	return tall*c.scale() + 0.6
}

// drawQuestBubble draws the small bubble that shows: over its speaker when
// they are here and in sight, else as a caption with their face over the
// action bar.
func (s *scene) drawQuestBubble(g *game, cam *flycam.Camera) {
	q := &g.quests
	if len(q.bubbles) == 0 || g.questModal() || g.inMenu() || g.busy() {
		return
	}
	b := q.bubbles[0]
	if b.waiting() {
		return
	}
	k, who := s.hud, b.speaker()
	alpha := float32(math.Min(1, (b.age-b.line().Wait)/0.15))
	if g.settings.ReducedMotion {
		alpha = 1
	}
	const pad, face, line = 14, 56, 22
	lines := ui.Wrap(b.lines[0], 420, func(t string) float32 { return k.Measure(t, ui.Body, ui.Strong) })
	wide := float32(0)
	for _, l := range lines {
		wide = max(wide, k.Measure(l, ui.Body, ui.Strong))
	}
	name := g.castName(who)
	if g.farOff(who) {
		name += ", " + fromFar
	}
	wide = max(wide, k.Measure(name, ui.Small, ui.Strong))
	tall := max(face, 20+float32(len(lines))*line) + 2*pad
	r := ui.Rect{W: pad + face + pad + wide + pad, H: tall}
	tail := false
	if at, ok := g.bubbleAt(who); ok && cam != nil && fallenMark(cam, at) && g.sees3(at) {
		p := rl.GetWorldToScreen(rl.NewVector3(float32(at[0]), float32(at[1]), float32(at[2])), sparLens(cam))
		r.X, r.Y = p.X/k.Scale()-r.W/2, p.Y/k.Scale()-r.H-10
		// It hangs on to its speaker only while it is whole on the screen,
		// and clear of the objective at the top.
		tail = r.X >= hudMargin && r.X+r.W <= k.W()-hudMargin && r.Y >= hudMargin+questLineTall && r.Y+r.H < fightBandTop(k.H())-40
	}
	if !tail {
		r.X, r.Y = (k.W()-r.W)/2, ui.PromptAbove(fightBandTop(k.H()), r.W, k.W()).Y-barGap-r.H
	}
	body, edge := fadedBy(ui.Panel, alpha), fadedBy(ui.Border, alpha)
	k.Box(r, body, edge, ui.BorderWidth)
	if tail {
		x, y, sc := r.X+r.W/2, r.Y+r.H, k.Scale()
		rl.DrawTriangle(rl.NewVector2((x-9)*sc, y*sc), rl.NewVector2(x*sc, (y+10)*sc), rl.NewVector2((x+9)*sc, y*sc), edge)
	}
	s.drawFace(g, who, ui.Rect{X: r.X + pad, Y: r.Y + (r.H-face)/2, W: face, H: face})
	x, y := r.X+pad+face+pad, r.Y+(r.H-20-float32(len(lines))*line)/2
	k.Label(x, y, name, ui.Small, ui.Strong, fadedBy(ui.Gold, alpha))
	for i, l := range lines {
		k.Label(x, y+20+float32(i)*line, l, ui.Body, ui.Strong, fadedBy(ui.Text, alpha))
	}
}
