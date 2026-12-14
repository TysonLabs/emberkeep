package main

import (
	"math"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/mesh"
)

func near(a, b, by float32) bool { return float32(math.Abs(float64(a-b))) <= by }

// The sun's picture is centred on the character, and a point further from
// the sun along one of its rays falls on the same spot, further away. That
// is what makes a shadow: the two are compared.
func TestWhereAPointFallsInTheSunsPicture(t *testing.T) {
	view, proj := shadowView(100, 20, 300)
	m := rl.MatrixMultiply(view, proj)
	u, v, d := shadowPlace(m, 100, 20+shadowLift, 300)
	mid := float32((shadowBack - shadowNear) / (shadowFar - shadowNear))
	if !near(u, 0.5, 1e-4) || !near(v, 0.5, 1e-4) || !near(d, mid, 1e-4) {
		t.Errorf("the middle of the character falls at %v, %v, distance %v; want 0.5, 0.5, %v", u, v, d, mid)
	}
	dir, _, _ := mesh.Sun()
	const along = 6
	u2, v2, d2 := shadowPlace(m, 100-dir[0]*along, 20+shadowLift-dir[1]*along, 300-dir[2]*along)
	if !near(u2, u, 1e-4) || !near(v2, v, 1e-4) {
		t.Errorf("a point down the same ray falls at %v, %v; want the same spot %v, %v", u2, v2, u, v)
	}
	if want := d + along/float32(shadowFar-shadowNear); !near(d2, want, 1e-4) {
		t.Errorf("it is at distance %v, want %v: %v blocks further from the sun", d2, want, along)
	}
	// A point up the body is higher in the picture, and one at the edge of
	// the square the picture covers is at its edge.
	if _, vUp, _ := shadowPlace(m, 100, 20+shadowLift+1, 300); !(vUp > v) {
		t.Errorf("a point above the middle falls at v %v, want above %v", vUp, v)
	}
	// A step across the sun's rays, level with the ground.
	sx, sz := dir[2], -dir[0]
	l := float32(math.Hypot(float64(sx), float64(sz)))
	uEdge, vEdge, _ := shadowPlace(m, 100+sx/l*shadowHalf, 20+shadowLift, 300+sz/l*shadowHalf)
	if !(near(uEdge, 0, 1e-3) || near(uEdge, 1, 1e-3)) || !near(vEdge, 0.5, 1e-3) {
		t.Errorf("a point %v blocks to the side falls at %v, %v; want the edge of the picture", shadowHalf, uEdge, vEdge)
	}
}

// The picture must hold the whole character in any pose, with a weapon,
// and see it from outside any roof it could stand under.
func TestTheSunsPictureHoldsTheCharacter(t *testing.T) {
	if shadowHalf < 3.5 {
		t.Errorf("the picture reaches %v blocks from the character; a body of 3 blocks with a long sword needs 3.5", shadowHalf)
	}
	if !(shadowNear < shadowBack-shadowHalf*2) || !(shadowFar > shadowBack+shadowHalf*2) {
		t.Errorf("the sun's eye sees from %v to %v, and the character is at %v", shadowNear, shadowFar, shadowBack)
	}
	// The bias is under one voxel, so a part one voxel proud of another
	// still shades it.
	if shadowBias >= 1.0/16 {
		t.Errorf("a bias of %v blocks would lose the shadow of one voxel", shadowBias)
	}
}

func TestAShadowIsDarkerAndBluer(t *testing.T) {
	tint := shadowTint()
	for c, v := range tint {
		if !(v > 0.25 && v < 0.85) {
			t.Errorf("colour %d keeps %v of its light in shadow, want a clear but not black shadow", c, v)
		}
	}
	if !(tint[2] > tint[0]) {
		t.Errorf("tint %v: want more blue kept than red, as the sky lights a shadow", tint)
	}
}

func TestBothShadersLookTheShadowUp(t *testing.T) {
	for name, source := range map[string]string{"block": blockFragmentShader, "character": voxFragmentShader} {
		if strings.Count(source, "// SHADOW\n") != 1 {
			t.Fatalf("the %s shader has no one place for the shadow lookup", name)
		}
		got := withShadow(source)
		if strings.Contains(got, "// SHADOW") || strings.Contains(got, "SPREAD") || strings.Contains(got, "BIAS") {
			t.Errorf("the %s shader still has a placeholder", name)
		}
		if !strings.Contains(got, "float figureShade(vec3 world)") || !strings.Contains(got, "figureShade(fragWorld") {
			t.Errorf("the %s shader does not define and use the lookup", name)
		}
		if strings.Index(got, "float figureShade(vec3 world)") > strings.Index(got, "figureShade(fragWorld") {
			t.Errorf("the %s shader uses the lookup before it is defined", name)
		}
	}
}
