package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combos"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A boss waits with its delayed blow raised (#635), stands spent as long as
// it is open, glints before that ends, and then stands up.
func TestABossWaitsRaisedAndRestsSpent(t *testing.T) {
	const delay, rest, start = 0.5, 3.2, 101.0
	for kind, id := range map[int]int{proto.CrystalTrollBoss: 45, proto.MossyRuinGolem: 30, proto.AshenDreadKnight: 63} {
		calm, r := ringWith(t, kind), ringWith(t, kind)
		a := creature.AttackNumbered(id)
		hit := start + a.WindUp + delay
		pose := func(at float64) []float64 { return r.run(at) }
		r.run(start)
		r.hear([]proto.Event{proto.WindUp{ID: 5, Attack: id, Form: a.Form, At: [3]float64{96, 11, 90}, Radius: a.Radius, Start: start, WindUp: a.WindUp + delay}})
		up := pose(start + a.Hold + 0.05)
		if moved := off(up, pose(start+a.Hold+delay-0.02)); moved > 0.02 {
			t.Errorf("%d: its raised blow moved by %.2f as it waited", kind, moved)
		}
		r.run(hit)
		r.hear([]proto.Event{proto.Landed{ID: 5, At: hit}, proto.Opened{ID: 5, At: hit, Until: hit + rest}})
		early := pose(hit + a.OpenEnd - a.WindUp + 0.2)
		if hangs := r.things[5].beast.reel.slump; hangs < 1 {
			t.Errorf("%d: in its rest it hangs by %.2f", kind, hangs)
		}
		r.thrown.Pass(5)
		rises := hit + rest - max(slumpEnds, a.RecoverEnd-a.OpenEnd) - 0.05
		late := pose(rises)
		if moved := off(early, late); moved > 0.1 {
			t.Errorf("%d: it moved by %.2f in its rest", kind, moved)
		}
		if n := len(r.thrown.Motes()); n != 0 {
			t.Errorf("%d: it glints before its rest ends: %d motes", kind, n)
		}
		if hang := off(late, calm.run(rises)); hang < 0.3 {
			t.Errorf("%d: it stands spent, turned only %.2f from one at ease", kind, hang)
		}
		r.run(hit + rest - slumpEnds + 0.05)
		if len(r.thrown.Motes()) == 0 {
			t.Errorf("%d: no glint before its rest ends", kind)
		}
		if after := off(pose(hit+rest+0.4), calm.run(hit+rest+0.4)); after > 0.1 {
			t.Errorf("%d: after its rest it is still turned %.2f", kind, after)
		}
	}
}

// At half its health a boss roars with its body up, bursts once and is heard
// in its own voice. One who arrives in the middle sees it, without the burst.
func TestABossRoars(t *testing.T) {
	roar := combos.Built().Roar
	for _, late := range []bool{false, true} {
		calm, r := ringWith(t, proto.CrystalTrollBoss), ringWith(t, proto.CrystalTrollBoss)
		h, frame := listening(t, r.game)
		r.run(101)
		frame(1.0 / 60)
		h.take()
		e := proto.Status{Thing: 5, What: proto.StatusRoar, Until: 101 + roar, At: 101}
		if late {
			r.run(101.5)
			e.At = 101.5
		}
		r.hear([]proto.Event{e})
		frame(1.0 / 60)
		got := h.take()
		r.run(101 + roar - 0.1)
		if up := off(r.run(r.clock+1.0/60), calm.run(r.clock)); up < 0.3 {
			t.Errorf("late %v: in its roar it is turned only %.2f", late, up)
		}
		if burst := len(r.thrown.Motes()) > 0; burst == late {
			t.Errorf("late %v: it burst: %v", late, burst)
		}
		if heard := slices.Contains(got, "creatures."+voiceOf(proto.CrystalTrollBoss)+"_windup"); heard == late {
			t.Errorf("late %v: its roar was heard: %v", late, heard)
		}
		if down := off(r.run(101+roar+0.6), calm.run(101+roar+0.6)); down > 0.1 {
			t.Errorf("late %v: after its roar it is still turned %.2f", late, down)
		}
	}
}
