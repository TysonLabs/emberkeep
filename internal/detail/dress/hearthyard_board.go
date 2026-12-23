package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// hearthyardBoard is the quest board: a framed board of upright planks
// with real paper on it, in place of the plan's blocks of plaster, under
// a little roof with eaves.
//
// The three large notices are pictures, not the day's offers, and nothing
// on them may suggest that: no numbers, no letters, no ticks.
type hearthyardBoard struct {
	hearthyardBox
	hearthyardFrame
}

const (
	hearthyardBoardHalf = 4 // the boards run from -4 to 4
	hearthyardBoardFoot = 2
	hearthyardBoardTop  = 7 // the roof's row
)

func hearthyardBoardNew(b keep.Board, s detail.Site) *hearthyardBoard {
	p := &hearthyardBoard{hearthyardFrame: hearthyardFrameAt(s, b.At, b.Base, b.Facing)}
	p.hearthyardBox = p.box(-hearthyardBoardHalf-1, hearthyardBoardHalf+2, 0, hearthyardBoardTop+1, 0, 1)
	return p
}

func (p *hearthyardBoard) Claims(c *detail.Context) bool {
	a, y, d := p.local(c.X, c.Y, c.Z)
	switch {
	case d != 0:
		return false
	case iabs(a) == hearthyardBoardHalf+1:
		return c.Block == world.Timber
	case y == hearthyardBoardTop:
		return c.Block == world.RoofTile
	}
	return y >= hearthyardBoardFoot && (c.Block == world.Planks || c.Block == world.Plaster)
}

// hearthyardPapers is what is pinned on the board and stands at its foot,
// in voxels of its frame. A lamp stands before it from a = -16 to 0, so
// nothing is pinned there. The board's face is at 16 out, its wood set
// back to 14.
var hearthyardPapers = []hearthyardGoods{
	{"hearthyard_notice_leaf", -56, 52, 14, 0},
	{"hearthyard_notice_tower", 4, 54, 14, 0},
	{"hearthyard_notice_flame", 40, 50, 14, 0},
	{"hearthyard_paper_kitten", -34, 92, 14, 0},
	{"hearthyard_paper_torn", -60, 90, 14, 0},
	{"hearthyard_paper_kite", 6, 92, 14, 0},
	{"hearthyard_paper_flower", 56, 90, 14, 0},
	{"hearthyard_paper_map", 5, 36, 14, 0},
	{"hearthyard_paper_blank", 26, 91, 14, 0},
	{"hearthyard_pencil_crock", 70, 0, 18, 0},
	{"hearthyard_step_stool", 34, 0, 20, 0},
}

func (p *hearthyardBoard) Dress(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	a, y, _ := p.local(c.X, c.Y, c.Z)
	switch {
	case iabs(a) == hearthyardBoardHalf+1:
		hearthyardPost(c, g, func(b int) bool {
			v := y*detail.Cubes + b
			return v < 3 || v >= hearthyardBoardTop*detail.Cubes+5 || v == hearthyardBoardFoot*detail.Cubes-1
		})
		return
	case y == hearthyardBoardTop:
		rooftileDress(c, g)
		p.stand(c, out, "hearthyard_board_eave", a*detail.Voxels, y*detail.Voxels+14, -5, 0)
		return
	}
	g.Fill(hearthyardBoardB)
	const wide = (2*hearthyardBoardHalf + 1) * detail.Cubes
	const tall = (hearthyardBoardTop - hearthyardBoardFoot) * detail.Cubes
	for _, side := range [2]int{p.side, p.back()} {
		hearthyardOver(c, g, side, func(i, b int) (detail.Material, bool) {
			u, v := (a+hearthyardBoardHalf)*detail.Cubes+i, (y-hearthyardBoardFoot)*detail.Cubes+b
			if u == 0 || u == wide-1 || v == 0 || v == tall-1 {
				return detail.TimberDark, false
			}
			if side == p.back() {
				// Two braces, corner to corner.
				if w := u * tall / wide; iabs(v-w) <= 1 || iabs(tall-1-v-w) <= 1 {
					return detail.Timber, false
				}
			}
			switch h := detail.Hash(fdiv(u, 4), side, 0, 0x68790030) % 3; {
			case fmod(u, 4) == 0:
				return hearthyardBoardShade, true
			case h == 0:
				return hearthyardBoardB, true
			}
			return hearthyardBoardA, true
		})
	}
	if a == 0 && y == hearthyardBoardFoot+2 {
		for _, k := range hearthyardPapers {
			p.stand(c, out, k.piece, k.a, k.up, k.d, k.quarter)
		}
	}
}
