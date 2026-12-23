package dragon

import (
	"math"
	"testing"
)

const step = 1.0 / 60

func finite(p Pose) bool {
	for _, b := range p.Bones {
		for a := range 3 {
			for _, v := range [4]float64{b.At[a], b.Turn[0][a], b.Turn[1][a], b.Turn[2][a]} {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					return false
				}
			}
		}
	}
	return !math.IsNaN(p.Glow)
}

// upright says that no bone is turned inside out.
func upright(p Pose) bool {
	for _, b := range p.Bones {
		if dot(cross(b.Turn[0], b.Turn[1]), b.Turn[2]) < 0.3 {
			return false
		}
	}
	return true
}

// From any movement to any other, nothing jumps: that is what would startle.
func TestTheDragonNeverJumps(t *testing.T) {
	for _, from := range Moves {
		for _, to := range Moves {
			d := New()
			d.Play(from)
			for range int(2.3 / step) {
				d.Update(step)
			}
			was := d.Pose()
			d.Play(to)
			for i := range int((Seconds(to) + 3) / step) {
				p := d.Pose()
				if !finite(p) || !upright(p) {
					t.Fatalf("%s to %s, %.2f s: a bone is lost or turned inside out", from, to, float64(i)*step)
				}
				for b := range p.Bones {
					// 0.55 blocks in 1/60 s is a paw's quickest.
					if far := length(sub(p.Bones[b].At, was.Bones[b].At)); far > 0.55 {
						t.Fatalf("%s to %s, %.2f s: bone %d jumps %.2f blocks", from, to, float64(i)*step, b, far)
					}
				}
				was = p
				d.Update(step)
			}
		}
	}
}

func TestMovementsGoOnToTheRightOne(t *testing.T) {
	for move, want := range map[string]string{Hum: Sleep, Pat: SleepOpen, LookUp: Idle, HideFace: Idle, Sleep: Sleep, SleepOpen: SleepOpen, Stir: Stir, Idle: Idle} {
		d := New()
		if !d.Play(move) {
			t.Fatalf("no movement %q", move)
		}
		for range int((Seconds(move) + 0.5) / step) {
			d.Update(step)
		}
		if d.Move() != want {
			t.Errorf("after %s: %s, want %s", move, d.Move(), want)
		}
	}
	d := New()
	if d.Play("roar") || d.Move() != Sleep {
		t.Error("it has a roar")
	}
}

// Each moment has one pair of eyes and one mouth, asleep they are shut, and
// every face it asks for is a part that was made.
func TestTheFace(t *testing.T) {
	have := map[string]bool{}
	for _, p := range Sculpt(false) {
		have[p.Show] = true
	}
	for _, m := range Moves {
		d := New()
		d.Play(m)
		for range int(Seconds(m) / step) {
			p := d.Pose()
			eyes, mouths := 0, 0
			for _, f := range eyeFaces {
				if p.Shows(f) {
					eyes++
				}
			}
			for _, f := range mouthFaces {
				if p.Shows(f) {
					mouths++
				}
			}
			if eyes != 1 || mouths != 1 {
				t.Fatalf("%s: %d eyes and %d mouths show", m, eyes, mouths)
			}
			for _, s := range p.show {
				if !have[s] {
					t.Fatalf("%s: no part shows %q", m, s)
				}
			}
			switch d.Move() {
			case Sleep, SleepOpen, Stir, Hum, Pat:
				if !p.Shows(EyesShut) {
					t.Fatalf("%s: its eyes are not shut", m)
				}
			}
			d.Update(step)
		}
	}
}

// Nothing goes under the floor by more than a paw's softness, out of Reach
// or over Top, and a keeper at the three places is never touched, but by the
// pat.
func TestWhereItIs(t *testing.T) {
	stand := map[string]V3{"SeeAt": SeeAt, "SongAt": SongAt}
	parts := Sculpt(false)
	for _, m := range Moves {
		d := New()
		if m == Pat {
			d.Play(SleepOpen)
			for range 300 {
				d.Update(step)
			}
		}
		d.Play(m)
		lowest := math.Inf(1)
		for s := 0.0; s < Seconds(m); s += 0.4 {
			p := d.Pose()
			for _, part := range parts {
				if !p.Shows(part.Show) {
					continue
				}
				b := p.Bones[part.Bone]
				for i := 0; i < len(part.Quads); i += 3 {
					q := part.Quads[i].At[0]
					v := b.To(V3{float64(q[0]), float64(q[1]), float64(q[2])})
					lowest = min(lowest, v[1])
					if math.Hypot(v[0], v[2]) > Reach || v[1] > Top {
						t.Fatalf("%s at %.1f s: bone %d is out of its room, at %.1f", m, s, part.Bone, v)
					}
					for name, k := range stand {
						if m != Pat && v[1] < 3 && math.Hypot(v[0]-k[0], v[2]-k[2]) < 0.8 {
							t.Fatalf("%s at %.1f s: bone %d is where the keeper stands, at %s", m, s, part.Bone, name)
						}
					}
				}
			}
			for range 24 {
				d.Update(step)
			}
		}
		if lowest < -1.1 {
			t.Errorf("%s: %.2f blocks under the floor", m, -lowest)
		}
	}
}

// Asleep, the egg cannot be seen by a keeper; with the arms open it can.
func TestTheEggIsHiddenAndThenSeen(t *testing.T) {
	seen := func(move string) float64 {
		d := New()
		d.Play(move)
		for range 360 {
			d.Update(step)
		}
		p := d.Pose()
		eye := add(SeeAt, V3{0, 2.69, 0})
		shown, n := 0, 0
		for x := -1.2; x <= 1.21; x += 0.4 {
			for y := 0.6; y <= 4.2; y += 0.4 {
				n++
				to := add(EggAt, V3{x, y, 1.2})
				if !blocked(p, eye, to) {
					shown++
				}
			}
		}
		return float64(shown) / float64(n)
	}
	if s := seen(Sleep); s > 0.05 {
		t.Errorf("asleep, %.0f%% of the egg is seen", 100*s)
	}
	if s := seen(SleepOpen); s < 0.95 {
		t.Errorf("with the arms open, only %.0f%% of the egg is seen", 100*s)
	}
}

// blocked says whether a face of the dragon is between two places.
func blocked(p Pose, from, to V3) bool {
	way := sub(to, from)
	for _, part := range Sculpt(false) {
		if !p.Shows(part.Show) {
			continue
		}
		b := p.Bones[part.Bone]
		for _, q := range part.Quads {
			var c [4]V3
			for i := range c {
				c[i] = b.To(V3{float64(q.At[i][0]), float64(q.At[i][1]), float64(q.At[i][2])})
			}
			u, v := sub(c[1], c[0]), sub(c[3], c[0])
			n := cross(u, v)
			d := dot(n, way)
			if d == 0 {
				continue
			}
			t := dot(n, sub(c[0], from)) / d
			if t <= 0 || t >= 1 {
				continue
			}
			at := sub(add(from, mul(way, t)), c[0])
			if a, e := dot(at, u)/dot(u, u), dot(at, v)/dot(v, v); a >= 0 && a <= 1 && e >= 0 && e <= 1 {
				return true
			}
		}
	}
	return false
}

// The paw rests on the keeper's head and not in it.
func TestThePatIsSoft(t *testing.T) {
	d := New()
	d.Play(SleepOpen)
	for range 360 {
		d.Update(step)
	}
	d.Play(Pat)
	least := math.Inf(1)
	for d.Move() == Pat {
		b := d.Pose().Bones[bonePawR]
		for _, part := range Sculpt(false) {
			if part.Bone != bonePawR {
				continue
			}
			for _, q := range part.Quads {
				v := b.To(V3{float64(q.At[0][0]), float64(q.At[0][1]), float64(q.At[0][2])})
				if math.Hypot(v[0]-PatAt[0], v[2]-PatAt[2]) < 0.5 {
					least = min(least, v[1])
				}
			}
		}
		for range 6 {
			d.Update(step)
		}
	}
	if least < 2.75 || least > 3.3 {
		t.Errorf("the paw comes down to %.2f blocks, want about a keeper's 2.95", least)
	}
}

// The same three taps are three taps, and the egg comes to rest after each.
func TestTheEgg(t *testing.T) {
	e := NewEgg()
	if e.Play("hatch") {
		t.Error("it hatches, and nobody has decided that")
	}
	for range 3 {
		if !e.Play(EggTap) {
			t.Fatal("no tap")
		}
		moved := 0.0
		for e.Move() == EggTap {
			moved = max(moved, math.Abs(e.Pose().Bones[boneEgg].Turn[1][0]))
			e.Update(step)
		}
		if moved < 0.02 {
			t.Errorf("a tap moves it only %.3f", moved)
		}
	}
	for _, m := range EggMoves {
		e.Play(m)
		was := e.Pose()
		for range int(2 * EggSeconds(m) / step) {
			e.Update(step)
			p := e.Pose()
			if !finite(p) || length(sub(p.Bones[boneEgg].At, was.Bones[boneEgg].At)) > 0.2 {
				t.Fatalf("%s: it jumps", m)
			}
			was = p
		}
	}
	tucked, loose := NewEgg(), NewEgg()
	loose.Loose = true
	a, b := tucked.Pose(), loose.Pose()
	if !a.Shows(cornerIn) || a.Shows(cornerOut) || b.Shows(cornerIn) || !b.Shows(cornerOut) {
		t.Error("the corner of the blanket does not show as it is")
	}
}

// The slow computer's one stays small, and neither grows unseen.
func TestHowManyFaces(t *testing.T) {
	count := func(parts []Part) (n int) {
		for _, p := range parts {
			n += len(p.Quads)
		}
		return n
	}
	if n := count(Sculpt(true)); n > 170000 {
		t.Errorf("fine: %d faces", n)
	}
	if n := count(Sculpt(false)); n > 70000 {
		t.Errorf("coarse: %d faces", n)
	}
	if n := count(SculptEgg()); n > 10000 {
		t.Errorf("the egg: %d faces", n)
	}
}

func TestOddTimesDoNoHarm(t *testing.T) {
	d, e := New(), NewEgg()
	for _, dt := range []float64{math.NaN(), -1, 0, math.Inf(1), 1e9} {
		d.Update(dt)
		e.Update(dt)
		if !finite(d.Pose()) || !finite(e.Pose()) {
			t.Fatalf("after %g s a bone is lost", dt)
		}
	}
}
