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
// after the hit; and the first-person keys while those are posed.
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
	v.toggleTrack()
	if got := len(v.onionKeys()); got != len(pose.Slash.FP) {
		t.Errorf("posing first person: %d ghost keys, want %d", got, len(pose.Slash.FP))
	}
}

func TestOnionKeysReturnToTheOwnTrackAfterPosing(t *testing.T) {
	v := posingSlash(t, 0.15)
	v.toggleTrack()
	v.togglePose()
	keys := v.onionKeys()
	if len(keys) != len(pose.Slash.Keys) {
		t.Fatalf("after posing: %d ghost keys, want %d", len(keys), len(pose.Slash.Keys))
	}
	for i, k := range pose.Slash.Keys {
		if want := v.clockAt(k.At); math.Abs(keys[i]-want) > 1e-9 {
			t.Errorf("after posing, key %d at %v, want own-track key at %v", i, keys[i], want)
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
