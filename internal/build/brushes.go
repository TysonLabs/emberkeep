package build

import (
	"strconv"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Brushes are the sizes a player builds with, smallest first, as small
// cubes (pieces, an eighth of a block) on each side: 1, 2 and 4 pieces,
// then 1, 2, 3, 4, 6 and 8 blocks. A brush under a block places and
// breaks pieces (PlacePiecesIf); a brush of whole blocks places blocks.
var Brushes = []int{1, 2, 4, Tiny, 2 * Tiny, 3 * Tiny, 4 * Tiny, 6 * Tiny, 8 * Tiny}

// DefaultBrush is the brush a player starts with: DefaultSize blocks.
const DefaultBrush = DefaultSize * Tiny

// BrushBlocks gives a brush's size in blocks, or 0 for a brush under a
// block.
func BrushBlocks(brush int) int {
	if brush < Tiny || brush%Tiny != 0 {
		return 0
	}
	return brush / Tiny
}

// PieceSize says whether a size, in pieces, is a brush under a block: 1, 2
// or 4, so a cube of it lines up inside a block.
func PieceSize(size int) bool { return size == 1 || size == 2 || size == 4 }

// BiggerBrush gives the next brush up, and the smallest after the largest.
// A size that is not a brush gives DefaultBrush.
func BiggerBrush(brush int) int { return stepBrush(brush, 1) }

// SmallerBrush gives the next brush down, and the largest before the
// smallest. A size that is not a brush gives DefaultBrush.
func SmallerBrush(brush int) int { return stepBrush(brush, -1) }

func stepBrush(brush, by int) int {
	for i, b := range Brushes {
		if b == brush {
			return Brushes[(i+by+len(Brushes))%len(Brushes)]
		}
	}
	return DefaultBrush
}

// BrushName gives a brush as a player reads it, in blocks: 1/8, 1/4, 1/2,
// then 1 to 8.
func BrushName(brush int) string {
	if n := BrushBlocks(brush); n > 0 {
		return strconv.Itoa(n)
	}
	if !PieceSize(brush) {
		return "?"
	}
	return "1/" + strconv.Itoa(world.Parts/brush)
}

// ParseBrush reads a brush named as BrushName names it.
func ParseBrush(s string) (int, bool) {
	for _, b := range Brushes {
		if BrushName(b) == s {
			return b, true
		}
	}
	return 0, false
}
