package main

import (
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
)

// What F, the action key, does with a quest's things besides taking and using them
// once (#467; docs/quests.md, "The key"): turning a thing in hand until it
// fits, turning a mirror and holding on while the key is down, and trying a
// wrong one. The server decides what counts.

const (
	turnFast = 0.9 // how fast a held key turns a mirror, in radians a second
	turnSlow = 0.3 // near a star, or the next mirror
	turnNear = 0.25
	keyEvery = 0.1  // how often a held key is told to the server, in seconds
	keyAfter = 0.8  // a press so soon after the last one of a thing that wants many finds nothing else to use
	fitReach = 5.0  // how near its place a thing in hand can be turned
	putReach = 2.5  // how near a wrong place it can be tried
	tapWorth = 0.12 // radians a tap turns a mirror
)

// questKeyed is what the game keeps of a key that is pressed often or held.
type questKeyed struct {
	last  float64 // when a thing that wants many presses was last pressed, by age; 0 is never
	told  float64 // when the held key was last told
	thing questThing
	yaw   float64 // the way the mirror is turned to
	turns bool
}

// propLook gives the model of a prop, or nil.
func propLook(q *quest.Quest, prop string) *questprop.Model {
	if pr, ok := q.Prop(prop); ok {
		return questprop.Built()[pr.Model]
	}
	return nil
}

// doesOf gives what a thing does by itself.
func doesOf(q *quest.Quest, prop string, spot int) string {
	if pr, ok := q.Prop(prop); ok && spot >= 1 && spot <= len(pr.Spots) {
		return pr.Spots[spot-1].Does
	}
	return ""
}

// aimed says whether a prop is a mirror of the step.
func aimed(s *quest.Step, prop string) bool {
	return s.Use != nil && s.Use.Aim != "" && s.Use.Aim == prop
}

// toTurn gives the mirror to turn now, from 1: the first that does not pass
// the ray on.
func (g *game) toTurn(o objective) int {
	n := 1
	for n < o.step.Use.Mirrors && g.quests.props[questThing{o.quest.ID, o.step.Use.Aim, n}].State == proto.PropDone {
		n++
	}
	return n
}

// propOffer gives what the key does with a thing of the objective's quest and
// the words for it; 0 is nothing.
func (g *game) propOffer(o objective, t proto.QuestProp) (proto.PropAct, string) {
	pr, ok := o.quest.Prop(t.Prop)
	if !ok || t.State != proto.PropHere {
		return proto.PropAct{}, ""
	}
	act, word := stepAct(o.step, t.Prop)
	does, u := doesOf(o.quest, t.Prop, t.Spot), o.step.Use
	name := " " + pr.Name
	if l := propLook(o.quest, t.Prop); l != nil && l.Word != "" {
		word = l.Word
	}
	ask := proto.PropAct{Act: act, Quest: t.Quest, Prop: t.Prop, Spot: t.Spot, At: g.player.Pos}
	switch {
	case aimed(o.step, t.Prop):
		if t.Spot != g.toTurn(o) {
			return proto.PropAct{}, ""
		}
		ask.Act, ask.Turn = proto.PropTurn, t.Yaw+tapWorth
		return ask, word + name + " (hold)"
	case u != nil && u.Prop == t.Prop && u.Aim != "", does == quest.DoesCreeps:
		return proto.PropAct{}, "" // only the ray reaches it, and it comes by itself
	case does == quest.DoesSneezes && act != 0 && !t.Flip:
		return proto.PropAct{}, "" // it waits for its sneeze
	case does == quest.DoesNothing && act == 0:
		if word == "" {
			word = "Look at"
		}
		ask.Act = proto.PropUse
		return ask, word + name
	case act == 0:
		if h, hp, ok := g.carried(); ok && o.quest.Mistaken(o.step, h.Prop, t.Prop) {
			return proto.PropAct{Act: proto.PropPut, Quest: h.Quest, Prop: h.Prop, Spot: h.Spot, At: g.player.Pos}, "Try " + hp.Name + " here"
		}
		return proto.PropAct{}, ""
	case u != nil && u.Prop == t.Prop && u.Hold > 0:
		return ask, word + name + " (hold)"
	}
	return ask, word + name
}

// turnOffer is the key on a thing in hand that must be turned until it fits,
// at its place.
func (g *game) turnOffer(o objective) (questHere, bool) {
	h, pr, ok := g.carried()
	o = g.about(o, h.Prop)
	c := o.step.Carry
	if !ok || c == nil || c.Prop != h.Prop || !c.Fitted() || !g.atMark(o, fitReach) {
		return questHere{}, false
	}
	turn, flip := c.Turned(quartersOf(h.Yaw), h.Flip)
	return questHere{word: "Turn " + pr.Name, ask: []proto.Request{proto.PropAct{Act: proto.PropTurn, Quest: h.Quest, Prop: h.Prop, Spot: h.Spot,
		At: g.player.Pos, Turn: float64(turn) * math.Pi / 2, Flip: flip}}}, true
}

func quartersOf(yaw float64) int { return ((int(math.Round(yaw/(math.Pi/2))) % 4) + 4) % 4 }

// atMark says whether the keeper is near a gold mark of the objective.
func (g *game) atMark(o objective, reach float64) bool {
	_, ok := g.markNear(o, reach)
	return ok
}

func (g *game) markNear(o objective, reach float64) (at [3]float64, ok bool) {
	m, p := g.quests.marker, g.player.Pos
	if e, _ := g.quests.journal.Quest(o.quest.ID); m.Quest != o.quest.ID || m.Step != o.step.ID && m.Step != e.Step {
		return at, false
	}
	for _, c := range m.Marks {
		if math.Hypot(c[0]-p[0], c[2]-p[2]) <= reach && math.Abs(c[1]-p[1]) <= questHigh {
			return c, true
		}
	}
	return at, false
}

// wantsMany says whether what is asked is one of many presses, or a key that
// is held.
func (g *game) wantsMany(r proto.Request) bool {
	a, ok := r.(proto.PropAct)
	o, on := g.objective()
	if ok && on {
		o = g.about(o, a.Prop)
	}
	return ok && on && a.Quest == o.quest.ID && (a.Act == proto.PropTurn ||
		a.Act == proto.PropUse && o.step.Use != nil && o.step.Use.Prop == a.Prop && (o.step.Use.Hold > 0 || o.step.Use.Beat > 0 || o.step.Use.OneByOne))
}

// pressedQuest notes a press, and says whether one that finds nothing is only
// the last of many: it must not use something else that is near.
func (g *game) pressedQuest(h questHere, ok bool) (late bool) {
	k := &g.quests.keyed
	if ok {
		for _, r := range h.ask {
			if g.wantsMany(r) {
				k.last = g.quests.age
			}
			if a, turn := r.(proto.PropAct); turn && a.Act == proto.PropTurn {
				// The press is one turn, and a held key goes on from there.
				k.turns, k.thing, k.yaw, k.told = true, questThing{a.Quest, a.Prop, a.Spot}, a.Turn, g.quests.age
			}
		}
		return false
	}
	return k.last > 0 && g.quests.age-k.last <= keyAfter
}

// holdQuestKey is F held down for dt seconds more: a mirror turns
// on, and a thing that wants the key held feels it.
func (g *game) holdQuestKey(down bool, dt float64) {
	q := &g.quests
	k := &q.keyed
	if !down || g.inMenu() {
		k.turns = false
		return
	}
	h, ok := g.questHere()
	if !ok || len(h.ask) != 1 || !g.wantsMany(h.ask[0]) {
		k.turns = false
		return
	}
	a := h.ask[0].(proto.PropAct)
	o, _ := g.objective()
	o = g.about(o, a.Prop)
	at := questThing{a.Quest, a.Prop, a.Spot}
	switch {
	case a.Act == proto.PropTurn && aimed(o.step, a.Prop):
		if !k.turns || k.thing != at {
			k.turns, k.thing, k.yaw = true, at, q.props[at].Yaw
		}
		fast := turnFast
		if g.nearGoal(o, a.Spot, k.yaw) {
			fast = turnSlow
		}
		k.yaw = math.Remainder(k.yaw+fast*dt, 2*math.Pi)
		a.Turn = k.yaw
	case a.Act == proto.PropUse && o.step.Use.Hold > 0:
	default:
		return // a press each time
	}
	if q.age-k.told < keyEvery {
		return
	}
	k.told, k.last = q.age, q.age
	g.tell(a)
}

// nearGoal says whether the ray of a mirror is about to reach something.
func (g *game) nearGoal(o objective, n int, yaw float64) bool {
	for _, to := range g.rayGoals(o, n) {
		if a := math.Remainder(to.yaw-yaw, 2*math.Pi); a > -0.05 && a < turnNear {
			return true
		}
	}
	return false
}

// rayGoal is what a mirror's ray may reach.
type rayGoal struct {
	at  [3]float64
	yaw float64
	lit bool
}

// rayGoals gives what mirror n throws the ray on: the next mirror, or the
// stars of the step from the last one.
func (g *game) rayGoals(o objective, n int) (out []rayGoal) {
	u := o.step.Use
	from, ok := g.quests.props[questThing{o.quest.ID, u.Aim, n}]
	if !ok {
		return nil
	}
	add := func(t proto.QuestProp) {
		out = append(out, rayGoal{t.Pos, math.Atan2(t.Pos[2]-from.Pos[2], t.Pos[0]-from.Pos[0]), t.State == proto.PropDone})
	}
	if n < u.Mirrors {
		if next, ok := g.quests.props[questThing{o.quest.ID, u.Aim, n + 1}]; ok {
			add(next)
		}
		return out
	}
	pr, _ := o.quest.Prop(u.Prop)
	for i := range pr.Spots {
		if t, ok := g.quests.props[questThing{o.quest.ID, u.Prop, i + 1}]; ok {
			add(t)
		}
	}
	return out
}

// againWords is what is said when a thing was the wrong one, or the moment
// was.
func (g *game) againWords(e proto.QuestNote) string {
	q := g.questBook().Quest(e.Quest)
	if q == nil || e.Prop == "" {
		return "Almost! Try again."
	}
	pr, ok := q.Prop(e.Prop)
	if i := q.Step(e.Step); ok && i >= 0 {
		switch u := q.Steps[i].Use; {
		case doesOf(q, e.Prop, e.Spot) == quest.DoesNothing:
			return upFirst(pr.Name) + " does nothing."
		case u != nil && u.Prop == e.Prop && u.Beat > 0:
			return "Clonk! Wait until the ring is small."
		}
	}
	return "Almost! Try again."
}

// carriedTitle says where a thing in hand is.
func (g *game) carriedTitle() string {
	if o, ok := g.objective(); ok && o.step.Carry != nil {
		h, _, _ := g.carried()
		look := propLook(o.quest, h.Prop)
		switch {
		case o.step.Carry.How == "worn":
			return "On your feet"
		case o.step.Carry.How == "arms":
			return "In your arms"
		case look != nil && strings.EqualFold(look.Held, questprop.Behind):
			return "On your rope"
		}
	}
	return "In your hands"
}

// handArt gives the picture of what is carried: its own, or the step's when
// it has none.
func (g *game) handArt(p proto.QuestProp) string {
	o, ok := g.objective()
	if !ok {
		return g.thingArt(p)
	}
	if pr, has := o.quest.Prop(p.Prop); has {
		for _, id := range []string{pr.Model, pr.ID} {
			if _, own := questPainted()[id]; own {
				return id
			}
		}
	}
	if _, own := questPainted()[o.step.Icon]; own && o.step.Carry != nil {
		return o.step.Icon
	}
	return g.thingArt(p)
}
