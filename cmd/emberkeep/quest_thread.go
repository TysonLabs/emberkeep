package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The red thread (#473): it lies on the floor, up and down every step, and
// shines a little. A thing's look has one that leads to it
// (questprop.Model.Thread), and a thing that leads the way has the rest of its
// way before it, which it winds up as it rolls.

const (
	threadEach  = 0.8  // blocks from one point of the thread to the next
	threadHigh  = 0.07 // over the floor
	threadThick = 0.055
	threadBead  = 5  // a bead of light every so many points
	threadAhead = 70 // how many points are seen before the thing that leads
)

// questThread is the thread that is laid out now.
type questThread struct {
	key    string
	points [][3]float64
	from   int // where the ball is on it
}

// layThread lays a thread from place to place on the floor of a world.
func layThread(w *world.World, places [][3]float64) (out [][3]float64) {
	for i := 1; i < len(places); i++ {
		a, b := places[i-1], places[i]
		n := max(1, int(math.Ceil(math.Hypot(b[0]-a[0], b[2]-a[2])/threadEach)))
		for k := range n {
			u := float64(k) / float64(n)
			at := [3]float64{a[0] + (b[0]-a[0])*u, a[1] + (b[1]-a[1])*u, a[2] + (b[2]-a[2])*u}
			// A little to and fro: nobody lays a thread straight.
			side := 0.22 * math.Sin(float64(len(out))*0.45)
			if l := math.Hypot(b[0]-a[0], b[2]-a[2]); l > 0 {
				at[0], at[2] = at[0]-(b[2]-a[2])/l*side, at[2]+(b[0]-a[0])/l*side
			}
			at[1] = floorUnder(w, at[0], at[1]+3, at[2]) + threadHigh
			out = append(out, at)
		}
	}
	return out
}

// threadNow gives the points of the thread that is seen now.
func (g *game) threadNow() [][3]float64 {
	t := &g.quests.thread
	o, on := g.objective()
	if !on || g.valley == nil || g.at.realm != proto.Land {
		*t = questThread{}
		return nil
	}
	places := func(all []quest.Place) (out [][3]float64) {
		for _, p := range all {
			if p.In == quest.InKeep && p.At != nil {
				if at, ok := g.keepSpot(p.At); ok {
					out = append(out, at)
				}
			}
		}
		return out
	}
	lay := func(key string, all []quest.Place) {
		if t.key != key {
			*t = questThread{key: key, points: layThread(g.valley, places(all))}
		}
	}
	near := func(all [][3]float64) [][3]float64 { // what is far off is not drawn
		first, last := len(all), 0
		for i, p := range all {
			if math.Hypot(p[0]-float64(g.cam.X), p[2]-float64(g.cam.Z)) < questThingSeen {
				first, last = min(first, i), i+1
			}
		}
		return all[min(first, last):last]
	}
	key := o.quest.ID + "/" + o.step.ID
	if f := o.step.Follow; f != nil && f.Prop != "" {
		lay(key, f.Path)
		w := g.quests.moved.things[questThing{o.quest.ID, f.Prop, 1}]
		if w == nil || len(t.points) == 0 {
			return nil
		}
		best := math.Inf(1)
		for i := max(0, t.from-20); i < min(len(t.points), t.from+60); i++ {
			if d := dist(t.points[i], w.at); d < best {
				best, t.from = d, i
			}
		}
		return t.points[t.from:min(len(t.points), t.from+threadAhead)]
	}
	for _, p := range g.quests.props {
		if p.Quest != o.quest.ID || p.State != proto.PropHere || !questWants(o.step, p.Prop) {
			continue
		}
		pr, _ := o.quest.Prop(p.Prop)
		m := questprop.Built()[pr.Model]
		if m == nil || len(m.Thread) < 2 {
			continue
		}
		var all []quest.Place
		for i := range m.Thread {
			all = append(all, quest.Place{In: quest.InKeep, At: &m.Thread[i]})
		}
		lay(key, all)
		return near(t.points)
	}
	return nil
}

// drawThread draws the thread itself; its beads of light are drawn with the
// rest of the lights.
func drawThread(points [][3]float64) {
	at := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
	red := rl.NewColor(0xE4, 0x3C, 0x34, 0xFF)
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		if math.Abs(a[1]-b[1]) > 4 {
			continue // over an edge: it is not to be seen in the air
		}
		if a[1] != b[1] { // down a step: over its edge, and then down
			edge := b
			if a[1] > b[1] {
				edge[1] = a[1]
			} else {
				edge = a
				edge[1] = b[1]
			}
			rl.DrawCylinderEx(at(a), at(edge), threadThick, threadThick, 5, red)
			rl.DrawCylinderEx(at(edge), at(b), threadThick, threadThick, 5, red)
			continue
		}
		rl.DrawCylinderEx(at(a), at(b), threadThick, threadThick, 5, red)
	}
}
