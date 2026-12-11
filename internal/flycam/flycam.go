// Package flycam is a free-flying camera: it moves in any direction and is
// not affected by gravity or collision. It holds only the maths, so it does
// not depend on a graphics library.
package flycam

import "math"

// maxPitch stops the camera just short of straight up or down, where the
// view direction would line up with the up vector.
const maxPitch = math.Pi/2 - 0.01

// Camera is a position and a view direction. Yaw turns around the vertical
// axis and pitch tilts up and down, both in radians. With yaw and pitch at
// zero the camera looks along +X.
type Camera struct {
	X, Y, Z    float32
	Yaw, Pitch float32
}

// Look turns the camera by the given angles in radians. Positive yaw turns
// right, positive pitch tilts up. Pitch is clamped.
func (c *Camera) Look(yaw, pitch float32) {
	c.Yaw = float32(math.Mod(float64(c.Yaw+yaw), 2*math.Pi))
	c.Pitch += pitch
	if c.Pitch > maxPitch {
		c.Pitch = maxPitch
	}
	if c.Pitch < -maxPitch {
		c.Pitch = -maxPitch
	}
}

// Forward returns the unit vector the camera looks along.
func (c *Camera) Forward() (x, y, z float32) {
	sy, cy := math.Sincos(float64(c.Yaw))
	sp, cp := math.Sincos(float64(c.Pitch))
	return float32(cy * cp), float32(sp), float32(sy * cp)
}

// Move shifts the camera. forward and right are along the level view
// direction, so looking up or down does not change walking speed; up is
// straight up. Each is a distance in blocks.
func (c *Camera) Move(forward, right, up float32) {
	sy, cy := math.Sincos(float64(c.Yaw))
	fx, fz := float32(cy), float32(sy)
	c.X += fx*forward - fz*right
	c.Z += fz*forward + fx*right
	c.Y += up
}

// LookAt points the camera at a target position.
func (c *Camera) LookAt(x, y, z float32) {
	dx, dy, dz := float64(x-c.X), float64(y-c.Y), float64(z-c.Z)
	c.Yaw, c.Pitch = 0, 0
	c.Look(float32(math.Atan2(dz, dx)), float32(math.Atan2(dy, math.Hypot(dx, dz))))
}
