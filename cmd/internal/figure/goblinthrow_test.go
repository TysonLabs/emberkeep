package figure

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The Goblin Sapper's bomb and the Goblin Shaman's staff do what their
// attacks need (#627): a shot leaves level and ahead, as it flies the way
// its bone points; at the hit the weapon points ahead, and on a hit on the
// ground not up; from the hit on it does not sink into the ground; and the
// clip ends in the stance it began in, so nothing jumps.
func TestTheGoblinsPointTheirWeaponsAtTheHit(t *testing.T) {
	along := func(m rig.Mat, axis int) (d [3]float64) {
		var p [3]float64
		p[axis] = 1
		o, e := m.Origin(), m.Apply(p)
		for i := range d {
			d[i] = e[i] - o[i]
		}
		return d
	}
	for _, c := range []struct{ kind, weapon string }{{"goblin_sapper", "bomb"}, {"goblin_shaman", "staff"}} {
		k := creature.Named(c.kind)
		if n := len(k.Rig.Bones); n < 16 || n > 24 {
			t.Errorf("%s has %d bones, want 16 to 24", k.Name, n)
		}
		parts, err := creatureParts(k)
		if err != nil {
			t.Fatal(err)
		}
		m := newCreature(k, parts, false)
		for _, p := range []struct {
			clip *creature.Clip
			hit  float64
		}{{k.AttackClip, k.Attack.WindUp}, {k.SpecialClip, k.Special.WindUp}} {
			at := func(s float64) (Figure, float64) {
				a := creature.Animator{Kind: k}
				a.Show(creature.Motions["stand"], p.clip, s)
				f := Figure{Model: &m}
				f.Stance, f.Lift = a.Stance(nil)
				return f, a.Shift()
			}
			for _, mark := range p.clip.Marks {
				if mark.VFX == "" || mark.Ground {
					continue
				}
				f, shift := at(mark.At)
				bone, ok := f.Bone(mark.Bone)
				if !ok {
					t.Fatalf("%s has no %s", k.Name, mark.Bone)
				}
				d := along(bone, 0)
				if up := math.Asin(d[1]) * 180 / math.Pi; math.Abs(up) > 10 || d[0] < 0.95 {
					t.Errorf("%s: %s leaves %.0f degrees up, toward %.2f", p.clip.Name, mark.VFX, up, d)
				}
				if o := bone.Origin(); o[0]+shift < 0 || o[1] < 1 {
					t.Errorf("%s: %s starts at %.2f, behind the goblin or too low", p.clip.Name, mark.VFX, o)
				}
			}
			f, _ := at(p.hit)
			weapon, _ := f.Bone(c.weapon)
			if d := along(weapon, 1); d[0] < 0.6 || p.clip == k.SpecialClip && d[1] > 0 {
				t.Errorf("%s: at the hit the %s points toward %.2f", p.clip.Name, c.weapon, d)
			}
			for s := p.hit; s < p.clip.Length(); s += 0.01 {
				f, _ := at(s)
				low := math.Inf(1)
				placed := f.place()
				for bone, g := range parts {
					if k.Rig.Bones[bone].Name == c.weapon {
						for _, p := range g.corners(placed[bone]) {
							low = min(low, p[1])
						}
					}
				}
				if low < -0.1 {
					t.Errorf("%s: at %.2f s the %s is %.2f blocks in the ground", p.clip.Name, s, c.weapon, -low)
					break
				}
			}
			first, _ := at(0)
			last, _ := at(p.clip.Length())
			a, _ := first.Bone(c.weapon)
			b, _ := last.Bone(c.weapon)
			for axis := range 3 {
				u, v := along(a, axis), along(b, axis)
				if dot := u[0]*v[0] + u[1]*v[1] + u[2]*v[2]; dot < math.Cos(math.Pi/180) {
					t.Errorf("%s: the %s ends %.0f degrees from where it began", p.clip.Name, c.weapon, math.Acos(dot)*180/math.Pi)
					break
				}
			}
		}
	}
}
