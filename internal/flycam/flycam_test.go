package flycam

import (
	"math"
	"testing"
)

func near(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-5 }

func TestForward(t *testing.T) {
	cases := []struct {
		yaw, pitch float32
		x, y, z    float32
	}{
		{0, 0, 1, 0, 0},
		{math.Pi / 2, 0, 0, 0, 1},
		{math.Pi, 0, -1, 0, 0},
		{0, math.Pi / 4, float32(math.Sqrt2 / 2), float32(math.Sqrt2 / 2), 0},
	}
	for _, tc := range cases {
		c := Camera{Yaw: tc.yaw, Pitch: tc.pitch}
		x, y, z := c.Forward()
		if !near(x, tc.x) || !near(y, tc.y) || !near(z, tc.z) {
			t.Errorf("yaw %v pitch %v: forward (%v,%v,%v), want (%v,%v,%v)", tc.yaw, tc.pitch, x, y, z, tc.x, tc.y, tc.z)
		}
		if l := x*x + y*y + z*z; !near(l, 1) {
			t.Errorf("yaw %v pitch %v: forward length² %v", tc.yaw, tc.pitch, l)
		}
	}
}

func TestPitchIsClamped(t *testing.T) {
	var c Camera
	c.Look(0, 10)
	if c.Pitch != maxPitch {
		t.Errorf("pitch after looking far up = %v, want %v", c.Pitch, float32(maxPitch))
	}
	c.Look(0, -20)
	if c.Pitch != -maxPitch {
		t.Errorf("pitch after looking far down = %v, want %v", c.Pitch, float32(-maxPitch))
	}
	if _, y, _ := c.Forward(); y <= -1 {
		t.Errorf("forward is straight down (y=%v)", y)
	}
}

func TestMove(t *testing.T) {
	// Facing +X: forward is +X, right is +Z.
	c := Camera{}
	c.Move(2, 3, 4)
	if !near(c.X, 2) || !near(c.Y, 4) || !near(c.Z, 3) {
		t.Errorf("facing +X: position (%v,%v,%v), want (2,4,3)", c.X, c.Y, c.Z)
	}
	// Facing +Z: forward is +Z, right is -X.
	c = Camera{Yaw: math.Pi / 2}
	c.Move(2, 3, 0)
	if !near(c.X, -3) || !near(c.Z, 2) {
		t.Errorf("facing +Z: position (%v,%v), want (-3,2)", c.X, c.Z)
	}
	// Looking steeply up must not slow or lift level movement.
	c = Camera{Pitch: 1.2}
	c.Move(5, 0, 0)
	if !near(c.X, 5) || !near(c.Y, 0) {
		t.Errorf("pitched: position (%v,%v), want (5,0)", c.X, c.Y)
	}
}

func TestLookAt(t *testing.T) {
	c := Camera{X: 1, Y: 2, Z: 3, Yaw: 2, Pitch: -1}
	c.LookAt(1+3, 2+5, 3-4)
	x, y, z := c.Forward()
	l := float32(math.Sqrt(3*3 + 5*5 + 4*4))
	if !near(x, 3/l) || !near(y, 5/l) || !near(z, -4/l) {
		t.Errorf("forward (%v,%v,%v), want (%v,%v,%v)", x, y, z, 3/l, 5/l, -4/l)
	}
}
