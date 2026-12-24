package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The feast and what stays of it (#473): each keeper's own chair in the Great
// Hall with a cushion in their colours, the way up to supper, and going on
// tiptoe. The server says whose chairs there are (proto.QuestProp.Who).

// The lasting things of the finale (quest.Lasting).
const (
	truePage    = "true_page"       // a page of the Codex
	ownSeat     = "own_seat"        // the keeper's chair in the hall
	supperAny   = "supper_any_time" // the stair lantern leads up to supper
	supperReach = 5.0
	homeReach   = 5.0
	shhEvery    = 7.0 // seconds between two pebbles
)

func init() {
	opensWords[truePage] = [2]string{"The true page", "It is in your Codex, for reading aloud."}
	opensWords[ownSeat] = [2]string{"Your own seat", "It stands in the Great Hall, in your colours."}
	opensWords[supperAny] = [2]string{"Supper, any time", "The lantern by the great stair takes you up."}
}

// --- Things ---

// thingReach is how near a thing of a quest is offered: as its place says
// when that is more than an arm.
func (g *game) thingReach(t proto.QuestProp) float64 {
	if q := g.questBook().Quest(t.Quest); q != nil {
		if pr, ok := q.Prop(t.Prop); ok && t.Spot >= 1 && t.Spot <= len(pr.Spots) {
			return min(max(questThingReach, pr.Spots[t.Spot-1].Place.Within), 5)
		}
	}
	return questThingReach
}

// cushions are the colours of the keepers by their number: cloth, and its
// button.
var cushions = [...][2]rl.Color{
	{{R: 0x2E, G: 0x78, B: 0x70, A: 255}, {R: 0xD9, G: 0xA4, B: 0x41, A: 255}},
	{{R: 0x9B, G: 0x3F, B: 0x4C, A: 255}, {R: 0xF0, G: 0xD9, B: 0xA8, A: 255}},
	{{R: 0x3F, G: 0x5F, B: 0xA0, A: 255}, {R: 0xD8, G: 0xE2, B: 0xF0, A: 255}},
	{{R: 0x6E, G: 0x4A, B: 0x8C, A: 255}, {R: 0xE8, G: 0xC0, B: 0xD8, A: 255}},
	{{R: 0x5C, G: 0x80, B: 0x3A, A: 255}, {R: 0xF0, G: 0xE0, B: 0x70, A: 255}},
	{{R: 0xC0, G: 0x8A, B: 0x2C, A: 255}, {R: 0x4A, G: 0x30, B: 0x20, A: 255}},
}

// cushion is one on a chair.
type cushion struct {
	at     [3]float64 // the chair's foot
	turn   float64
	colour int
}

// ownThing gives the cushion of a thing that is a keeper's own, and whether
// it is one: whose it is, or this keeper's while it is still to be found.
func (g *game) ownThing(q *quest.Quest, p proto.QuestProp) (cushion, bool) {
	l := propLook(q, p.Prop)
	if l == nil || !l.Own {
		return cushion{}, false
	}
	who := p.Who
	if who == 0 {
		who = me
	}
	return cushion{at: p.Pos, turn: math.Pi/2 - p.Yaw, colour: max(who-1, 0) % len(cushions)}, true
}

// addTable puts the cushions in what is shown.
func (g *game) addTable(out *questShown) {
	for _, p := range g.quests.props {
		if q := g.questBook().Quest(p.Quest); q != nil {
			if c, ok := g.ownThing(q, p); ok && math.Hypot(p.Pos[0]-float64(g.cam.X), p.Pos[2]-float64(g.cam.Z)) < questThingSeen {
				out.cushions = append(out.cushions, c)
			}
		}
	}
	slices.SortFunc(out.cushions, func(a, b cushion) int { return a.colour - b.colour })
}

// drawCushion draws one over the seat of quest_chair_keeper.
func drawCushion(c cushion) {
	rl.PushMatrix()
	rl.Translatef(float32(c.at[0]), float32(c.at[1]), float32(c.at[2]))
	rl.Rotatef(float32(c.turn*180/math.Pi), 0, 1, 0)
	k := cushions[c.colour]
	rl.DrawCube(rl.NewVector3(0, 1.17, 0.03), 1.28, 0.24, 1.22, k[0])
	rl.DrawCube(rl.NewVector3(0, 1.30, 0.03), 0.96, 0.06, 0.92, k[0])
	rl.DrawCube(rl.NewVector3(0, 1.35, 0.03), 0.18, 0.05, 0.18, k[1])
	rl.PopMatrix()
}

// --- Up to supper ---

// supperWay gives the place at the stair lantern, and the set piece it leads
// to: those of the quest that opened it.
func (g *game) supperWay() (at [3]float64, scene string, ok bool) {
	for _, q := range g.questBook().Quests {
		if !slices.Contains(q.Rewards.Opens, supperAny) {
			continue
		}
		for i := range q.Steps {
			st := g.questBook().Stage(q.SceneOf(i))
			if m := q.Steps[i].Marker; m != nil && st != nil && st.Seats {
				at, ok = g.placeOf(*m)
				return at, st.ID, ok
			}
		}
	}
	return at, "", false
}

// atSupper says whether the keeper is up at supper with no quest there.
func (g *game) atSupper() bool {
	_, scene, _ := g.supperWay()
	if g.at.realm != proto.Scene || g.at.scene != scene || !g.opened(supperAny) {
		return false
	}
	o, ok := g.objective()
	return !ok || o.quest.SceneOf(o.quest.Step(o.step.ID)) != scene
}

// supperOffer offers the way up at the stair lantern, and the way home by the
// hall's doors.
func (g *game) supperOffer(offer func(at [3]float64, reach float64, h questHere)) {
	if !g.opened(supperAny) {
		return
	}
	at, scene, ok := g.supperWay()
	switch {
	case g.at.realm == proto.Land && ok:
		offer(at, supperReach, questHere{word: "Go up to supper", ask: []proto.Request{proto.UseLasting{ID: supperAny}}})
	case g.atSupper():
		if st := g.questBook().Stage(scene); st != nil {
			offer(st.Start.At, homeReach, questHere{word: "Go home", ask: []proto.Request{proto.Travel{To: proto.Land}}})
		}
	}
}

// --- On tiptoe ---

// tiptoed is what the game keeps of going softly.
type tiptoed struct {
	on   bool
	shhs int
	next float64 // when a pebble may roll again
}

// onTiptoe says whether the keeper is where nobody has a weapon out.
func (g *game) onTiptoe() bool {
	if g.at.realm != proto.Scene || g.busy() {
		return false
	}
	for _, e := range g.quests.journal.Quests {
		if q := g.questBook().Quest(e.ID); q != nil && !e.Done && q.Hushed(g.at.scene) {
			return true
		}
	}
	return false
}

// weaponOut says whether the keeper holds their weapon ready.
func (g *game) weaponOut() bool { return g.mode == fighting && !g.quests.tiptoe.on }

// passTiptoe puts the weapon away where everybody goes softly, and out again
// after. Whoever runs there is not caught: a pebble rolls, and Pip says so.
func (g *game) passTiptoe() {
	t := &g.quests.tiptoe
	if on := g.onTiptoe(); on != t.on && !g.busy() {
		t.on = on
		if on {
			g.dropBlow()
			g.lowerGuard()
		}
		g.tell(proto.Stance{Fighting: g.mode == fighting && !on})
	}
	o, ok := g.objective()
	if !t.on || !ok || o.step.Go == nil || !o.step.Go.Quiet || !g.stepIsHere(o) {
		return
	}
	v := g.player.Vel
	if g.quests.age < t.next || g.talkOpen() || math.Hypot(v[0], v[2]) < 10 {
		return
	}
	t.next = g.quests.age + shhEvery
	c := &g.quests.cues
	c.sounds = append(c.sounds, soundAt{"far.pebble", g.player.Pos})
	g.quests.bubbles = append(g.quests.bubbles, questBubble{who: "pip", lines: []string{shhWord}, voice: "wake-shh-1"})
}

// shhWord is what Pip says to one who runs on tiptoe.
const shhWord = "Shh!"

// quietStep says whether the step now is one that is walked on tiptoe: nobody
// hops there.
func (g *game) quietStep() bool {
	o, ok := g.objective()
	return ok && g.quests.tiptoe.on && o.step.Go != nil && o.step.Go.Quiet
}

// passFinale moves on what is in this file and the two beside it.
func (g *game) passFinale(dt float64) {
	g.passTiptoe()
	g.passDragon(dt)
	g.passCues()
	if g.opened(truePage) && !g.found["the_true_page"] {
		g.meet(codex.QuestOpens, truePage)
	}
}

// addFinale puts all of it in what is shown this frame.
func (g *game) addFinale(out *questShown) {
	if out.dragon = g.dragonNow(); out.dragon != nil && out.dragon.move != "" {
		out.bodies = append(out.bodies, out.dragon.heartfire())
	}
	g.addCues(out)
	g.addTable(out)
}
