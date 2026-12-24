package wildlife

import "math"

// Hold is how one part of a figure is held now. The drawing makes it larger
// by Scale, and by Tall again in height, about its joint; turns it about its
// joint by X, then Z, then Y, then Tilt, which is about z again; and puts it
// with the animal. Angles are in radians and turn as a.Pitch, a heading and
// a wing do. Scale 0: the part is not seen.
type Hold struct {
	Scale, Tall   float64
	X, Z, Y, Tilt float64
}

// crouch is how much of its legs' height an animal loses that creeps.
const crouch = 0.45

// Grown is the animal's size: 1, or less for a young one.
func (a *Animal) Grown() float64 {
	if a.Size == 0 {
		return 1
	}
	return a.Size
}

// Sunk is how far down its body is from where it stands, in voxels of its
// figure: it creeps, or rolls up on the ground.
func (a *Animal) Sunk() float64 {
	if a.Low == 0 && a.Curl == 0 {
		return 0
	}
	for _, p := range a.Kind.Figure {
		if p.Role == RoleLegFront {
			return p.Joint[1] * math.Max(a.Low*crouch, a.Curl)
		}
	}
	return 0
}

// Hold gives how a part is held now, by its role.
func (a *Animal) Hold(p *Part) Hold {
	h := Hold{Scale: 1, Tall: 1}
	level := -a.Pitch * a.Sit // what sits holds its head, legs and tail level
	switch p.Role {
	case RoleBody:
		h.Scale = 1 - 0.25*a.Curl
		if a.Curl >= 1 {
			h.Scale = 0 // the ball is all round it
		}
	case RoleBall:
		h.Scale = 0
		if a.Curl > 0.05 {
			h.Scale = 0.8 + 0.2*a.Curl
		}
		return h
	case RoleHead:
		h.Scale = math.Min(1, 1.7*(1-a.Curl))
		h.Z, h.Y, h.Tilt = -a.Head, -a.Look, level
	case RoleLegFront, RoleLegBack:
		swing := a.Legs * (1 - a.Sit)
		if p.Role == RoleLegBack {
			swing = -swing
		}
		if p.Opposite {
			swing = -swing
		}
		h.Z = swing
		h.Scale = 1 - a.Curl
		h.Tall = 1 - a.Low*crouch
		if p.Role == RoleLegBack {
			h.Tilt = a.Sit * (math.Pi/2 - a.Pitch) // folded forwards along the ground
		} else {
			h.Tilt = level
			if p.Joint[1] > 0 { // straight down, as long as its shoulder is high
				shoulder := p.Joint[1]*math.Cos(a.Pitch) + p.Joint[0]*math.Sin(a.Pitch)
				h.Tall *= 1 + a.Sit*(shoulder/p.Joint[1]-1)
			}
		}
	case RoleTail:
		h.Y, h.Tilt = a.Tail, level
		if a.Kind.habit(Sit) {
			// A brush: low as it walks, straight out as it runs, round its
			// feet as it sits.
			h.Z = 0.35 * (1 - a.Sit) * (1 - a.haste)
			h.Y = a.Tail*(1-a.Sit)*(1-0.7*a.haste) + a.Sit*1.75
		}
	case RoleTailTip:
		h.Y = a.Tail*0.8*(1-a.Sit) + a.Sit*(0.95+0.25*a.Tail)
	case RoleWingLeft:
		h.X = a.Wings
	case RoleWingRight:
		h.X = -a.Wings
	}
	return h
}

// Poses is how many poses a line-up of one kind shows.
const Poses = 7

// poses gives one kind in Poses poses in a row, for a picture: as it stands,
// in its stride, looking round, and then a ball, a peek out of it, and its
// young, for a kind that curls up; or sitting, leaping and running for it.
func poses(k *Kind, index int, x, y, z, yaw, step float64) []*Animal {
	var out []*Animal
	for i := range Poses {
		d := float64(i) * step
		a := &Animal{Kind: k, KindIndex: index, Yaw: yaw, Tint: i % len(k.Tints), Shine: 1}
		a.Pos = [3]float64{x + d*math.Cos(yaw), y, z + d*math.Sin(yaw)}
		curls := k.Fright == CurlUp
		switch {
		case i == 1:
			a.Legs, a.Tail = 0.5, 0.2
		case i == 2 && curls:
			a.Look, a.Head = 0.5, 0.3
		case i == 2:
			a.Sit, a.Pitch = 1, sitPitch
		case i == 3 && curls:
			a.Curl = peek
		case i == 3:
			a.Sit, a.Pitch, a.Look = 1, sitPitch, -farLook
		case i == 4 && curls:
			a.Curl = 1
		case i == 4:
			a.Low, a.Head = 1, -0.1
		case i >= 5 && curls && k.Row != nil:
			a.Size = k.Row.Size
		case i == 5:
			a.Pos[1] += 0.6
			a.Pitch, a.Head = -0.6, 0.3
		case i == 6:
			a.haste, a.Legs = 1, -0.55
		}
		out = append(out, a)
	}
	return out
}
