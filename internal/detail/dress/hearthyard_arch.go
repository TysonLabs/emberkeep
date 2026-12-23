package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

var (
	hearthyardMossStone    = hearthyardDefine("moss_stone", 58, 66, 54, detail.Speckle(18))
	hearthyardMossStoneLit = hearthyardDefine("moss_stone_lit", 70, 78, 64, detail.Speckle(18))
	hearthyardMossGreen    = hearthyardDefine("moss_green", 62, 84, 44, detail.Speckle(26))
	hearthyardMossJoint    = hearthyardDefine("moss_joint", 38, 44, 36, detail.Speckle(10))
	hearthyardIronPlate    = hearthyardDefine("iron_plate", 46, 47, 55, detail.Speckle(12))
	hearthyardIronLit      = hearthyardDefine("iron_lit", 96, 96, 106, detail.Speckle(8))
	hearthyardIronFrame    = hearthyardDefine("iron_frame", 62, 62, 71, detail.Speckle(10))
	hearthyardDoorlight    = hearthyardGlow("doorlight", 255, 190, 96)
	hearthyardCrust        = hearthyardDefine("ember_crust", 64, 38, 27, detail.Speckle(20))
	hearthyardCrustLit     = hearthyardDefine("ember_crust_lit", 112, 50, 28, detail.Speckle(20))
	hearthyardSeam         = hearthyardGlow("ember_seam", 240, 120, 36)
	hearthyardHot          = hearthyardGlow("ember_hot", 255, 206, 104)
)

// hearthyardArch is one dungeon arch: its frame laid in giants' stones,
// the dungeon's emblem on its keystone and its two iron doors, the mossy
// passage, and what stands at its feet and grows on its frame, which is
// each arch's own.
type hearthyardArch struct {
	hearthyardBox
	hearthyardFrame
	arch   keep.Arch
	emblem int // an index into hearthyardEmblems, or -1
}

func hearthyardArchNew(a keep.Arch, s detail.Site) *hearthyardArch {
	p := &hearthyardArch{hearthyardFrame: hearthyardFrameAt(s, a.At, a.Base, a.Facing), arch: a, emblem: -1}
	for i := range hearthyardEmblems {
		if hearthyardEmblems[i].dungeon == a.Dungeon {
			p.emblem = i
		}
	}
	half := a.Width/2 + hearthyardArchFrame
	p.hearthyardBox = p.box(-half, half, 0, a.Height+hearthyardArchFrame+1, -a.Depth, 1)
	return p
}

// hearthyardArchFrame is keep's archFrame: how wide the frame is.
const hearthyardArchFrame = 2

// hearthyardArchOpen is keep's archOpen: how high an arch's opening is at
// the doubled offset u from its middle.
func hearthyardArchOpen(u, width, height int) int {
	if iabs(u) >= width {
		return 0
	}
	return height - width/2 + hearthyardRoot(width*width-u*u)/2
}

// What a block of an arch is.
type hearthyardArchPart uint8

const (
	hearthyardArchNone  hearthyardArchPart = iota
	hearthyardArchFace                     // the frame
	hearthyardArchKey                      // the keystone
	hearthyardArchVault                    // the passage's walls and vault
	hearthyardArchTeeth
	hearthyardArchEmber
	hearthyardArchDoor
	hearthyardArchBracket
)

// want gives what the block at a place of the arch is, and the block the
// plan laid there, as keep.Arch.spans lays them. The dark stone round the
// doors is left to its type's recipe.
func (p *hearthyardArch) want(a, y, d int) (hearthyardArchPart, world.BlockID) {
	w, h, deep := p.arch.Width, p.arch.Height, p.arch.Depth
	u := 2*a + 1
	at := hearthyardArchOpen(u, w, h)
	if y < 0 {
		return hearthyardArchNone, world.Air
	}
	if d == -deep/2 && y == 5 && (a == -w/2 || a == w/2-1) {
		return hearthyardArchBracket, world.KeepStone
	}
	switch {
	case d == 0:
		outer := hearthyardArchOpen(u, w+2*hearthyardArchFrame, h+hearthyardArchFrame)
		switch {
		case y < at || y >= outer:
		case iabs(u) <= 3 && y >= outer-hearthyardArchFrame-1:
			return hearthyardArchKey, world.KeepStoneDark
		default:
			return hearthyardArchFace, world.KeepStonePale
		}
	case at > 0:
		switch {
		case y >= at && y < at+2:
			return hearthyardArchVault, world.MossStone
		case y >= at:
		case d == -deep:
			if iabs(u) < w-4 && y < hearthyardArchOpen(u, w-4, h-4) {
				return hearthyardArchDoor, world.Iron
			}
		case d == -1:
			if p.arch.Sealed && (iabs(u) >= w-2 || y == at-1) {
				return hearthyardArchEmber, world.Embers
			}
			if iabs(u)%4 == 1 && at > 2 && y >= at-2 {
				return hearthyardArchTeeth, world.Iron
			}
		}
	case y < hearthyardArchOpen(u, w+4, h+2):
		return hearthyardArchVault, world.MossStone
	}
	return hearthyardArchNone, world.Air
}

func (p *hearthyardArch) Claims(c *detail.Context) bool {
	_, b := p.want(p.local(c.X, c.Y, c.Z))
	return hearthyardIs(c, b)
}

// hearthyardFeet is what stands at the feet of each arch's frame and
// grows on it, by the emblem: in voxels of the arch's frame, whose face is
// 16 out, and the terrace's wall beside it at 0. The mouth is a = -112 to
// 112, and nothing of these is in it. The Keep's round towers stand over
// the outer foot of the first arch and the last.
var hearthyardFeet = [4][]hearthyardGoods{
	{ // the root cellar
		{"hearthyard_turnip_crate", 118, 0, 18, 0},
		{"hearthyard_spade_boots", 152, 0, 2, 0},
		{"hearthyard_puddle", 156, 0, 20, 0},
		{"hearthyard_root", 130, 256, 16, 0},
		{"hearthyard_root", 114, 224, 16, 0},
		{"hearthyard_root", 130, 128, 16, 0},
	},
	{ // the glasshouse
		{"hearthyard_pots", -140, 0, 18, 0},
		{"hearthyard_watering_can", 122, 0, 26, 0},
		{"hearthyard_glass_pane", 116, 0, 17, 0},
		{"hearthyard_frond", -142, 36, 16, 0},
		{"hearthyard_frond", -132, 118, 16, 0},
		{"hearthyard_frond", 124, 80, 16, 0},
		{"hearthyard_frond", 118, 176, 16, 0},
		{"hearthyard_frond", -138, 232, 16, 0},
	},
	{ // the hollow under the old tree
		{"hearthyard_acorns", -140, 0, 18, 0},
		{"mushrooms", 118, 0, 18, 0},
		{"hearthyard_owl_asleep", -126, 336, 2, 0},
		{"hearthyard_leaves", -120, 0, 34, 0},
	},
	{ // the elemental's garden
		{"hearthyard_ember_pot", -136, 0, 20, 0},
		{"hearthyard_ember_pot_small", -122, 0, 24, 0},
		{"hearthyard_ember_pot", -164, 0, 2, 0},
		{"hearthyard_ember_pot_small", -178, 0, 3, 0},
	},
}

func (p *hearthyardArch) Dress(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	a, y, d := p.local(c.X, c.Y, c.Z)
	part, _ := p.want(a, y, d)
	switch part {
	case hearthyardArchFace:
		p.frame(c, g, a, y)
	case hearthyardArchKey:
		g.Fill(hearthyardKerb)
		low := p.arch.Height + hearthyardArchFrame - 3
		hearthyardOver(c, g, p.side, func(i, b int) (detail.Material, bool) {
			u, v := (a+2)*detail.Cubes+i, (y-low)*detail.Cubes+b
			if u < 2 || u >= 30 || v < 1 || v >= 15 {
				return hearthyardKerbLit, false
			}
			return hearthyardKerb, true
		})
		if a == 0 && y == low && p.emblem >= 0 {
			p.stand(c, out, hearthyardEmblems[p.emblem].piece, -14, y*detail.Voxels+2, 14, 0)
			// The keystone lays out what stands at the arch's feet too: the
			// Keep's round towers stand over one foot of the outer arches.
			for _, k := range hearthyardFeet[p.emblem] {
				p.stand(c, out, k.piece, k.a, k.up, k.d, k.quarter)
			}
		}
	case hearthyardArchVault:
		p.passage(c, g, a, y, d)
	case hearthyardArchTeeth:
		g.Fill(hearthyardIronPlate)
		for _, side := range walls {
			hearthyardOver(c, g, side, func(int, int) (detail.Material, bool) { return hearthyardIronPlate, true })
		}
		if c.Open(0, -1, 0) {
			p.stand(c, out, "hearthyard_tooth", a*detail.Voxels+2, y*detail.Voxels-6, d*detail.Voxels+2, 0)
		}
	case hearthyardArchEmber:
		hearthyardEmbers(c, g)
	case hearthyardArchDoor:
		p.door(c, out, a, y)
	case hearthyardArchBracket:
		stoneDress(c, g)
		if open(c, p.side) {
			p.stand(c, out, "hearthyard_strap", a*detail.Voxels+2, y*detail.Voxels+3, (d+1)*detail.Voxels, 0)
		}
	}
}

// frame lays a block of the frame: stones one course high, every second
// course one stone wide and the others two, open joints, and a round
// moulding along the mouth's edge.
func (p *hearthyardArch) frame(c *detail.Context, g *detail.Grid, a, y int) {
	h := detail.Hash(a>>fmod(y, 2), y, p.emblem, 0x68790040) % 5
	tone := hearthyardPale
	switch h {
	case 0:
		tone = hearthyardPaleLit
	case 1:
		tone = hearthyardPaleInset
	}
	g.Fill(tone)
	inner := p.left()
	if a < 0 {
		inner = p.right()
	}
	mouth, over := open(c, inner), c.Open(0, -1, 0)
	for _, side := range [3]int{p.side, p.left(), p.right()} {
		hearthyardOver(c, g, side, func(i, b int) (detail.Material, bool) {
			in := i // how far from the mouth's upright edge
			if a < 0 {
				in = 7 - i
			}
			if side == p.side && (mouth && in == 0 || over && b == 0) {
				return hearthyardPaleLit, false
			}
			if side == p.side && (mouth && in == 2 || over && b == 2) {
				return hearthyardPaleDark, true
			}
			if b == 7 && !c.Open(0, 1, 0) || side == p.side && fmod(y, 2) == 0 && fmod(a, 2) == 0 && i == 0 {
				return hearthyardPaleDark, true
			}
			return detail.Empty, false
		})
	}
}

var hearthyardPaleInset = hearthyardDefine("pale_inset", 108, 108, 110, detail.Speckle(14))

// passage lays a block of the passage: mossy stones two blocks long in
// courses, half a stone over in every second course, green near the
// ground, and a lighter rib across the vault every four blocks. The
// joints are flush: it is dim in there, and they are many.
func (p *hearthyardArch) passage(c *detail.Context, g *detail.Grid, a, y, d int) {
	g.Fill(hearthyardMossStone)
	for _, side := range [4]int{p.left(), p.right(), p.side, 3} {
		hearthyardOver(c, g, side, func(i, b int) (detail.Material, bool) {
			var u, course int // along the passage, and which course
			var edge bool
			switch side {
			case 3:
				// The vault's under side: i runs east, b south.
				u, course = d*detail.Cubes+i, a
				edge = b == 0
				if along(p.side) == 0 {
					u, edge = d*detail.Cubes+b, i == 0
				}
				if d%4 == 0 && d != 0 {
					return hearthyardMossStoneLit, false
				}
			default:
				u, course = d*detail.Cubes+i, y
				edge = b == 0
			}
			u += fmod(course, 2) * 8
			if edge || fmod(u, 16) == 0 {
				return hearthyardMossJoint, false
			}
			switch h := detail.Hash(fdiv(u, 16), course, p.emblem+side*8, 0x68790041) % 8; {
			case h < 5:
				return hearthyardMossStone, false
			case h < 7 || y > 5:
				return hearthyardMossStoneLit, false
			}
			return hearthyardMossGreen, false
		})
	}
}

// door dresses a block of the iron doors: two leaves with a line of light
// between them and under them, each a flush frame with three bands and
// plates set back, a stud where they cross, the emblem and a ring.
func (p *hearthyardArch) door(c *detail.Context, out *detail.Block, a, y int) {
	g := &out.Grid
	g.Fill(hearthyardIronFrame)
	half := (p.arch.Width - 4) / 2
	hearthyardOver(c, g, p.side, func(i, b int) (detail.Material, bool) {
		u := (a+half)*detail.Cubes + i
		leaf := half * detail.Cubes
		in := u % leaf // from the leaf's low edge
		v := y*detail.Cubes + b
		upright := in < 3 || in >= leaf-3
		band := v%40 < 3 && v > 3
		switch {
		case v == 0 || u == leaf:
			return hearthyardDoorlight, true
		case band && in%7 == 2 && v%40 == 1:
			return hearthyardIronLit, false
		case upright || band || v == 1 || v == 2:
			return hearthyardIronFrame, false
		}
		return hearthyardIronPlate, true
	})
	if a != 0 || y != 1 || p.emblem < 0 {
		return
	}
	face := -p.arch.Depth*detail.Voxels + 14
	for _, middle := range [2]int{-half * 8, half * 8} {
		p.stand(c, out, hearthyardEmblems[p.emblem].piece, middle-14, 104, face, 0)
	}
	p.stand(c, out, "hearthyard_ring_handle", -20, 60, face, 0)
	p.stand(c, out, "hearthyard_ring_handle", 8, 60, face, 0)
}

// hearthyardEmbers dresses a block of embers: dark lumps of crust, two
// each way, with the fire in the seams between them.
func hearthyardEmbers(c *detail.Context, g *detail.Grid) {
	g.Fill(hearthyardSeam)
	for side := range detail.Sides {
		hearthyardOver(c, g, side, func(a, b int) (detail.Material, bool) {
			x, y := a%4 == 3, b%4 == 3
			switch {
			case x && y:
				return hearthyardHot, true
			case x || y:
				return hearthyardSeam, true
			case detail.Hash(c.X*2+a/4, c.Y*2+b/4, c.Z*2+side, 0x68790042)%4 == 0:
				return hearthyardCrustLit, false
			}
			return hearthyardCrust, false
		})
	}
}
