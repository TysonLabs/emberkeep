package creature

import (
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The bones of the cinderhound, in the order of its rig.
const (
	HoundRoot = iota
	HoundBody
	HoundHead
	HoundJaw
	HoundTail
	HoundTailTip
	HoundForeUpperR
	HoundForeLowerR
	HoundForeUpperL
	HoundForeLowerL
	HoundHindUpperR
	HoundHindLowerR
	HoundHindUpperL
	HoundHindLowerL
	HoundBones
)

// The sizes of the cinderhound, in blocks. A block is half a metre: it
// stands about as high as a person's chest.
const (
	houndLeg      = 9.0 / 16  // each bone of a leg
	houndFoot     = 1.0 / 16  // the pad under it
	houndShoulder = 13.0 / 16 // the legs from the middle, along the body
	houndApart    = 4.5 / 16  // and to each side
	houndHip      = 2.0 / 16  // the leg joints below the middle of the trunk
	// A hind leg stands bent, which makes it a little shorter: its joint is
	// this much lower, so that its paw is still on the ground.
	houndHindBend = 0.32
	houndHindDrop = 0.057
)

// Cinderhound is a beast on four legs, the first creature that is not a
// person: a lean hound of ash and ember from the burnt lands.
var Cinderhound = func() *Kind {
	b := func(name string, parent int, x, y, z float64) rig.Bone {
		return rig.Bone{Name: name, Parent: parent, At: [3]float64{x, y, z}}
	}
	r, err := rig.New([]rig.Bone{
		HoundRoot:       b("root", -1, 0, 0, 0),
		HoundBody:       b("body", HoundRoot, 0, 0, 0),
		HoundHead:       b("head", HoundBody, 17.0/16, 4.0/16, 0),
		HoundJaw:        b("jaw", HoundHead, 3.0/16, -2.0/16, 0),
		HoundTail:       b("tail", HoundBody, -17.0/16, 3.0/16, 0),
		HoundTailTip:    b("tail_tip", HoundTail, -7.0/16, 0, 0),
		HoundForeUpperR: b("fore_upper_r", HoundBody, houndShoulder, -houndHip, houndApart),
		HoundForeLowerR: b("fore_lower_r", HoundForeUpperR, 0, -houndLeg, 0),
		HoundForeUpperL: b("fore_upper_l", HoundBody, houndShoulder, -houndHip, -houndApart),
		HoundForeLowerL: b("fore_lower_l", HoundForeUpperL, 0, -houndLeg, 0),
		HoundHindUpperR: b("hind_upper_r", HoundBody, -houndShoulder, -houndHip-houndHindDrop, houndApart),
		HoundHindLowerR: b("hind_lower_r", HoundHindUpperR, 0, -houndLeg, 0),
		HoundHindUpperL: b("hind_upper_l", HoundBody, -houndShoulder, -houndHip-houndHindDrop, -houndApart),
		HoundHindLowerL: b("hind_lower_l", HoundHindUpperL, 0, -houndLeg, 0),
	})
	if err != nil {
		panic("creature: the cinderhound's rig is wrong: " + err.Error()) // a mistake in this file
	}
	k := &Kind{
		Name: "Cinderhound", Note: "a lean hound of ash and ember, on four legs",
		Rig: r, Stand: houndHip + 2*houndLeg + houndFoot,
		Long: 3.4, Tall: 2.1, Wide: 1.0,
		Body: HoundBody, Head: HoundHead, Jaw: HoundJaw, Tail: []int{HoundTail, HoundTailTip},
		// At a walk each foot lands in turn. At a run the fore pair land
		// nearly together, and then the hind pair.
		Legs: []Leg{
			{Upper: HoundForeUpperR, Lower: HoundForeLowerR, Walk: 0, Gallop: 0, Fold: 1, Rest: [2]float64{0.10, -0.20}},
			{Upper: HoundForeUpperL, Lower: HoundForeLowerL, Walk: 0.5, Gallop: 0.12, Fold: 1, Rest: [2]float64{0.10, -0.20}},
			{Upper: HoundHindUpperR, Lower: HoundHindLowerR, Walk: 0.75, Gallop: 0.5, Fold: -1, Rest: [2]float64{-houndHindBend, 2 * houndHindBend}},
			{Upper: HoundHindUpperL, Lower: HoundHindLowerL, Walk: 0.25, Gallop: 0.62, Fold: -1, Rest: [2]float64{-houndHindBend, 2 * houndHindBend}},
		},
		Trot: 7, Stride: 2.0,
		Bite: &pose.Action{Name: "bite", WindUp: 0.28, Strike: 0.10, Recover: 0.34, HitAt: 0.85, Reach: 2.4, Arc: 0.5},
	}
	if err := k.Check(); err != nil {
		panic("creature: " + err.Error())
	}
	return k
}()

// Kinds are the creatures built in, in order.
var Kinds = []*Kind{Cinderhound}
