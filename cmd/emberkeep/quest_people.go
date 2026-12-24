package main

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Talk and people since 2.4 (#470, #471; docs/quests.md "Talk and people"):
// a pause before a line with its sound and its small picture, a voice from
// far off, a camera that looks up at a face, what the friends answered, and
// people and things that walk. All of it is in the quest files; nothing here
// knows a quest.

// questPeople is what the screens keep of that.
type questPeople struct {
	// sound is the sound event of a line, and sounds how many there were:
	// the director plays it as the number goes up (audio_menus.go).
	sound  string
	sounds int
	// edge is the picture at the edge of the screen, for edgeLeft more.
	edge     string
	edgeLeft float64
	// looked is the step whose places the camera looked at, look where they
	// are, lookEach how long it looks at each, lookAge how long it has looked,
	// and lookFrom where the keeper stood. lookStep is the step they are on,
	// and lookStepAge how long.
	looked, lookStep string
	lookStepAge      float64
	lookEach         float64
	look             [][3]float64
	lookAge          float64
	lookFrom         [3]float64
	answers          []friendAnswer
	glides           map[questThing]glide
}

// friendAnswer is what a keeper on the same quest answered in a talk.
type friendAnswer struct {
	who                     int
	name, text, quest, talk string
	at                      float64 // by the quests' age
}

const (
	// lineBeat is how far into a pause its sound and its picture come:
	// first nothing, and then the crash.
	lineBeat = 0.8
	// edgeTime is how long the picture at the edge shows.
	edgeTime = 4.0
	// farVoice is from how far a voice is one from far off, in blocks.
	farVoice = 48.0
	// lookEach is how long the camera looks at each place when the step does
	// not say, and lookTurn how long it takes to turn there and back.
	lookEach, lookTurn = 2.2, 0.6
	// answersFor is how long the answers of the friends show after the last.
	answersFor = 8.0
)

// waiting says whether the pause before the line is still on.
func (t *questTalk) waiting() bool { return t.age < t.line().Wait }

// line gives the line of a small bubble that shows or waits. A hint has only
// its words.
func (b *questBubble) line() quest.Line {
	if n := len(b.said) - len(b.lines); n >= 0 && n < len(b.said) {
		return b.said[n]
	}
	return quest.Line{Who: b.who, Text: b.lines[0]}
}

func (b *questBubble) waiting() bool { return b.age < b.line().Wait }

// speaker gives who says the line that shows.
func (b *questBubble) speaker() string { return b.line().Who }

// lineBegins gives a line its sound and its picture as its time goes from one
// moment to another.
func (g *game) lineBegins(l quest.Line, from, to float64) {
	p, beat := &g.quests.people, min(l.Wait, lineBeat)
	if from > beat || to <= beat {
		return
	}
	if l.Cue != "" {
		p.sound, p.sounds = l.Cue, p.sounds+1
	}
	if l.Picture != "" {
		p.edge, p.edgeLeft = l.Picture, edgeTime
	}
}

// skipWait ends the pause before the line of the talk. Its sound is heard all
// the same: it is what the next words are about.
func (g *game) skipWait() {
	t := g.quests.talk
	g.lineBegins(t.line(), t.age, t.line().Wait+0.001)
	t.age = t.line().Wait
}

// farOff says whether a voice comes from far off. Pip is always about.
func (g *game) farOff(who string) bool {
	if who == "pip" {
		return false
	}
	p := g.player.Pos
	return slices.ContainsFunc(g.folk, func(c castSpot) bool {
		return c.Key == who && dist3(c.At, p) > farVoice
	})
}

func dist3(a, b [3]float64) float64 {
	return math.Sqrt(sq(a[0]-b[0]) + sq(a[1]-b[1]) + sq(a[2]-b[2]))
}

// passPeople lets dt seconds pass.
func (g *game) passPeople(dt float64) {
	p := &g.quests.people
	p.edgeLeft = max(0, p.edgeLeft-dt)
	p.answers = slices.DeleteFunc(p.answers, func(a friendAnswer) bool {
		t := g.quests.talk
		return g.quests.age-a.at > answersFor && (t == nil || t.of.Quest != a.quest || t.of.Talk != a.talk)
	})
	g.passLook(dt)
}

// --- The camera looks ---

// passLook begins and ends the look at the places of a step: as its talk is
// on the screen, or for any other step as it starts. A keeper who walks away
// has seen enough.
func (g *game) passLook(dt float64) {
	p := &g.quests.people
	o, ok := g.objective()
	step := ""
	if ok {
		step = o.quest.ID + " " + o.step.ID
	}
	if p.lookStep != step {
		p.lookStep, p.lookStepAge = step, 0
	}
	p.lookStepAge += dt
	if len(p.look) > 0 {
		p.lookAge += dt
		if p.lookAge >= float64(len(p.look))*p.lookEach || dist3(p.lookFrom, g.player.Pos) > 1 {
			p.look = nil
		}
		return
	}
	if !ok || len(o.step.Look) == 0 || p.lookStepAge < o.step.LookAfter || g.quests.doneLeft > 0 || g.busy() {
		return
	}
	if p.looked == step {
		return
	}
	if talkStep(o) != "" && (!g.talkOpen() || g.quests.talk.of.Quest != o.quest.ID) {
		return
	}
	var at [][3]float64
	for _, l := range o.step.Look {
		if to, ok := g.placeOf(l); ok {
			at = append(at, to)
		}
	}
	if len(at) > 0 { // else they are not in that world yet
		p.looked, p.look, p.lookAge, p.lookFrom = step, at, 0, g.player.Pos
		if p.lookEach = o.step.LookFor; p.lookEach == 0 {
			p.lookEach = lookEach
		}
	}
}

// placeOf gives where a place of a quest file is in the world the keeper is
// in; ok is false when it is in another.
func (g *game) placeOf(l quest.Place) (at [3]float64, ok bool) {
	switch {
	case l.Near != "":
		return g.bubbleAt(l.Near)
	case l.At == nil:
		return at, false
	case l.In == quest.InKeep:
		x, y, z := g.land.KeepOrigin()
		at = [3]float64{float64(x) + l.At[0], float64(y) + l.At[1], float64(z) + l.At[2]}
		if c := g.at.copy; g.at.realm == proto.Scene && c != nil && c.realm == proto.Land {
			for i := range at {
				at[i] -= float64(c.from[i]) // a set piece that is a copy of it
			}
			return at, true
		}
		return at, g.at.realm == proto.Land
	case l.In == quest.InScene:
		return *l.At, g.at.realm == proto.Scene
	case l.In == quest.InGrounds:
		return *l.At, g.at.realm == proto.Grounds
	}
	return at, false
}

// questCamera turns the view to where a step looks, and back. What the keeper
// aims at does not change. With Reduced motion it is a cut.
func (g *game) questCamera(cam flycam.Camera) flycam.Camera {
	p := &g.quests.people
	n := len(p.look)
	if n == 0 {
		return cam
	}
	turn := lookTurn
	if g.settings.ReducedMotion {
		turn = 0.001
	}
	to := func(at [3]float64) (yaw, pitch float64) {
		x, y, z := at[0]-float64(cam.X), at[1]-float64(cam.Y), at[2]-float64(cam.Z)
		return math.Atan2(z, x), math.Atan2(y, math.Hypot(x, z))
	}
	yaw, pitch := float64(cam.Yaw), float64(cam.Pitch)
	towards := func(yaw2, pitch2, k float64) {
		yaw += math.Remainder(yaw2-yaw, 2*math.Pi) * k
		pitch += (pitch2 - pitch) * k
	}
	for i, at := range p.look {
		y, x := to(at)
		towards(y, x, eased((p.lookAge-float64(i)*p.lookEach)/turn))
	}
	towards(float64(cam.Yaw), float64(cam.Pitch), eased((p.lookAge-float64(n)*p.lookEach+turn)/turn))
	cam.Yaw = float32(yaw)
	cam.Look(0, float32(pitch)-cam.Pitch)
	return cam
}

// --- What the friends answered ---

// answerOf keeps what a keeper answered in a talk, the last one each.
func (g *game) answerOf(e proto.TalkAnswered) {
	b := g.questBook().Quest(e.Quest)
	if b == nil {
		return
	}
	t, ok := b.Talk(e.Talk)
	i := slices.IndexFunc(t.Choices, func(c quest.Choice) bool { return c.ID == e.Choice })
	if !ok || i < 0 {
		return
	}
	q := &g.quests
	name := "You"
	if e.Who != me {
		name = q.friendName(g, e.Who)
	}
	q.people.answers = slices.DeleteFunc(q.people.answers, func(a friendAnswer) bool {
		return a.who == e.Who || a.quest != e.Quest || a.talk != e.Talk
	})
	q.people.answers = append(q.people.answers, friendAnswer{who: e.Who, name: name, text: t.Choices[i].Text, quest: e.Quest, talk: e.Talk, at: q.age})
}

// answersNow gives the answers to show side by side: a friend's, and the
// keeper's own with them. By themselves they know what they said.
func (g *game) answersNow() []friendAnswer {
	a := g.quests.people.answers
	if !slices.ContainsFunc(a, func(a friendAnswer) bool { return a.who != me }) {
		return nil
	}
	return a
}

// glowsFirst says whether the first answer glows: the answer to the step was
// shown, and this talk is the step's.
func (g *game) glowsFirst() bool {
	o, ok := g.objective()
	t := g.quests.talk
	return ok && g.quests.shown && t != nil && !t.wake && talkStep(o) != "" && t.of.Quest == o.quest.ID
}

// --- Those who walk ---

// glide is where a thing that walks is drawn, and when that was.
type glide struct {
	at  [3]float64
	age float64
}

// walkFar is a step too far to be walked: it is there at once.
const walkFar = 6.0

// walked gives where one who was drawn at a place is drawn dt seconds later,
// on the way to where the server has it: ten steps a second are one walk.
func walked(was, to [3]float64, dt float64) [3]float64 {
	if dist3(was, to) > walkFar {
		return to
	}
	k := 1 - math.Exp(-10*max(0, dt))
	for i := range was {
		was[i] += (to[i] - was[i]) * k
	}
	return was
}

// glides gives where a thing of a quest is drawn now. Only what is not in
// somebody's hands walks.
func (g *game) glides(key questThing, p proto.QuestProp) [3]float64 {
	q := &g.quests
	if p.State == proto.PropCarried {
		delete(q.people.glides, key)
		return p.Pos
	}
	was, ok := q.people.glides[key]
	at := p.Pos
	if ok {
		at = walked(was.at, p.Pos, q.age-was.age)
	}
	if q.people.glides == nil {
		q.people.glides = map[questThing]glide{}
	}
	q.people.glides[key] = glide{at, q.age}
	return at
}

// --- As drawn ---

const (
	edgeSide    = 96
	answerChip  = 34
	answerFrame = 14
)

// chipRows lays chips so wide side by side on a screen w wide, in as many
// rows as they need, each row in the middle.
func chipRows(w float32, y float32, wide []float32) []ui.Rect {
	var out []ui.Rect
	room := min(w-2*hudMargin, 1100)
	for i := 0; i < len(wide); {
		n, sum := 0, float32(0)
		for ; i+n < len(wide); n++ {
			next := sum + min(wide[i+n], room)
			if n > 0 {
				next += talkGap
			}
			if n > 0 && next > room {
				break
			}
			sum = next
		}
		x := (w - sum) / 2
		for j := range n {
			c := min(wide[i+j], room)
			out = append(out, ui.Rect{X: x, Y: y, W: c, H: answerChip})
			x += c + talkGap
		}
		i, y = i+n, y+answerChip+talkGap
	}
	return out
}

// drawQuestPeople draws the picture at the edge, and what the friends
// answered. Neither covers the middle of the screen.
func (s *scene) drawQuestPeople(g *game) {
	p, k := &g.quests.people, s.hud
	if p.edgeLeft > 0 && !g.busy() && !g.menu.open {
		alpha := float32(1)
		if !g.settings.ReducedMotion {
			alpha = float32(min(1, p.edgeLeft/0.4, (edgeTime-p.edgeLeft)/0.2))
		}
		r := ui.Rect{X: k.W() - hudMargin - edgeSide - 12, Y: k.H()*0.36 - edgeSide/2, W: edgeSide + 12, H: edgeSide + 12}
		k.Box(r, fadedBy(ui.Panel, alpha), fadedBy(ui.Gold, alpha), ui.BorderWidth)
		s.drawQuestArt(g, p.edge, "keep", r.X+6, r.Y+6, edgeSide, alpha)
	}
	said := g.answersNow()
	if len(said) == 0 || g.busy() || g.menu.open {
		return
	}
	var wide []float32
	for _, a := range said {
		wide = append(wide, k.Measure(a.name+":  ", ui.Body, ui.Strong)+k.Measure(a.text, ui.Body, ui.Plain)+2*answerFrame)
	}
	for i, r := range chipRows(k.W(), hudMargin+questLineTall+40, wide) {
		a := said[i]
		k.Box(r, ui.Panel, ui.Border, ui.BorderWidth)
		x, y := r.X+answerFrame, r.Y+(r.H-float32(ui.Body))/2-1
		k.Label(x, y, a.name+":", ui.Body, ui.Strong, ui.Gold)
		x += k.Measure(a.name+":  ", ui.Body, ui.Strong)
		k.Label(x, y, fitIn(k, a.text, ui.Body, ui.Plain, r.X+r.W-answerFrame-x), ui.Body, ui.Plain, ui.Text)
	}
}
