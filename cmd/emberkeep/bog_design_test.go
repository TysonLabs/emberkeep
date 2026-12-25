package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// bogGame is a game with a creature of the bog that starts an attack at
// 2 s, and what gives its body at a time.
func bogGame(t *testing.T, kind int, w proto.WindUp) (*game, func(at float64)) {
	t.Helper()
	creatureModelsForTest(t)
	g := fighter()
	var clock float64
	g.wall = func() float64 { return clock }
	w.ID, w.Start = 8, 2
	s := script{
		{1, []proto.Event{proto.Thing{ID: 8, Kind: kind, Pos: [3]float64{90, 11, 90}, Yaw: w.Facing, Health: 50, Most: 50}}},
		{2, []proto.Event{w}},
	}
	return g, func(at float64) { s.play(g, &clock, at) }
}

// The Hex bursts in the middle of its circle as it hits, and nothing comes
// at the staff but the flare (#567).
func TestTheHexBurstsInTheMiddleOfItsCircle(t *testing.T) {
	a := creature.BogHex
	middle := [3]float64{95, 11, 91}
	g, to := bogGame(t, proto.BogGoblinMage, proto.WindUp{Attack: a.ID, Form: a.Form, At: middle, Facing: 0.2, Radius: a.Radius, WindUp: a.WindUp})
	near := func(at [3]float64, within float64) (n int) {
		for _, m := range g.thrown.Motes() {
			if math.Hypot(m.Pos[0]-at[0], m.Pos[2]-at[2]) < within {
				n++
			}
		}
		return n
	}
	to(2 + a.WindUp - 0.01)
	if n := near(middle, a.Radius); n != 0 {
		t.Errorf("%d motes on the ground before the hit", n)
	}
	to(2 + a.WindUp + 0.02)
	if n := near(middle, 1); n < 10 {
		t.Errorf("%d motes in the middle of the circle at the hit", n)
	}
	for _, m := range g.thrown.Motes() {
		if m.Pos[1] < middle[1] {
			t.Errorf("a mote starts under the ground, at %v", m.Pos)
		}
	}
}

// The hound's bite is drawn as far as the server moves it: to Short from
// its target, whose distance the WindUp tells. One from a server that does
// not tell it goes the clip's whole way.
func TestTheTripleBiteIsDrawnShortOfItsTarget(t *testing.T) {
	a := creature.TripleBite
	for _, c := range []struct{ away, want float64 }{{4.7, 4.7 - a.Short}, {3.5, 0}, {0, a.Path[len(a.Path)-1].Forward}} {
		g, to := bogGame(t, proto.BarfHound, proto.WindUp{Attack: a.ID, Form: a.Form, At: [3]float64{90, 11, 90}, Radius: c.away, Length: a.Length, Width: a.Width, WindUp: a.WindUp})
		to(2.3)
		to(2 + a.RecoverEnd - 0.1)
		if got := g.things[8].beast.shown[0] - 90; math.Abs(got-c.want) > 1e-6 {
			t.Errorf("its target %v away: drawn %v along, want %v", c.away, got, c.want)
		}
	}
}

func TestAMarkOnTheGroundNeedsACircleWhenTheBossReusesItsClip(t *testing.T) {
	k := creature.Named("nature_elemental")
	marksFor(t, k, creature.BoneMark{At: k.AttackClip.Hit, Ground: true, VFX: "bog_hex"})
	for _, a := range []*creature.Attack{creature.ElementalSweep, creature.ThornWalls, creature.BloomBlast} {
		w := &attacking{attack: a, start: 2, shift: 0.3}
		b := beast{kind: k, wind: w}
		want := 0
		if a == creature.BloomBlast {
			w.ground = [3]float64{90, 11, 90}
			want = 1
		}
		hit := w.start + a.WindUp + w.shift
		if got := b.marksNow(8, hit-0.01, 0.02); len(got) != 0 {
			t.Errorf("%s burst before the hit", a.Name)
		}
		if got := b.marksNow(8, hit+0.01, 0.02); len(got) != want {
			t.Errorf("%s fired %d ground marks, want %d", a.Name, len(got), want)
		}
	}
}
