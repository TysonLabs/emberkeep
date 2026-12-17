package impact

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/flycam"
)

func TestAHitHoldsTheBodyThenLetsItGo(t *testing.T) {
	var m Felt
	if got := m.Pass(0.016); got != 0.016 {
		t.Errorf("with no hit the body moves %v of 0.016 s", got)
	}
	m.Kick(Light) // holds 50 ms
	for range 3 {
		if got := m.Pass(0.016); got != 0 {
			t.Errorf("in the hold the body moves %v s", got)
		}
	}
	if got := m.Pass(0.016); !near(got, 0.014, 1e-9) {
		t.Errorf("the frame the hold ends the body moves %v s, want the 14 ms after it", got)
	}
	if got := m.Pass(0.016); got != 0.016 {
		t.Errorf("after the hold the body moves %v s", got)
	}
}

func TestTheShakeFadesAndAHarderHitTakesOver(t *testing.T) {
	var m Felt
	m.Kick(Heavy)
	if m.Now() != 5 {
		t.Fatalf("a heavy hit shakes %v px, want 5", m.Now())
	}
	m.Pass(0.04) // a quarter of 160 ms
	if !near(m.Now(), 5*0.75*0.75, 1e-9) {
		t.Errorf("a quarter of the way the shake is %v px, want 5 × (1 − 0.25)²", m.Now())
	}
	m.Kick(Light) // 2 px: softer than what is left
	if !near(m.Now(), 5*0.75*0.75, 1e-9) {
		t.Errorf("a softer hit cut the shake to %v px", m.Now())
	}
	m.Kick(Ground)
	if m.Now() != 6 {
		t.Errorf("a harder hit shakes %v px, want 6", m.Now())
	}
	m.Pass(0.2)
	if m.Now() != 0 {
		t.Errorf("after its time the shake is %v px", m.Now())
	}
	cam := flycam.Camera{Yaw: 1, Pitch: 0.2}
	if got := m.Shaken(cam, gameFOV); got != cam {
		t.Errorf("with no shake the camera moved to %+v", got)
	}
	m.Kick(Ground)
	m.Pass(0.01)
	got := m.Shaken(cam, gameFOV)
	if got == cam {
		t.Error("a shake does not move the camera")
	}
	// 6 px of 720 is under a degree: the view only trembles.
	if d := max(abs32(got.Yaw-cam.Yaw), abs32(got.Pitch-cam.Pitch)); d > 0.02 {
		t.Errorf("the shake turns the view %v rad", d)
	}
}

func TestTheShakeDoesNotTurnTheCameraPastStraightUp(t *testing.T) {
	cam := flycam.Camera{}
	cam.Look(0, 10) // the furthest up the camera permits
	var m Felt
	m.Kick(Ground) // its first sample shakes upward
	if got := m.Shaken(cam, gameFOV); got.Pitch > cam.Pitch {
		t.Errorf("the shake turned the camera past its upper limit: %v to %v", cam.Pitch, got.Pitch)
	}
}

func TestTheShakeFadesAsTheSquareOfWhatIsLeft(t *testing.T) {
	var m Felt
	m.Kick(Ground) // 6 px, 200 ms
	for _, c := range []struct{ after, want float64 }{{0.05, 6 * 0.75 * 0.75}, {0.05, 6 * 0.5 * 0.5}, {0.05, 6 * 0.25 * 0.25}} {
		m.Pass(c.after)
		if !near(m.Now(), c.want, 1e-9) {
			t.Errorf("the shake is %v px, want %v", m.Now(), c.want)
		}
	}
}

func TestHoldAndCalmKeepTheHitStopWithoutTheShake(t *testing.T) {
	var m Felt
	m.Hold(Ground)
	if m.Now() != 0 || !near(m.Holding(), 0.080, 1e-12) {
		t.Errorf("Hold: shake %v px, hold %v s; want no shake and 80 ms", m.Now(), m.Holding())
	}
	m.Kick(Heavy)
	m.Calm()
	if m.Now() != 0 || m.Holding() == 0 {
		t.Errorf("Calm: shake %v px, hold %v s; want no shake and the hold kept", m.Now(), m.Holding())
	}
	cam := flycam.Camera{Yaw: 1}
	if got := m.Shaken(cam, gameFOV); got != cam {
		t.Error("a calmed shake still moves the camera")
	}
}

func TestAHitByACreatureShakesAndDoesNotHold(t *testing.T) {
	var m Felt
	m.Kick(Creature)
	if m.Now() != 3 || m.Holding() != 0 {
		t.Errorf("a creature's hit: shake %v px, hold %v s; want 3 px and none", m.Now(), m.Holding())
	}
	m.Pass(0.12)
	if m.Now() != 0 {
		t.Errorf("after 120 ms the shake is %v px", m.Now())
	}
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// gameFOV is the game's field of view, in degrees.
const gameFOV = 70

func near(a, b, by float64) bool { return math.Abs(a-b) <= by }
