package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The black sky of #539, for a test build only: every 2 seconds for 5
// minutes the log says which colours the game worked out for the frame, and
// what the graphics card holds after each step of drawing it. The first
// step that is black, or a colour that is, says where to look.

const (
	skyDiagEvery = 2 * time.Second
	skyDiagFor   = 5 * time.Minute
)

// skyDiag is the diagnosis under way. on is true in a frame it looks at.
var skyDiag struct {
	on          bool
	began, last time.Time
}

// skyDiagFrame starts a frame: it says whether this one is looked at, and
// logs the colours of its light.
func skyDiagFrame(s *scene, f fog, cave float32, underwater bool) {
	d, now := &skyDiag, time.Now()
	if d.began.IsZero() {
		d.began = now
	}
	d.on = glog != nil && now.Sub(d.began) < skyDiagFor && now.Sub(d.last) >= skyDiagEvery
	if !d.on {
		return
	}
	d.last = now
	l := s.day.look
	glog.Printf("sky539: loaded %v, look %s, hour %v, cave %v, underwater %v", s.loaded, s.look, s.day.hour, cave, underwater)
	glog.Printf("sky539: sky %v %s top %v again %v; horizon %v air %v; fog %v %v %v %v", l.Sky, bitsOf(l.Sky), s.day.top, slowColour(l.Sky), l.Horizon, s.air.color, f.color, f.start, f.end, f.most)
	prop := rl.Color{}
	if propMaterial.Maps != nil {
		prop = propMaterial.GetMap(rl.MapDiffuse).Color
	}
	glog.Printf("sky539: sky light %v sun light %v tint %v %s; plants %v again %v, lamps %v", l.SkyLight, l.SunLight, s.day.tint, bitsOf(s.day.tint), prop, slowColour(s.day.tint), propLamps)
}

// skyDiagStep logs the pixels after a step of the frame.
func skyDiagStep(step string) {
	if !skyDiag.on {
		return
	}
	rl.DrawRenderBatchActive()
	img := rl.LoadImageFromScreen()
	defer rl.UnloadImage(img)
	var b strings.Builder
	for _, p := range [][2]float32{{0.5, 0.03}, {0.05, 0.05}, {0.95, 0.05}, {0.5, 0.25}, {0.5, 0.45}, {0.5, 0.8}, {0.2, 0.9}} {
		c := rl.GetImageColor(*img, int32(p[0]*float32(img.Width-1)), int32(p[1]*float32(img.Height-1)))
		fmt.Fprintf(&b, " %02x%02x%02x/%02x", c.R, c.G, c.B, c.A)
	}
	glog.Printf("sky539: pixels after %s:%s", step, b.String())
	rl.CheckErrors() // a graphics error goes to the log
}

// bitsOf gives the exact numbers, for a fault the rounded ones hide.
func bitsOf(c [3]float32) string {
	return fmt.Sprintf("(%08x %08x %08x)", math.Float32bits(c[0]), math.Float32bits(c[1]), math.Float32bits(c[2]))
}

// slowColour works out what colour does, another way, to compare.
func slowColour(c [3]float32) [3]int {
	var out [3]int
	for i, v := range c {
		out[i] = int(math.Round(float64(v) * 255))
	}
	return out
}
