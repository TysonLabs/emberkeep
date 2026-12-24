package main

import (
	"flag"
	"math"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The -quest-screen pictures of the steps, things and places of quests 7 to
// 17 (#467): "looks" stands every thing of the quest -quest-looks names in
// rows, "looks_done" as they are after, and the others show what a step wants.

const questLooksFirst = "slightly_overdue"

var questLooks = flag.String("quest-looks", questLooksFirst, "with -quest-screen looks, looks_done or weapon: the quest whose things or reward to show")

// demoStep puts the keeper on a step of a written quest.
func demoStep(g *game, id, step string) *quest.Quest {
	g.quests.book = quest.Written()
	q := g.quests.book.Quest(id)
	if q == nil {
		return nil
	}
	if q.Step(step) < 0 {
		step = q.Steps[0].ID
	}
	j := quest.Journal{Following: id}
	j = j.With(quest.Entry{ID: "small_fire", Done: true})
	g.quests.sample = true
	g.questHears(proto.Journal{Journal: j.With(quest.Entry{ID: id, Step: step})})
	g.quests.calmIn, g.quests.doneLeft = 0, 0
	return q
}

func showStepScreen(g *game, what string) bool {
	screens := map[string]func(){}
	p := g.player.Pos
	fx, _, fz := g.cam.Forward()
	long := math.Hypot(float64(fx), float64(fz))
	fwd := [2]float64{float64(fx) / long, float64(fz) / long}
	ahead := func(far, side float64) [3]float64 {
		x, z := p[0]+fwd[0]*far-fwd[1]*side, p[2]+fwd[1]*far+fwd[0]*side
		return [3]float64{x, floorUnder(g.valley, x, p[1]+6, z), z}
	}
	put := func(e proto.QuestProp) { g.questHears(e) }
	now := g.sclock.server(g.now())
	looks := func(state int) func() {
		return func() {
			// Fronts face south, so look at them from there.
			g.cam.Yaw, g.facing = -math.Pi/2, -math.Pi/2
			fwd = [2]float64{0, -1}
			q := demoStep(g, *questLooks, "")
			if q == nil {
				return
			}
			n := 0
			for _, pr := range q.Props {
				for i := range pr.Spots {
					at := ahead(13+3*float64(n/6), float64(n%6)*5-12.5)
					at[1] = p[1] + 5*float64(n/6) // each row over the last, in the air
					put(proto.QuestProp{Quest: q.ID, Prop: pr.ID, Spot: i + 1, State: state, Pos: at})
					n++
				}
			}
		}
	}
	screens["looks"], screens["looks_done"] = looks(proto.PropHere), looks(proto.PropDone)
	screens["ring"] = func() {
		q := demoStep(g, "until_a_spoon", "spoon_one")
		put(proto.QuestProp{Quest: q.ID, Prop: "small_glow", Spot: 1, State: proto.PropHere, Pos: ahead(6, 0), From: -2e6, Until: 1e6})
	}
	screens["hold"] = func() {
		q := demoStep(g, "forgotten_song", "sock")
		put(proto.QuestProp{Quest: q.ID, Prop: "bell_sock", Spot: 1, State: proto.PropHere, Pos: ahead(7, 0), From: -2e6, Until: 1e6})
	}
	screens["corner"] = func() { demoStep(g, "one_boot", "right_house") }
	screens["mirrors"] = func() {
		q := demoStep(g, "moved_the_moon", "star_spoon")
		yaw := math.Atan2(fwd[1], fwd[0])
		a, b := ahead(9, -5), ahead(14, 6)
		put(proto.QuestProp{Quest: q.ID, Prop: "mirror", Spot: 1, State: proto.PropDone, Pos: a, Yaw: math.Atan2(b[2]-a[2], b[0]-a[0])})
		put(proto.QuestProp{Quest: q.ID, Prop: "mirror", Spot: 2, State: proto.PropHere, Pos: b, Yaw: yaw - 0.12})
		for i := range 4 {
			at := ahead(110, float64(i)*13-18)
			at[1] = p[1] + 34 + 9*float64(i)
			state := proto.PropHere
			if i == 0 {
				state = proto.PropDone
			}
			put(proto.QuestProp{Quest: q.ID, Prop: "spoon_star", Spot: i + 1, State: state, Pos: at})
		}
	}
	screens["turn"] = func() {
		q := demoStep(g, "last_brick", "zigzag")
		at := ahead(4, 0)
		g.questHears(proto.QuestMarker{Quest: q.ID, Step: "zigzag", Marks: [][3]float64{at}, Within: 3})
		put(proto.QuestProp{Quest: q.ID, Prop: "brick_zigzag", Spot: 1, State: proto.PropCarried, Who: me, Pos: p})
	}
	screens["sneeze"] = func() {
		q := demoStep(g, "soup_of_the_century", "pepper")
		put(proto.QuestProp{Quest: q.ID, Prop: "pepper", Spot: 1, State: proto.PropHere, Pos: ahead(8, 0), Yaw: math.Atan2(-fwd[1], -fwd[0]), From: now - 0.9, Until: now + 0.7})
	}
	carry := func(id, step, prop string) func() {
		return func() {
			q := demoStep(g, id, step)
			at := ahead(6, 0)
			if g.others == nil {
				g.others = map[int]*other{}
			}
			g.others[7] = &other{name: "Bob", shown: at, pos: at, turned: math.Atan2(-fwd[1], -fwd[0]) + 0.7}
			put(proto.QuestProp{Quest: q.ID, Prop: prop, Spot: 1, State: proto.PropCarried, Who: 7, Pos: at})
		}
	}
	screens["arms"] = func() {
		q := demoStep(g, "one_boot", "moving_day")
		put(proto.QuestProp{Quest: q.ID, Prop: "small_one", Spot: 1, State: proto.PropCarried, Who: me, Pos: p})
	}
	screens["worn"] = carry("one_boot", "hop_home", "giant_boot")
	screens["rope"] = carry("until_a_spoon", "big_iron", "big_iron")
	show := screens[what]
	if show == nil {
		return false
	}
	show()
	g.passThings(0.01)
	return true
}
