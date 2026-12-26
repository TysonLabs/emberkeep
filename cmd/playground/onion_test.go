package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

func TestOnionModesAreNamed(t *testing.T) {
	for name, want := range map[string]int{"": onionOff, "keys": onionKeys, "paths": onionPath} {
		if got, err := onionNamed(name); err != nil || got != want {
			t.Errorf("%q: %d, %v", name, got, err)
		}
	}
	if _, err := onionNamed("frames"); err == nil {
		t.Error("an unknown mode is taken")
	}
}

func TestTheKeysAroundAMoment(t *testing.T) {
	keys := []float64{0, 0.22, 0.332, 0.66}
	b, a, hb, ha := keysAround(keys, 0.3)
	if !hb || !ha || b != 0.22 || a != 0.332 {
		t.Errorf("around 0.3: %v %v %v %v", b, a, hb, ha)
	}
	// On a key, the ghosts are the keys either side of it.
	b, a, _, _ = keysAround(keys, 0.22)
	if b != 0 || a != 0.332 {
		t.Errorf("on 0.22: %v %v", b, a)
	}
	if _, _, hb, _ := keysAround(keys, 0); hb {
		t.Error("a key before the first")
	}
	if _, _, _, ha := keysAround(keys, 0.66); ha {
		t.Error("a key after the last")
	}
}

// The ghosts follow the keys as the bar lays them out: later by the hold
// after the hit.
func TestOnionKeysAreTheTrackPosedOnTheClock(t *testing.T) {
	v := posingSlash(t, 0.15)
	keys := v.onionKeys()
	if len(keys) != len(pose.Slash.Keys) {
		t.Fatalf("%d ghost keys, want %d", len(keys), len(pose.Slash.Keys))
	}
	start, _ := v.clip.cycle(v.clock)
	for i, k := range pose.Slash.Keys {
		if want := v.clockAt(k.At); math.Abs(keys[i]-want) > 1e-9 {
			t.Errorf("key %d at %v on the clock, want %v", i, keys[i], want)
		}
		if keys[i] < start-1e-9 {
			t.Errorf("key %d before the playing", i)
		}
	}
}

func TestOnionPathsReachTheEndOfThePlaying(t *testing.T) {
	v := posingSlash(t, 0.15)
	v.models[v.model].Rig = pose.Standard.Rig()
	who := &figure.Figure{Model: &v.models[v.model], Pose: v.anim.Pose()}
	v.tracePaths(who)
	from, to := v.playing()
	wantPoints := int(math.Ceil((to-from)/pathStep-nearly)) + 1
	if got := len(v.onion.main); got != wantPoints {
		t.Fatalf("%d path points, want %d including the end", got, wantPoints)
	}
	end := v.ghostAt(who, to)
	want := end.Tip(figure.MainHand)
	got := v.onion.main[len(v.onion.main)-1]
	for i, coordinate := range []float32{got.X, got.Y, got.Z} {
		if math.Abs(float64(coordinate)-want[i]) > 1e-6 {
			t.Errorf("last path point[%d] = %v, want end point %v", i, coordinate, want[i])
		}
	}
}

// The paths have a point every pathStep from the start of the playing to
// its end, and a tick of the blade's edge every frame, from the tip along
// the edge; a hand that holds nothing has no ticks.
func TestOnionPathsTickTheEdgeEveryFrame(t *testing.T) {
	var p paths
	at := func(t float64) (tip, edge, off, fist [3]float64, ok bool) {
		return [3]float64{t, 1, 0}, [3]float64{0, 0, 1}, [3]float64{0, t, 0}, [3]float64{t, 0, 0}, true
	}
	p.trace(0, 0.5, at)
	if len(p.main) != 61 || len(p.fist) != 61 || len(p.off) != 61 {
		t.Fatalf("%d, %d, %d points, want 61 each", len(p.main), len(p.fist), len(p.off))
	}
	if len(p.ticks) != 31 {
		t.Fatalf("%d ticks over half a second, want 31", len(p.ticks))
	}
	for i, tk := range p.ticks {
		if math.Abs(float64(tk[0].X)-float64(i)*edgeEvery) > 1e-5 || tk[1].Z-tk[0].Z != edgeTick || tk[1].X != tk[0].X {
			t.Fatalf("tick %d runs from %v to %v", i, tk[0], tk[1])
		}
	}
	if p.fist[60].X != 0.5 {
		t.Errorf("the fist's path ends at %v", p.fist[60])
	}
	p.trace(0, 0.5, func(t float64) (tip, edge, off, fist [3]float64, ok bool) { return })
	if len(p.ticks) != 0 || len(p.main) != 61 {
		t.Errorf("an empty hand: %d ticks, %d points", len(p.ticks), len(p.main))
	}
}

// The paths run over the whole playing: the last points are where the
// figure at its end has the tip and the fist.
func TestThePathsEndWhereTheFigureDoes(t *testing.T) {
	v := posingSlash(t, 0.15)
	useIronbound(t, v)
	who := v.personNow()
	v.tracePaths(who)
	from, to := v.playing()
	if want := int(math.Ceil((to-from)/pathStep-nearly)) + 1; len(v.onion.main) != want || len(v.onion.fist) != want {
		t.Fatalf("%d and %d points, want %d", len(v.onion.main), len(v.onion.fist), want)
	}
	g := v.ghostAt(who, to)
	last := v.onion.main[len(v.onion.main)-1]
	for i, c := range []float32{last.X, last.Y, last.Z} {
		if want := g.Tip(figure.MainHand)[i]; math.Abs(float64(c)-want) > 1e-5 {
			t.Errorf("the tip's path ends at %v on axis %d, want %v", c, i, want)
		}
	}
}
