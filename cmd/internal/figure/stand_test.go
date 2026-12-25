package figure

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
)

// inPart says whether a place is in a filled voxel of a part of the stand.
func inPart(s *standPart, p [3]float64) bool {
	o := s.at.Origin()
	var l [3]float64
	for k := range l {
		var e [3]float64
		e[k] = 1
		for j, to := range s.at.Apply(e) {
			l[k] += (to - o[j]) * (p[j] - o[j])
		}
	}
	at := func(k int, joint float32) int {
		return int(math.Floor(l[k]/float64(s.g.voxel()) + float64(joint)))
	}
	return s.g.filled(at(0, s.g.px), at(1, s.g.py), at(2, s.g.pz))
}

func standWith(t *testing.T, look Look) *Stand {
	t.Helper()
	s, err := NewStand(look, false)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Every weapon leans in on the wood of the stand: its foot is on the ground,
// its upper half touches the stand, and it goes into nothing that is worn.
func TestEveryWeaponLeansOnTheStand(t *testing.T) {
	var worn []standPart
	for _, tier := range Tiers() {
		look := LookOf(tier)
		look.MainHand, look.OffHand = "", ""
		worn = append(worn, standWith(t, look).parts[1:]...)
	}
	worn = append(worn, standWith(t, Look{Boots: "bog_walker_boots"}).parts[1:]...)
	for _, id := range ModelsFor(loot.MainHand) {
		s := standWith(t, Look{MainHand: id})
		wood, weapon := &s.parts[0], &s.parts[1]
		low, touch, deep, inWorn := math.Inf(1), math.Inf(-1), 0, 0
		for _, p := range weapon.g.corners(weapon.at) {
			low = min(low, p[1])
			near := p
			near[2] -= 0.02 // towards the stand
			if inPart(wood, near) {
				touch = max(touch, p[1])
			}
			near[2] = p[2] + 0.02
			if inPart(wood, near) {
				deep++
			}
			for i := range worn {
				if inPart(&worn[i], p) {
					inWorn++
					break
				}
			}
		}
		if math.Abs(low) > 1e-6 {
			t.Errorf("%s is %.3f above the ground", id, low)
		}
		if touch < 1 {
			t.Errorf("%s touches the stand at a height of %.2f, want its upper half to", id, touch)
		}
		if deep > 0 || inWorn > 0 {
			t.Errorf("%s: %d corners in the wood and %d in what is worn", id, deep, inWorn)
		}
	}
}

// A corner of the wood can enter a sloping weapon between its voxel corners.
func TestWoodStaysOutsideTheWeapon(t *testing.T) {
	for _, id := range ModelsFor(loot.MainHand) {
		s := standWith(t, Look{MainHand: id})
		wood, weapon := &s.parts[0], &s.parts[1]
		for i, p := range wood.g.corners(wood.at) {
			// Step just inside the wood along each axis.
			for axis := range p {
				if i&(1<<axis) == 0 {
					p[axis] += 0.0001
				} else {
					p[axis] -= 0.0001
				}
			}
			if inPart(weapon, p) {
				t.Errorf("%s overlaps the stand at %v", id, p)
				break
			}
		}
	}
}

// The crossbar does not reach past the shoulders of any tier's chest.
func TestTheCrossbarIsWithinTheShoulders(t *testing.T) {
	bare := standWith(t, Look{})
	barLo, barHi := math.Inf(1), math.Inf(-1)
	for _, p := range bare.parts[0].g.corners(bare.parts[0].at) {
		if p[1] > barRow/float64(standPerBlock) {
			barLo, barHi = min(barLo, p[2]), max(barHi, p[2])
		}
	}
	if barHi-barLo < 1 || math.Abs(barHi+barLo) > 1e-6 {
		t.Errorf("the bar is from %.2f to %.2f, want at least a block, in the middle", barLo, barHi)
	}
	for _, tier := range Tiers() {
		s := standWith(t, Look{Chest: tier.ID()})
		lo, hi := math.Inf(1), math.Inf(-1)
		for i := range s.parts[1:] {
			for _, p := range s.parts[1+i].g.corners(s.parts[1+i].at) {
				lo, hi = min(lo, p[2]), max(hi, p[2])
			}
		}
		if barLo < lo || barHi > hi {
			t.Errorf("%s: the bar is from %.2f to %.2f, the shoulders from %.2f to %.2f", tier.ID(), barLo, barHi, lo, hi)
		}
	}
}

// The gear alone is what NewStand has on, without the wood, and an item of a
// type with no model of a tier stands where the tier's weapon would.
func TestStandGearIsTheStandWithoutItsWood(t *testing.T) {
	look := LookOf(Tiers()[0])
	whole := standWith(t, look)
	gear, err := NewStandGear(look, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(gear.parts) == 0 || len(gear.parts) != len(whole.parts)-1 {
		t.Fatalf("%d parts, and the stand has %d with its wood", len(gear.parts), len(whole.parts))
	}
	for i := range gear.parts {
		if gear.parts[i].at != whole.parts[i+1].at {
			t.Errorf("part %d is elsewhere", i)
		}
	}
	look.MainHand, look.OffHand = "", ""
	none, err := NewStandGear(look, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range StarterItems(false) {
		s, err := NewStandGear(look, it, false)
		if err != nil {
			t.Fatal(err)
		}
		if len(s.parts) <= len(none.parts) {
			t.Errorf("%s: nothing is added", it.Name)
			continue
		}
		s.parts = s.parts[len(none.parts):]
		if lo, hi := s.Box(); math.Abs(lo[1]) > 1e-6 || hi[1] < 0.5 {
			t.Errorf("%s stands from %.3f to %.3f", it.Name, lo[1], hi[1])
		}
	}
	if bare, err := NewStandGear(Look{}, nil, true); err != nil || bare.whole.VertexCount != 0 {
		t.Errorf("nothing on: %v, %d corners", err, bare.whole.VertexCount)
	}
}
