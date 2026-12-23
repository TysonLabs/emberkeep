package main

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// castTouches counts the faces of a body that are inside solid blocks.
func castTouches(w *world.World, a *castActor, sculpted []castmodel.Part) (n int) {
	m := a.place()
	for _, p := range sculpted {
		if !a.shows(p.Show) {
			continue
		}
		b := a.pose.Bones[p.Bone]
		for _, q := range p.Quads {
			var c [3]float64
			for _, v := range q.At {
				for x := range 3 {
					c[x] += float64(v[x]) / 4
				}
			}
			o := b.To(c)
			at := rl.Vector3Transform(rl.NewVector3(float32(o[0]), float32(o[1]), float32(o[2])), m)
			// What goes under the floor is not seen, and soles rest on it.
			if float64(at.Y) > a.spot.At[1]+0.2 && w.At(int(math.Floor(float64(at.X))), int(math.Floor(float64(at.Y))), int(math.Floor(float64(at.Z)))).Solid() {
				n++
			}
		}
	}
	return n
}

// The Old Keeper has room by the fireplace: he sits in no wall, pillar or
// bench, tending his lantern or not.
func TestTheOldKeeperHasRoomByTheFire(t *testing.T) {
	w, l := buildLand(), worldgen.New(1, 2)
	c, err := castmodel.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	at, yaw, ok := oldKeepersPlace(w, l)
	if !ok {
		t.Fatal("no place in the Great Hall")
	}
	if x, y, z := int(at[0]), int(at[1]), int(at[2]); !w.At(x, y-1, z).Solid() || w.At(x, y, z).Solid() {
		t.Fatalf("%v is not on a floor", at)
	}
	sculpted := c.Figure("old_keeper").Sculpt()
	for _, clip := range []string{castmodel.Idle, "tend", "talk", "laugh"} {
		b := c.New("old_keeper", 1)
		b.Rest(castmodel.Sit, true)
		b.Play(clip)
		b.Update(1)
		b.Settle()
		a := &castActor{spot: castSpot{At: at, Yaw: yaw}, body: b, pose: b.Pose()}
		if n := castTouches(w, a, sculpted); n > 40 {
			t.Errorf("%s: %d of his faces are in the walls", clip, n)
		}
	}
}

// Pip stands on the hearth's stones, in the open, looking at the keeper.
func TestPipStandsOnTheHearth(t *testing.T) {
	w, l := buildLand(), worldgen.New(1, 2)
	for _, h := range l.Hearths() {
		for k := range 8 {
			s, c := math.Sincos(float64(k) * math.Pi / 4)
			from := [3]float64{h[0] + 6*c, 0, h[1] + 6*s}
			from[1] = float64(l.Ground(int(h[0]), int(h[1])))
			at, yaw := pipsHearth(w, l, from)
			x, y, z := int(math.Floor(at[0])), int(at[1]), int(math.Floor(at[2]))
			if w.At(x, y, z).Solid() || !w.At(x, y-1, z).Solid() {
				t.Errorf("the hearth at %v from %v: Pip stands at %v, in %v", h, from, at, w.At(x, y, z))
			}
			if d := math.Cos(yaw)*c + math.Sin(yaw)*s; d < 0.99 {
				t.Errorf("Pip looks away from the keeper (%.2f)", d)
			}
		}
	}
}

// One who wakes gets the light from the ground up and then has it all; one
// who goes fades and is gone; the spot of another keeper's quest that is
// asleep shows nothing.
func TestTheCastComesAndGoes(t *testing.T) {
	v := newCastView(new(world.World))
	if v == nil {
		t.Fatal("no cast")
	}
	eye := [3]float64{10, 3, 0}
	s := castSpot{Key: "gardener", Who: "gardener", Rest: castmodel.Stand, Asleep: true}
	run := func(spots []castSpot, seconds float64) {
		for t := 0.0; t < seconds; t += 1.0 / 30 {
			v.update(spots, eye, false, 1.0/30)
		}
	}
	run([]castSpot{s}, 1)
	if len(v.actors) != 1 || v.actors[0].rise != 0 {
		t.Fatalf("asleep: %+v", v.actors)
	}
	s.Asleep = false
	run([]castSpot{s}, 1)
	if a := v.actors[0]; a.rise <= 0.2 || a.rise >= 0.8 || a.body.Playing() != castmodel.Wake {
		t.Errorf("waking: the light is at %.2f and it plays %q", a.rise, a.body.Playing())
	}
	run([]castSpot{s}, 8)
	if a := v.actors[0]; a.rise != 1 || a.body.Playing() != "" {
		t.Errorf("awake: the light is at %.2f and it plays %q", a.rise, a.body.Playing())
	}
	if l := v.actors[0].body.Look; l == nil || math.Abs(l[2]-10) > 1e-6 {
		t.Errorf("it looks at %v, want 10 blocks ahead", l)
	}
	s.Clip = "laugh"
	run([]castSpot{s}, 1)
	if got := v.actors[0].body.Playing(); got != "laugh" {
		t.Errorf("it plays %q, want laugh", got)
	}
	run(nil, castGo+0.2)
	if len(v.actors) != 0 {
		t.Errorf("%d are still here", len(v.actors))
	}
	run([]castSpot{{Key: "x", Who: "nobody"}}, 0.1) // a name no file has
	if len(v.actors) != 0 {
		t.Error("nobody is somebody")
	}
}

func TestTheCastFlag(t *testing.T) {
	got, err := parseCast("gardener,kneel,talk,1.2,0.5@900,1050,90; pip@hearth;smith")
	if err != nil || len(got) != 3 {
		t.Fatalf("%v, %v", got, err)
	}
	if g := got[0]; g.rest != "kneel" || g.clip != "talk" || g.seconds != 1.2 || g.light != 0.5 || g.at != [2]float64{900, 1050} || !g.turned {
		t.Errorf("%+v", g)
	}
	if got[1].place != "hearth" || got[2].rest != castmodel.Stand || got[2].light != 1 {
		t.Errorf("%+v", got[1:])
	}
	for _, bad := range []string{"nobody", "pip,fly", "pip,stand,fly", "pip,stand,talk,x", "pip@moon", "pip@1,NaN", "pip,stand,talk,1,1,1"} {
		if _, err := parseCast(bad); err == nil {
			t.Errorf("%q is read", bad)
		}
	}
}

// What the server says of one of the cast is what the keeper sees.
func TestTheServerMovesTheCast(t *testing.T) {
	g, v := &game{}, newCastView(new(world.World))
	eye := [3]float64{6, 3, 0}
	g.castAt(proto.CastAt{Who: "gardener", Shown: true, Awake: true, Pos: [3]float64{1, 2, 3}, Clip: "wave"})
	g.castAt(proto.CastAt{Who: "nobody", Shown: true})
	g.castAt(proto.CastAt{Who: "smith", Shown: true, Yaw: math.NaN()})
	if len(g.folk) != 1 || g.folk[0].Who != "gardener" || g.folk[0].Rest != castmodel.Stand || g.folk[0].Clip != "wave" {
		t.Fatalf("%+v", g.folk)
	}
	v.update(g.folk, eye, false, 0.1)
	g.castAt(proto.CastAt{Who: "gardener", Shown: true, Awake: true, Sees: 4, Clip: "talk"})
	g.castAt(proto.CastAt{Who: "pip", Shown: true, Awake: true, Sees: 4, Clip: "talk"})
	g.castAt(proto.CastAt{Who: "old_keeper", Shown: true, Awake: true, Sees: 4, Clip: "talk"})
	v.update(g.folk, eye, false, 0.1)
	for i, want := range []string{castmodel.Kneel, castmodel.Stand, castmodel.Sit} {
		if a := v.actors[i]; a.spot.Rest != want || a.body.Playing() != "talk" {
			t.Errorf("%s: %s, %q; want %s, talk", a.spot.Who, a.spot.Rest, a.body.Playing(), want)
		}
	}
	g.castAt(proto.CastAt{Who: "old_keeper", Shown: true, Awake: true, Clip: castmodel.Stand})
	if s := g.folk[2]; s.Rest != castmodel.Stand || s.Clip != "" {
		t.Errorf("he stands up: %+v", s)
	}
	g.castAt(proto.CastAt{Who: "gardener"})
	if len(g.folk) != 2 {
		t.Errorf("%d are here, want 2", len(g.folk))
	}
}

// Everyone in cast.json has a body.
func TestEveryoneInTheCastHasABody(t *testing.T) {
	c, err := castmodel.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range quest.Built().Cast.Members {
		if c.Figure(m.Model) == nil {
			t.Errorf("%s: no figure %q in data/castmodel/figures", m.ID, m.Model)
		}
	}
}
