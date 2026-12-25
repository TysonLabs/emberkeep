package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Bubbling Bog's creatures (#567).
var bogKinds = []int{proto.BarfBlob, proto.BogGoblinMage, proto.SwampBear, proto.BarfHound}

// bogFoe starts a run with one creature of a kind, away blocks from the
// player, who stands still.
func bogFoe(t *testing.T, kind int, away float64) (*Server, int, *thing) {
	t.Helper()
	s, who, foe := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
	foe.kind, foe.girth, foe.health, foe.most = kind, foes[kind].girth, foes[kind].health, foes[kind].health
	s.Handle(who[0], proto.Moved{Pos: [3]float64{proto.SparX + away, groundsFloor, proto.SparZ}})
	s.Handle(who[0], proto.Moved{Pos: [3]float64{proto.SparX + away, groundsFloor, proto.SparZ}})
	return s, who[0], foe
}

// Each walks up to a player who stands still, winds up, and hits them at
// the moment its WindUp told of, for its attack's harm.
func TestTheBogsCreaturesFight(t *testing.T) {
	t.Parallel()
	for _, kind := range bogKinds {
		a := manners[kind].attack
		s, who, foe := bogFoe(t, kind, 8)
		w := untilWindUp(t, s, who, foe.id)
		if w.Attack != a.ID || w.WindUp != a.WindUp || w.Form != a.Form || w.Radius != a.Radius && a.Short == 0 || w.Length != a.Length || w.Width != a.Width {
			t.Errorf("%s was told as %+v", a.Name, w)
		}
		var landed, hurt bool
		for range 60 {
			s.Tick(0.05)
			for _, e := range fightHeard(s, who) {
				switch e := e.(type) {
				case proto.Landed:
					if !landed && math.Abs(e.At-(w.Start+a.WindUp)) > 1e-9 {
						t.Errorf("%s landed %v s after its start, not %v", a.Name, e.At-w.Start, a.WindUp)
					}
					landed = true
				case proto.PlayerHurt:
					if !hurt && (e.At != w.Start+a.WindUp || e.Harm != a.Harm) {
						t.Errorf("%s did %d harm %v s after its start", a.Name, e.Harm, e.At-w.Start)
					}
					hurt = true
				}
			}
		}
		if !landed || !hurt {
			t.Errorf("%s: landed %v, hurt %v", a.Name, landed, hurt)
		}
	}
}

// The Staff Bolt's ground is told full, and it hits, at 760 ms: its clip's
// hit, 110 ms after the clip's wind-up ends.
func TestTheStaffBoltHitsAt760Milliseconds(t *testing.T) {
	t.Parallel()
	s, who, foe := bogFoe(t, proto.BogGoblinMage, 5)
	w := untilWindUp(t, s, who, foe.id)
	if w.WindUp != 0.76 || w.Form != proto.Strip || w.Length != 6 || w.Width != 1.5 {
		t.Errorf("the bolt was told as %+v", w)
	}
	passTo(s, w.Start+0.755)
	if foe.brain.landed {
		t.Error("it hit before 760 ms")
	}
	passTo(s, w.Start+0.76)
	if !foe.brain.landed {
		t.Error("it had not hit at 760 ms")
	}
}

// The big ones keep their whole width from the others; the ones before
// them keep the room they kept.
func TestBigCreaturesKeepTheirWidthApart(t *testing.T) {
	t.Parallel()
	between := func(a, b int) float64 {
		s, _, foe := bogFoe(t, a, 9)
		o := *foe
		o.id, o.kind, o.girth = foe.id+1, b, foes[b].girth
		o.pos[0] += 0.5
		s.spar.foes = append(s.spar.foes, &o)
		return flat(s.room(foe, foe.pos), o.pos)
	}
	for _, c := range []struct {
		a, b int
		want float64
	}{
		{proto.SwampBear, proto.SwampBear, 2.2},
		{proto.BarfHound, proto.BarfBlob, 2.3},
		{proto.BarfBlob, proto.BarfHound, 2.3},
		{proto.BarfBlob, proto.BarfBlob, apart},
		{proto.Brambleback, proto.Brambleback, apart},
	} {
		if got := between(c.a, c.b); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("kinds %d and %d keep %v apart, want %v", c.a, c.b, got, c.want)
		}
	}
}

// While its attack waits, a long one stops with its head out of its
// target, and the mage keeps back.
func TestTheBogsCreaturesKeepTheirDistance(t *testing.T) {
	t.Parallel()
	for kind, want := range map[int]float64{proto.BarfBlob: closeIn, proto.BogGoblinMage: 4.5, proto.SwampBear: 2.85, proto.BarfHound: 4.1} {
		s, who, foe := bogFoe(t, kind, 8)
		foe.brain.ready = s.now + 100
		pass(s, 6)
		if d := flat(foe.pos, s.players[who-1].pos); math.Abs(d-want) > 0.01 {
			t.Errorf("%s waits %v from its target, want %v", creature.AttackNumbered(manners[kind].attack.ID).Name, d, want)
		}
	}
}
