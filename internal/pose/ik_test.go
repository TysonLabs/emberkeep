package pose

import (
	"math"
	"math/rand"
	"testing"
)

// The leg's IK puts the ankle where it is asked, over the reach of the
// leg, and keeps the foot's pitch.
func TestReachAnkleReachesThePoint(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for range 200 {
		p := Pose{Body: Standard, Hips: Standard.HipHeight() * (0.8 + 0.15*rng.Float64()), HipTwist: rng.Float64() - 0.5}
		for side := range 2 {
			p.Hip[side], p.Knee[side], p.HipOut[side] = rng.Float64()-0.3, 1.0+rng.Float64(), 0.2*rng.Float64() // bent: the goals are in reach
		}
		ankle, hip := ankles(&p)
		for side := range 2 {
			goal := ankle[side]
			for c := range goal {
				goal[c] += 0.15 * (rng.Float64() - 0.5)
			}
			pitch := p.Hip[side] - p.Knee[side] + p.Ankle[side]
			q := p
			reachAnkle(&q, side, hip[side], goal)
			got, _ := ankles(&q)
			if d := distance(got[side], goal); d > 1e-9 {
				t.Fatalf("the ankle is %v blocks from where it was asked", d)
			}
			if math.Abs(q.Hip[side]-q.Knee[side]+q.Ankle[side]-pitch) > 1e-12 {
				t.Fatal("the foot's pitch changed")
			}
		}
	}
}

// Standing, an attack that shifts the legs and turns the hips does not
// slide the planted feet; without the planting it would.
func TestPlantedFeetDoNotSlideDuringAnAttack(t *testing.T) {
	swing := swingClip(t)
	in := Input{Ground: true, Ready: true}
	a := settled(in)
	a.Start(swing)
	worst, unplanted := 0.0, 0.0
	was, _ := ankles(ptr(a.poseFK()))
	for a.act != nil {
		a.Advance(in, 1.0/60)
		for side, f := range a.Feet() {
			if a.act == nil { // the last frame: they are let go
				break
			}
			if !f.Planted {
				t.Fatalf("a foot is not planted during the attack")
			}
			worst = math.Max(worst, f.Slide)
			now, _ := ankles(ptr(a.poseFK()))
			unplanted = math.Max(unplanted, distance(now[side], was[side]))
		}
		was, _ = ankles(ptr(a.poseFK()))
	}
	if worst > 1e-9 || unplanted < 0.01 {
		t.Errorf("planted, a foot slid %v blocks in a frame; not planted it would slide %v", worst, unplanted)
	}
	// Walking lets the feet go at once.
	a.Start(swing)
	a.Advance(Input{Forward: 3, Ground: true, Ready: true}, 1.0/60)
	a.Advance(Input{Forward: 3, Ground: true, Ready: true}, 1.0/60)
	if f := a.Feet(); f[0].Planted || f[1].Planted || a.plantW != 0 {
		t.Error("walking, the feet are still planted")
	}
}

// Turning where it stands, the body turns over its planted feet, which
// do not slide, and steps when a foot falls too far behind.
func TestTurningInPlaceKeepsTheFeetDown(t *testing.T) {
	var a Animator
	m := Motions["turn in place"]
	a.Settle(m)
	steps, worst := 0, 0.0
	wasStepping := false
	planted := [2]bool{}
	clock := 0.0
	for range 90 { // 1.5 seconds: three quarters of a turn
		a.Play(m, clock, 1.0/60)
		clock += 1.0 / 60
		f := a.Feet()
		stepping := false
		for side := range f {
			if f[side].Planted && planted[side] { // planted the frame before too: not landing from a step
				worst = math.Max(worst, f[side].Slide)
			}
			stepping = stepping || !f[side].Planted
			planted[side] = f[side].Planted
		}
		if stepping && !wasStepping {
			steps++
		}
		wasStepping = stepping
		natural, _ := ankles(ptr(a.poseFK()))
		for side := range a.feet {
			if d := distance(a.feet[side].at, natural[side]); d > stepAt+0.2 {
				t.Fatalf("a foot is %v blocks from where the pose has it", d)
			}
		}
	}
	if worst > 1e-9 || steps < 2 || math.Abs(a.Facing()-89*math.Pi/60) > 1e-9 {
		t.Errorf("a planted foot slid %v blocks; %d steps; facing %v", worst, steps, a.Facing())
	}
}

// Every shipped clip, standing and acting, keeps its feet where they
// were: the planting changes none of its poses.
func TestThePlantingLeavesShippedClipsAsTheyWere(t *testing.T) {
	worst, name := 0.0, ""
	check := func(label string, a *Animator) {
		p, fk := a.Pose(), a.poseFK()
		pv, fv := v1Fields(&p), v1Fields(&fk)
		pv, fv = append(pv, v2Fields(&p)...), append(fv, v2Fields(&fk)...)
		for i := range pv {
			if d := math.Abs(pv[i] - fv[i]); d > worst {
				worst, name = d, label
			}
		}
	}
	for move, act := range Moves {
		for _, ready := range []bool{false, true} {
			// Settled in the stance it acts in: out of Ready for a
			// movement played out of it, such as Build Mode's swing
			// (#280). Leaving Ready while acting moves the legs, and the
			// planted feet keep them, as they should.
			in := Input{Ground: true, Ready: ready}
			a := &Animator{}
			for range 60 {
				a.Advance(in, 1.0/60)
			}
			a.Start(act)
			for i := 0; i < 240 && a.act != nil; i++ {
				a.Advance(in, 1.0/60)
				check(move, a)
			}
		}
	}
	for _, m := range MotionNames() {
		if Motions[m].Spin != 0 {
			continue
		}
		var a Animator
		a.Settle(Motions[m])
		for range 150 {
			a.Advance(Motions[m].Then, 1.0/60)
			check(m, &a)
		}
	}
	if worst > 1e-12 {
		t.Errorf("the planting moved %s by %v", name, worst)
	}
}
